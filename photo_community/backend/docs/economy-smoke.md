# Economy Kafka Smoke Test

Run infrastructure and the API first:

```powershell
Set-Location F:\project\demo_project\photo_community
docker compose up -d

Set-Location .\backend
go run .\cmd\api
```

In a second PowerShell terminal, register user A, create a free draft, and publish it before starting the worker:

```powershell
$base = "http://localhost:8080/api/v1"
$suffix = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$password = "password123"

$a = @{ username = "smoke_a_$suffix"; password = $password }
Invoke-RestMethod -Method Post -Uri "$base/auth/register" -ContentType "application/json" -Body ($a | ConvertTo-Json)
$loginA = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ($a | ConvertTo-Json)
$headersA = @{ Authorization = "Bearer $($loginA.data.token)" }

$draft = Invoke-RestMethod -Method Post -Uri "$base/posts" -Headers $headersA -ContentType "application/json" -Body (@{
    title = "Economy smoke"
    content_url = "https://example.com/economy.jpg"
    req_points = "0"
} | ConvertTo-Json)
$postID = $draft.data.post.id

Invoke-RestMethod -Method Post -Uri "$base/posts/$postID/publish" -Headers $headersA -ContentType "application/json" -Body "{}"
```

Start the worker in a third terminal. It must consume the publish event already in Kafka:

```powershell
Set-Location F:\project\demo_project\photo_community\backend
go run .\cmd\worker
```

Verify the fixed publish fee and set the published work's view price to 5000 for this smoke test:

```powershell
docker exec photo-community-mysql mysql -uphoto -pphoto123 photo_community -e `
  "SELECT username, points_balance FROM user_account WHERE username='smoke_a_$suffix'; UPDATE posts_resource SET req_points=5000 WHERE id=$postID;"
```

Register user B and view the paid work twice on the same day:

```powershell
$b = @{ username = "smoke_b_$suffix"; password = $password }
Invoke-RestMethod -Method Post -Uri "$base/auth/register" -ContentType "application/json" -Body ($b | ConvertTo-Json)
$loginB = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ($b | ConvertTo-Json)
$headersB = @{ Authorization = "Bearer $($loginB.data.token)" }

Invoke-RestMethod -Method Get -Uri "$base/posts/$postID" -Headers $headersB
Start-Sleep -Seconds 3
Invoke-RestMethod -Method Get -Uri "$base/posts/$postID" -Headers $headersB
Start-Sleep -Seconds 3

docker exec photo-community-mysql mysql -uphoto -pphoto123 photo_community -e `
  "SELECT username, points_balance FROM user_account WHERE username IN ('smoke_a_$suffix','smoke_b_$suffix'); SELECT action_type, points_delta, idempotent_key, balance_after FROM points_ledger WHERE related_resource_id=$postID ORDER BY id;"
```

Expected results:

- User A balance is `9000`.
- User B balance is `5000` after both views.
- Ledger has one `PUBLISH_DEDUCT` entry and one `VIEW_DEDUCT` entry.
- The view key is `view:{userID}:{postID}:{yyyyMMdd}`, so the second same-day view does not deduct again.
