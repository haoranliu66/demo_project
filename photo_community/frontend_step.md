一、 前端开发迭代路线 (React + TS)
前端的开发节奏建议与后端的四个阶段紧密对齐，确保每个冲刺（Sprint）都能跑通全链路。

第一阶段：基建与核心组件封装 (Foundation & Components)
工程初始化： 使用 Vite + React + TypeScript 搭建工程。

状态管理： 引入 Zustand 或 Redux Toolkit 管理全局状态（如：用户信息、全局积分余额缓存）。

网络层封装 (核心)： 封装 Axios 实例。由于我们的后端网关会返回各种自定义的业务错误码（如 ERR_403_GEO_BLOCKED），必须在 Axios 的 响应拦截器 (Response Interceptor) 中进行全局接管，实现自动弹窗或重定向。

UI 组件库： 引入并定制基础 UI（如 Tailwind CSS 结合 Ant Design 或 Shadcn UI），特别是提前封装好“积分充值弹窗”和“权限提示缺省页”。

第二阶段：核心业务流转 (Core Workflows)
鉴权体系： 实现 JWT Token 的前端存储（推荐 HttpOnly Cookie 或 localStorage），并在每次路由跳转前校验登录态。

创作者工作台： 实现摄影作品的上传组件（处理大文件分片/直传 OSS 的逻辑），以及复杂的“发布设置表单”（设置地域限制、可见圈子、查看需支付的积分）。

信息流与详情页： 实现瀑布流首页。此时前端拿到的积分数值是底层的 int64（以分为单位），需要编写一个全局的 Format 工具函数，在渲染时除以 100 并保留两位小数。

第三阶段：动态权限与虚拟经济打通 (ABAC & Economy Integration)
动态渲染： 根据后端返回的作品权限元数据，动态渲染按钮状态。例如：如果 API 返回当前用户非此圈子成员，原本的“查看高清原图”按钮需渲染为“加入圈子后解锁”。

支付与解锁交互： 联调由于 402 状态码触发的扣分流转。用户点击解锁 -> 弹出确认框（“将消耗 50 光影分”）-> 请求后端 -> 后端丢入 Kafka 异步扣费 -> 前端轮询或等待 WebSocket 通知 -> 更新本地全局状态中的积分余额。

第四阶段：埋点 SDK 与性能优化 (Tracking & Optimization)
前端打点系统： 封装一个轻量级的打点函数。利用 Navigator.sendBeacon 或批量定时器，将用户的 Click、View、Share 等动作聚合后，低延迟地上报给后端的 Kafka 接入层。

防抖与节流： 对点赞、分享等高频可能触发后端加减分的按钮，前端必须加装节流（Throttle）和防抖（Debounce），并加入 Loading 状态，防止用户狂点造成后端网关限流报错。

