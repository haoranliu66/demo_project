以下是基于 Zustand 的前端状态管理架构设计及实战代码落地。
一、 Zustand 状态树架构设计 (Store Architecture)
建议不要把所有数据塞进一个庞大的 Store 里。我们可以按照业务领域将 Store 拆分为两个核心模块：

useAuthStore (鉴权与用户基建): 负责管理 JWT Token、用户基础资料（所属圈子、地域标签），并利用 Zustand 的 persist 中间件将其持久化到 localStorage 中。

useEconomyStore (资产与积分): 专门负责管理“光影分”。由于积分变动极其频繁（消费扣减、异步奖励），将其独立出来能最大程度减少不相关的组件重渲染。

二、 核心代码实现 (TypeScript + Zustand)
1. 资产状态管理 (useEconomyStore.ts)
这里我们要处理好之前提到的 int64（字符串）转换问题。

TypeScript
import { create } from 'zustand';
import { formatPoints } from '../utils/formatters'; // 假设这是我们上一轮写的 /100 工具函数

interface EconomyState {
  pointsInCents: number; // 内部统一存为 number（基于分），JS 安全整数足够应付万亿级别
  isFetching: boolean;
  
  // Actions
  setPoints: (pointsStr: string) => void;
  deductPoints: (amountStr: string) => void;
  fetchCurrentBalance: () => Promise<void>; // 触发后端 API 拉取最新余额
}

export const useEconomyStore = create<EconomyState>((set, get) => ({
  pointsInCents: 0,
  isFetching: false,

  // 接收后端传来的 string (如 "5000")，存入 store
  setPoints: (pointsStr) => set({ pointsInCents: parseInt(pointsStr, 10) }),

  // 本地乐观扣除积分（在等待 Kafka 异步结果前，先让前端 UI 变动，提升体验）
  deductPoints: (amountStr) => set((state) => ({ 
      pointsInCents: state.pointsInCents - parseInt(amountStr, 10) 
  })),

  // 异步 Action：从 Go 后端拉取最新余额
  fetchCurrentBalance: async () => {
    set({ isFetching: true });
    try {
      const res = await api.get('/v1/user/economy/balance');
      // 假设后端返回 { data: { current_points: "5000" } }
      get().setPoints(res.data.current_points); 
    } catch (error) {
      console.error("获取余额失败", error);
    } finally {
      set({ isFetching: false });
    }
  },
}));
2. 用户与权限状态管理 (useAuthStore.ts)
引入 persist 缓存用户基本信息，防止刷新页面后权限计算出现“闪烁”。

TypeScript
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface UserProfile {
  userId: string;
  username: string;
  groupIDs: string[];  // 所属圈子，用于前端初步拦截
  geoCode: string;     // 地域信息
}

interface AuthState {
  token: string | null;
  profile: UserProfile | null;
  
  // Actions
  login: (token: string, profile: UserProfile) => void;
  logout: () => void;
  checkHasGroup: (groupId: string) => boolean; // 快速校验圈子权限
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: null,
      profile: null,
      
      login: (token, profile) => set({ token, profile }),
      logout: () => set({ token: null, profile: null }),
      
      checkHasGroup: (groupId) => {
        const groups = get().profile?.groupIDs || [];
        return groups.includes(groupId);
      }
    }),
    {
      name: 'auth-storage', // localStorage 中的 key 名称
    }
  )
);
三、 实战场景：在 React 组件中结合 ABAC 与积分
让我们来看看 Zustand 如何在具体的 UI 交互中发挥作用。这是一个“作品详情页的解锁按钮”组件。它完美融合了前端对 ABAC 的响应和积分的流转。

TypeScript
import React, { useState } from 'react';
import { useEconomyStore } from '../stores/useEconomyStore';
import { useAuthStore } from '../stores/useAuthStore';
import { formatPoints } from '../utils/formatters';

// 假设这是从 Go 后端拉取的作品属性 (Resource)
const mockPostResource = {
  id: "100456",
  reqPoints: "5000", // 需要 50.00 分解锁
  reqGroupId: "99"   // 需要圈子 ID 为 99
};

export const UnlockButton: React.FC = () => {
  const [isLoading, setIsLoading] = useState(false);
  
  // 1. 从 Zustand 极速读取状态，不相关的组件不会重渲染
  const currentPoints = useEconomyStore((state) => state.pointsInCents);
  const checkHasGroup = useAuthStore((state) => state.checkHasGroup);
  const deductPoints = useEconomyStore((state) => state.deductPoints);

  // 2. 前端先做一层"轻量级拦截" (最终以 Go 后端的 ABAC 校验为准)
  const isGroupDenied = mockPostResource.reqGroupId !== "0" && !checkHasGroup(mockPostResource.reqGroupId);
  const isFundsInsufficient = currentPoints < parseInt(mockPostResource.reqPoints, 10);

  const handleUnlock = async () => {
    setIsLoading(true);
    try {
        // 请求 Go 后端网关进行实际扣费与解锁
        const res = await api.post(`/v1/posts/${mockPostResource.id}/unlock`);
        
        // 如果后端放行（Kafka 投递成功），前端乐观更新积分余额，UI 瞬间响应
        deductPoints(mockPostResource.reqPoints);
        alert("解锁成功！");
        
    } catch (error: any) {
        // 3. 处理上一节我们定义的自定义业务错误码
        if (error.code === 4021) {
            alert("光影分不足，请充值！"); // 实际业务中这里是唤起充值 Modal
        } else if (error.code === 4031) {
            alert("该作品仅限特定地区查看");
        } else {
            alert("解锁失败");
        }
    } finally {
        setIsLoading(false);
    }
  };

  if (isGroupDenied) {
    return <button disabled className="bg-gray-400">需加入专属圈子</button>;
  }

  return (
    <div className="flex flex-col items-center">
      <button 
        onClick={handleUnlock}
        disabled={isLoading || isFundsInsufficient}
        className={`px-4 py-2 text-white ${isFundsInsufficient ? 'bg-red-400' : 'bg-blue-600'}`}
      >
        {isLoading ? '处理中...' : `支付 ${formatPoints(mockPostResource.reqPoints)} 分解锁高清原图`}
      </button>
      
      {isFundsInsufficient && (
        <span className="text-xs text-red-500 mt-1">
          (您的余额: {formatPoints(currentPoints)} 分，积分不足)
        </span>
      )}
    </div>
  );
};

封装全局的 Axios 拦截器
一、 核心设计思想与难点攻克
请求拦截 (Request Interceptor): 自动从 Zustand 提取 Token 并注入 Header，同时防止重复发起相同的幂等请求。

响应拦截 (Response Interceptor): 统一解包后端返回的 { code, msg, data } 结构。

业务错误处理策略: 识别我们定义的 4021 (积分不足)、4031 (地域限制) 等，直接调用全局 UI 组件弹出 Modal 或 Toast。

无感刷新并发控制 (核心难点): 当 Access Token 过期，页面上同时有 5 个请求发出去，后端会返回 5 个 401 Unauthorized。拦截器必须挂起后 4 个请求，只让第 1 个请求去换取新的 Token，换取成功后，再将挂起的请求带上新 Token 重新发送。（俗称“防并发重试队列”）。

二、 Axios 全局拦截器实战代码 (src/utils/request.ts)
为了保证代码高内聚，我们创建专门的网络请求配置文件。这里假设你使用了类似 react-hot-toast 或 antd 的全局提示库。

TypeScript
import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios';
import { useAuthStore } from '../stores/useAuthStore';
// 假设这里引入你项目中的全局 UI 提示组件
import { toast } from 'react-hot-toast'; 

// 1. 创建 Axios 实例
const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 10000, // 10秒超时
});

// ==========================================
// Token 无感刷新并发控制基建
// ==========================================
let isRefreshing = false; // 是否正在刷新 token 的标记
let refreshSubscribers: ((token: string) => void)[] = []; // 等待新 token 的请求队列

// 将挂起的请求加入队列
const subscribeTokenRefresh = (cb: (token: string) => void) => {
  refreshSubscribers.push(cb);
};

// 刷新成功后，通知所有等待的请求继续执行
const onRefreshed = (token: string) => {
  refreshSubscribers.forEach((cb) => cb(token));
  refreshSubscribers = []; // 清空队列
};

// ==========================================
// 请求拦截器 (Request Interceptor)
// ==========================================
api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    // 💡 亮点：在非 React 组件环境下，直接读取 Zustand 的 State
    const { token } = useAuthStore.getState();
    
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// ==========================================
// 响应拦截器 (Response Interceptor)
// ==========================================
api.interceptors.response.use(
  (response) => {
    // 我们的 Go 后端规范返回 { code, msg, data }
    const { code, msg, data } = response.data;

    // HTTP 状态码 200，且业务 code 为 20000，代表真正的成功
    if (code === 20000) {
      return data; // 直接返回核心数据 payload，组件里少写一层 .data
    }

    // 业务级常规报错（非 HTTP 异常），直接全局提示，并抛出供组件 catch
    toast.error(msg || '请求失败');
    return Promise.reject(new Error(msg || 'Error'));
  },
  async (error: AxiosError<any>) => {
    const originalRequest = error.config as InternalAxiosRequestConfig & { _retry?: boolean };
    
    // 如果没有 response (如断网或跨域拒绝)
    if (!error.response) {
      toast.error('网络连接异常，请检查网络后重试');
      return Promise.reject(error);
    }

    const { status, data } = error.response;

    // ----------------------------------------
    // 1. 拦截 401：处理 Token 过期与无感刷新
    // ----------------------------------------
    if (status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        // 如果已经在刷新中了，将当前请求挂起，返回一个处于 Pending 状态的 Promise
        return new Promise((resolve) => {
          subscribeTokenRefresh((newToken: string) => {
            if (originalRequest.headers) {
              originalRequest.headers.Authorization = `Bearer ${newToken}`;
            }
            resolve(api(originalRequest)); // 重新发起原始请求
          });
        });
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        // 尝试调用刷新 Token 的接口 (这里不能用 api 实例，防止死循环)
        const refreshRes = await axios.post(`${import.meta.env.VITE_API_BASE_URL}/auth/refresh`, {
            refresh_token: useAuthStore.getState().refreshToken 
        });
        
        const newToken = refreshRes.data.data.access_token;
        const newRefreshToken = refreshRes.data.data.refresh_token;

        // 更新 Zustand 中的 token
        useAuthStore.getState().login(newToken, newRefreshToken, useAuthStore.getState().profile!);

        // 通知所有挂起的请求带上新 token 继续
        onRefreshed(newToken);
        
        // 执行原本因 401 失败的第一次请求
        if (originalRequest.headers) {
          originalRequest.headers.Authorization = `Bearer ${newToken}`;
        }
        return api(originalRequest);

      } catch (refreshError) {
        // 彻底绝望：刷新 Token 也过期或失败了，强制登出
        refreshSubscribers = []; // 清空队列
        useAuthStore.getState().logout();
        toast.error('登录状态已失效，请重新登录');
        
        // 可选：强制跳转到登录页
        // window.location.href = '/login'; 
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    }

    // ----------------------------------------
    // 2. 拦截 402/403：统一处理业务级权限/积分异常
    // ----------------------------------------
    if (data && data.code) {
      handleBusinessLogicError(data.code, data.msg);
    } else {
      // 兜底错误处理
      handleHttpErrorStatus(status);
    }

    return Promise.reject(error);
  }
);

// ==========================================
// 全局业务逻辑异常分发中心
// ==========================================
function handleBusinessLogicError(bizCode: number, defaultMsg: string) {
  switch (bizCode) {
    case 4021: // 积分不足
      // 这里可以触发 Zustand 里的全局状态，唤起充值弹窗
      // useGlobalUIStore.getState().openRechargeModal();
      toast.error('光影分不足，请先获取积分');
      break;
    case 4031: // 地域限制
      toast.error('抱歉，该作品根据创作者设置，不在您当前的地域可见');
      break;
    case 4032: // 圈子权限
      toast.error('您需要加入特定的摄影圈子才能查看此内容');
      break;
    case 4033: // 草稿状态
      toast.error('该作品处于草稿状态或已下架');
      break;
    default:
      toast.error(defaultMsg || '操作被拒绝');
  }
}

// 常规 HTTP 状态码映射
function handleHttpErrorStatus(status: number) {
  switch (status) {
    case 400: toast.error('请求参数错误'); break;
    case 404: toast.error('请求的资源不存在'); break;
    case 429: toast.error('操作过于频繁，请稍后再试'); break; // 应对后端的 Redis 限流
    case 500: toast.error('服务器内部出错了，请稍后重试'); break;
  }
}

export default api;
三、 改造 Zustand Auth Store 以适配双 Token
为了支持无感刷新，你的后端登录接口需要下发 access_token (寿命短，如2小时) 和 refresh_token (寿命长，如7天)。因此，我们的 Auth Store 也需要小幅度升级。

TypeScript
// stores/useAuthStore.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface UserProfile {
  userId: string;
  username: string;
  groupIDs: string[];
}

interface AuthState {
  token: string | null;
  refreshToken: string | null; // 新增 Refresh Token
  profile: UserProfile | null;
  
  // Login 动作现在需要接收双 Token
  login: (token: string, refreshToken: string, profile: UserProfile) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      refreshToken: null,
      profile: null,
      
      login: (token, refreshToken, profile) => set({ token, refreshToken, profile }),
      logout: () => set({ token: null, refreshToken: null, profile: null }),
    }),
    {
      name: 'auth-storage',
    }
  )
);
四、 业务组件中的终极丝滑体验
经过了这套全局 Axios 拦截器的封装，现在你的 React 业务组件会变得极其清爽。组件不需要去判断是不是 Token 过期了，也不需要为了“积分不足”写重复的 UI 逻辑。

TypeScript
import api from '../utils/request';

const performAction = async () => {
  try {
    // 调用接口，如果是 401 过期了，拦截器会自动在底层完成刷新并重试这个接口
    // 如果是 4021 积分不足，拦截器会直接在屏幕上方弹出一个美观的 Toast 提示
    const result = await api.post(`/v1/posts/${postId}/unlock`);
    
    // 能走到这里，说明一切顺利（鉴权通过、未触发限流、积分扣除成功）
    setHighResImage(result.url); 
    
  } catch (error) {
    // 仅仅保留兜底逻辑，或者特定页面的专属逻辑即可
    // 所有的通用报错 UI (Toast/Modal) 已经在 request.ts 里面自动触发过了
    console.log("动作已终止"); 
  }
};