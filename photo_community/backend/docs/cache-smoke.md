# Redis Cache Layer Smoke Test

以下步骤在 PowerShell 中执行，工作目录为 `F:\project\demo_project\photo_community\backend`。

## 1. 启动依赖

```powershell
cd F:\project\demo_project\photo_community
docker compose up -d
docker ps
```

确认 MySQL、Redis、Kafka、Zookeeper 都是 running/healthy。

## 2. 启动 API 和 Worker

打开两个 PowerShell 窗口：

```powershell
cd F:\project\demo_project\photo_community\backend
go run .\cmd\api
```

```powershell
cd F:\project\demo_project\photo_community\backend
go run .\cmd\worker
```

## 3. 注册登录用户 A

```powershell
$base = "http://localhost:8080/api/v1"
$ts = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
$userA = "cache_a_$ts"
$password = "Password123!"

Invoke-RestMethod -Method Post -Uri "$base/auth/register" `
  -ContentType "application/json" `
  -Body (@{ username = $userA; password = $password } | ConvertTo-Json -Compress)

$loginA = Invoke-RestMethod -Method Post -Uri "$base/auth/login" `
  -ContentType "application/json" `
  -Body (@{ username = $userA; password = $password } | ConvertTo-Json -Compress)

$tokenA = $loginA.data.token
```

## 4. 创建并发布作品

```powershell
$post = Invoke-RestMethod -Method Post -Uri "$base/posts" `
  -Headers @{ Authorization = "Bearer $tokenA" } `
  -ContentType "application/json" `
  -Body (@{
    title = "Cache Smoke"
    description = "cache smoke test"
    content_url = "https://example.com/cache.jpg"
    thumbnail_url = "https://example.com/cache-thumb.jpg"
    req_points = "0"
    req_group_id = "0"
    geo_limit_code = ""
  } | ConvertTo-Json -Compress)

$postID = $post.data.post.id

Invoke-RestMethod -Method Post -Uri "$base/posts/$postID/publish" `
  -Headers @{ Authorization = "Bearer $tokenA" }
```

## 5. 第一次访问作品详情，确认写入缓存

```powershell
Invoke-RestMethod -Method Get -Uri "$base/posts/$postID" `
  -Headers @{ Authorization = "Bearer $tokenA" }

docker exec photo-community-redis redis-cli get "post:$postID:abac"
docker exec photo-community-redis redis-cli get "post:$postID:detail"
```

应看到 `post:{id}:abac` 和 `post:{id}:detail` 有 JSON 内容。

## 6. 第二次访问作品详情，确认缓存仍存在

```powershell
Invoke-RestMethod -Method Get -Uri "$base/posts/$postID" `
  -Headers @{ Authorization = "Bearer $tokenA" }

docker exec photo-community-redis redis-cli ttl "post:$postID:abac"
docker exec photo-community-redis redis-cli ttl "post:$postID:detail"
```

TTL 应为正数，表示缓存命中路径可用。

## 7. 访问公开列表，确认公开列表缓存

```powershell
Invoke-RestMethod -Method Get -Uri "$base/posts/public?page=1&page_size=20"

docker exec photo-community-redis redis-cli get "posts:public:page:1:size:20"
```

应看到公开作品列表 JSON。

## 8. 付费查看后确认积分缓存失效

创建一个付费作品，或将测试作品设置为付费后发布。用户访问并产生 `VIEW_DEDUCT` 后，等待 worker 消费：

```powershell
Start-Sleep -Seconds 5
docker exec photo-community-redis redis-cli get "user:<viewer_user_id>:points"
```

预期：该 key 被删除，或后续再次鉴权时重新从 MySQL 加载并写入新余额。

## 9. 修改或发布作品后确认作品缓存删除

对 DRAFT 作品执行编辑，或发布作品后检查：

```powershell
docker exec photo-community-redis redis-cli get "post:$postID:abac"
docker exec photo-community-redis redis-cli get "post:$postID:detail"
```

预期：对应 key 已被删除，下一次访问会重新从 MySQL 加载。

## 10. Redis 停止后验证降级

```powershell
docker stop photo-community-redis

Invoke-RestMethod -Method Get -Uri "$base/posts/$postID" `
  -Headers @{ Authorization = "Bearer $tokenA" }

Invoke-RestMethod -Method Get -Uri "$base/posts/public?page=1&page_size=20"
```

预期：接口不应因为 Redis 故障直接返回 500，应降级查询 MySQL。

恢复 Redis：

```powershell
docker start photo-community-redis
```
