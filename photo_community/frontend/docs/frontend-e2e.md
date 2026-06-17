# Frontend E2E 人工联调手册

本文档用于在浏览器中手工验证摄影创作者社区前后端闭环。当前推荐先使用“本地 API/Worker + Docker 中间件”开发模式，稳定后再切换完整 Docker 模式。

## A. 启动环境

### 模式 1：本地 API/Worker + Docker 中间件（推荐开发模式）

启动 MySQL / Redis / Kafka / Zookeeper：

```powershell
cd F:/project/demo_project/photo_community/backend
docker compose up -d mysql redis kafka zookeeper
```

启动本地 API：

```powershell
cd F:/project/demo_project/photo_community/backend
go run ./cmd/api
```

启动本地 Worker：

```powershell
cd F:/project/demo_project/photo_community/backend
go run ./cmd/worker
```

检查 API：

```text
http://localhost:8080/healthz
```

前端开发环境使用 Vite proxy：

```text
frontend/.env.development
VITE_API_BASE_URL=/api/v1
VITE_DEFAULT_USER_GEO=CN-SH
```

启动前端：

```powershell
cd F:/project/demo_project/photo_community/frontend
npm run dev
```

打开：

```text
http://127.0.0.1:5173/
```

本地开发模式下，浏览器请求 `/api/v1/...`，Vite 会代理到 `http://localhost:8080/api/v1/...`。

### 模式 2：完整 Docker 模式

后端 API 和 Worker 也放入 Docker：

```powershell
cd F:/project/demo_project/photo_community/backend
docker compose up -d --build
```

检查 API：

```text
http://localhost:8081/healthz
```

前端如需直连完整 Docker API，可参考：

```text
frontend/.env.docker.example
VITE_API_BASE_URL=http://localhost:8081/api/v1
VITE_DEFAULT_USER_GEO=CN-SH
```

端口差异：

- 本地 Go API：`http://localhost:8080`
- 完整 Docker API：`http://localhost:8081`
- 前端 Vite：`http://127.0.0.1:5173`

## B. 用户 A 流程

1. 打开注册页。
2. 点击“生成测试用户”。
3. 确认自动填入：
   - `username = user_时间戳`
   - `password = 123456`
   - `registered_geo = CN-SH`
4. 提交注册用户 A。
5. 注册成功后自动跳转 `/login`，登录页会自动填入刚注册的 username，密码默认 `123456`。
6. 登录用户 A。
7. 登录成功后应跳转 `/dashboard`。
8. 在 Dashboard 确认显示 `username`、`user_id`、`points_balance`、当前 `X-User-Geo`、当前 `X-Device-ID` 前缀。
9. 进入“创建作品”。
10. 点击“填充示例作品”。
11. 确认测试作品字段：
   - `req_points = 5000`
   - `req_group_id = 0`
   - `geo_limit_code = CN-SH`
12. 提交创建草稿，成功后应跳转 `/posts/me`。
13. 在“我的作品”页筛选 `DRAFT`，找到该作品。
14. 点击“发布”。
15. 发布成功后列表会重新拉取。发布会异步扣除 `1000`，即 `10.00` 分。
16. 进入“公开作品”页，点击“刷新”。
17. 确认作品出现在公开列表。
18. 点击作品卡片进入详情。
19. 点击“分享”。
20. Network 中应看到 `POST /tracking/events`。
21. 等待 Worker 消费 Kafka 后，用户 A 应获得 `SHARE_REWARD +200`。

检查积分流水：

```powershell
docker exec photo-community-mysql mysql -uphoto -pphoto123 photo_community -e "SELECT id,user_id,action_type,points_delta,related_resource_id,idempotent_key,created_at FROM points_ledger WHERE action_type='SHARE_REWARD' ORDER BY id DESC LIMIT 10;"
```

## C. 用户 B 流程

1. 点击 Header 的“退出”退出用户 A。
2. 注册用户 B。
3. 登录用户 B。
4. 确保顶部地域为 `CN-SH`。
5. 访问用户 A 的付费作品详情。
6. 成功访问后，页面会提示扣费由后端 Worker 异步处理，余额可能稍有延迟。
7. 等待 Worker 消费 Kafka 后，用户 B 应被 `VIEW_DEDUCT -5000`。

检查积分流水：

```powershell
docker exec photo-community-mysql mysql -uphoto -pphoto123 photo_community -e "SELECT id,user_id,action_type,points_delta,related_resource_id,idempotent_key,created_at FROM points_ledger WHERE action_type='VIEW_DEDUCT' ORDER BY id DESC LIMIT 10;"
```

8. 用户 B 当天重复访问同一作品，不应重复扣费。

## D. 地域限制

1. 将 Header 顶部地域切换为 `CN-BJ`。
2. 访问 `geo_limit_code = CN-SH` 的作品。
3. 应看到详情页局部错误 UI：`40310 地域受限`。
4. 错误 UI 应显示 `code` 和 `trace_id`。
5. 切换回 `CN-SH`。
6. 再次访问该作品，应成功。

## E. 限流

1. 打开：

```text
http://127.0.0.1:5173/dev/manual-test
```

2. 确认页面顶部显示“仅开发测试使用”。
3. 输入一个可访问的 `post_id`。如果刚访问过详情页，页面会默认填入最近访问的 `post_id`。
4. 点击“限流测试：连续请求 tracking/events”。
5. 页面会连续发送 65 次 `POST /tracking/events`，`event_type = CLICK`。
6. 预期出现 `42900`。
7. 记录页面显示的成功次数、失败次数、最后一次错误 `code/msg/trace_id`。
8. 点击“限流测试：连续请求作品详情”。
9. 页面会连续发送 130 次 `GET /posts/{post_id}`。
10. 预期出现 `42900`，页面会显示是否出现过 `42900`。

## F. 排查

### 浏览器 Network

1. 打开 DevTools。
2. 切到 Network 面板。
3. 勾选 Preserve log。
4. 重新执行登录、详情访问、分享或限流操作。
5. 点击目标请求，查看 Headers 和 Response。

登录态请求应包含：

```text
Authorization: Bearer <token>
X-User-Geo: CN-SH / CN-BJ / CN-GD
X-Device-ID: <固定 UUID>
```

说明：

- 本地开发模式下请求 URL 会显示为 `http://127.0.0.1:5173/api/v1/...`，由 Vite proxy 转发到 `http://localhost:8080`。
- 完整 Docker 模式可直接请求 `http://localhost:8081/api/v1/...`。
- `Authorization` 登录后自动注入。
- `X-User-Geo` 来自 Header 下拉框或 `/dev/manual-test` 页面，写入 localStorage。
- `X-Device-ID` 保存在 `localStorage.photo-community-device-id`，同一浏览器保持不变。
- 后端响应体和 `X-Trace-ID` 响应头可用于排查。

### CORS

后端允许的开发源默认包含：

```text
http://localhost:5173
http://127.0.0.1:5173
```

如需调整，设置：

```text
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

### 后端日志

```powershell
cd F:/project/demo_project/photo_community/backend
docker compose logs -f api
docker compose logs -f worker
```

本地 Go run 模式下，API 和 Worker 日志分别在对应 PowerShell 窗口中查看。

### 余额延迟

积分扣减和分享奖励依赖 Kafka + Worker 异步消费：

- `SHARE` tracking 事件会异步转换为 `SHARE_REWARD +200`。
- 访问付费作品会异步投递 `VIEW_DEDUCT -req_points`。
- 前端不会立即本地强扣余额。
- Dashboard 和详情页提供“刷新余额”按钮。
