# Frontend Integration Guide

## Base URL

当前 `.env` 中 API 地址为：

```text
http://localhost:8080
```

如果你本地把 `HTTP_ADDR` 改为 `:8081`，则使用：

```text
http://localhost:8081
```

## Auth Flow

1. 调用 `POST /api/v1/auth/register` 注册。
2. 调用 `POST /api/v1/auth/login` 登录。
3. 从响应 `data.token` 取 JWT。
4. 后续需要登录的接口统一带 Header：

```text
Authorization: Bearer <token>
```

## Unified Response

所有响应结构一致：

```json
{
  "code": 0,
  "msg": "success",
  "data": {},
  "trace_id": "5160c05d150ef45af3928429777b0d18"
}
```

当前历史成功接口多数返回 `code: 0`，`tracking/events` 返回 `code: 20000`。前端可以按 `HTTP 2xx && (code === 0 || code === 20000)` 判断成功。

## int64 as string

后端所有 int64 ID 和积分字段在 JSON 中返回 string，避免 JS Number 精度丢失。

示例：

```json
{
  "id": "100456",
  "owner_id": "17",
  "req_points": "5000",
  "points_balance": "10000"
}
```

前端不要把这些字段强制转为 Number。展示时可按字符串处理，计算时使用 BigInt 或 decimal 库。

## Points Unit

积分单位为“分”。

| 后端值 | 展示 |
|---|---|
| `"10000"` | 100.00 分 |
| `"5000"` | 50.00 分 |
| `"200"` | 2.00 分 |

展示时建议：

```ts
display = (BigInt(points) / 100n).toString()
```

需要小数格式时自行补齐两位。

## Headers

### X-User-Geo

作品详情 `GET /api/v1/posts/{post_id}` 会执行 ABAC。

如果作品设置了 `geo_limit_code`，前端应传：

```text
X-User-Geo: CN-SH
```

缺失或不匹配会返回：

```json
{ "code": 40310, "msg": "位置受限访问" }
```

### X-Device-ID

用于埋点和 ABAC Environment。

建议前端生成稳定匿名设备 ID，并在以下接口传入：

```text
X-Device-ID: web-device-uuid
```

### X-Trace-ID

可选。客户端可以传入自己的 trace ID；服务端也会在响应 body 和 Header 返回 trace_id。

排查问题时请把 `trace_id` 发给后端。

## ABAC Error UI Mapping

| code | 含义 | UI 建议 |
|---:|---|---|
| 40210 | 积分不足 | 展示获取积分/充值入口 |
| 40310 | 位置受限 | 展示地域限制提示 |
| 40312 | 圈子权限不足 | 展示加入圈子引导 |
| 40400 | 不存在或未公开 | 展示 404 或内容不可见 |
| 40300 | 访问被拒绝 | 隐藏操作或展示无权限 |

## Tracking Events

接口：

```text
POST /api/v1/tracking/events
```

Header：

```text
Authorization: Bearer <token>
X-Device-ID: web-device-uuid
```

Body：

```json
{
  "events": [
    {
      "event_id": "uuid-1234",
      "event_type": "SHARE",
      "resource_id": "100456",
      "timestamp": 1718445817000,
      "payload": {
        "source": "post_detail"
      }
    }
  ]
}
```

约束：

- `events` 必填。
- 单次最多 100 条。
- `event_id`、`event_type`、`resource_id`、`timestamp` 必填。
- `user_id` 不要由前端传，后端从 JWT 取。

`SHARE` 会异步转换为 `SHARE_REWARD` 积分奖励，同一用户同一作品同一天只奖励一次。

## Rate Limit

限流场景：

- 登录：IP 每分钟 20 次。
- 作品详情：用户每分钟 120 次。
- 埋点上报：用户每分钟 60 次。

触发后返回：

```json
{
  "code": 42900,
  "msg": "请求过于频繁，请稍后再试",
  "data": null,
  "trace_id": "req_xxx"
}
```

前端应做按钮防重复点击、埋点批量合并、请求节流，必要时展示稍后重试提示。
