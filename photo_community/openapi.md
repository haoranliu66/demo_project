1. 统一响应数据结构 (Standard Response Wrapper)无论成功还是失败，后端 API 都应遵循统一的 JSON 结构返回，方便前端统一解析。TypeScript// 前端 TS 接口定义
export interface ApiResponse<T = any> {
  code: number;          // 业务状态码 (如 20000 成功, 40201 积分不足)
  msg: string;           // 提示信息 (直接用于前端 Toast 提示)
  data: T;               // 核心数据载荷
  trace_id: string;      // 链路追踪ID (重要：用于排查前端报错对应哪一次Go后端的请求日志)
}
2. “坑点”预警：积分字段 int64 的传输规范Go 语言的 int64 在序列化为 JSON 传给前端时，如果数值过大，会超出 JavaScript Number 类型（双精度浮点数）的安全整数范围（$2^{53} - 1$），导致精度丢失。规范约束： 建议后端 Go 在定义 struct 标签时，将所有的 int64 ID和积分字段转化为 string 输出。Go 后端示例：Gotype UserProfile struct {
    UserID int64 `json:"user_id,string"` // 加 ,string 标签
    Points int64 `json:"points,string"`  // 前端收到的是字符串 "5000"
}
前端 TS 处理：TypeScript// 全局工具函数：将后端传来的以分为单位的字符串/数字，转化为展示用的元
export const formatPoints = (pointsInCents: string | number): string => {
  const cents = typeof pointsInCents === 'string' ? parseInt(pointsInCents, 10) : pointsInCents;
  if (isNaN(cents)) return '0.00';
  return (cents / 100).toFixed(2); // 输出如 "50.00"
};
3. 核心接口规约示例A. 获取摄影作品详情 (触发 ABAC 校验)GET /api/v1/posts/:post_idHeader: Authorization: Bearer <JWT>响应 (鉴权失败 - 积分不足):JSON{
  "code": 40210,
  "msg": "您的光影分不足，解锁需 50.00 分",
  "data": {
    "required_points": "5000",
    "current_points": "2000"
  },
  "trace_id": "req_8a7b6c5d"
}
B. 前端动作埋点批量上报 (用于 Kafka 异步结算)POST /api/v1/tracking/events请求体 (Request Body):JSON{
  "events": [
    {
      "event_id": "uuid-1234-5678", // 前端生成的幂等ID
      "event_type": "SHARE",
      "resource_id": "100456",
      "timestamp": 1718445817000
    }
  ]
}
注意：此类接口后端不返回实际业务数据，只需返回 code: 20000 表示已成功投递至消息队列。