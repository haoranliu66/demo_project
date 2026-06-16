# Tracking Events Smoke Test

Run from PowerShell.

1. Start infrastructure:

```powershell
Set-Location F:\project\demo_project\photo_community
docker compose up -d
```

2. Start the API:

```powershell
Set-Location F:\project\demo_project\photo_community\backend
go run .\cmd\api
```

3. Start the worker in another terminal:

```powershell
Set-Location F:\project\demo_project\photo_community\backend
go run .\cmd\worker
```

4. Register and login user A, then create and publish a work:

```powershell
$base = "http://localhost:8080/api/v1"
$suffix = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$password = "password123"

$a = @{ username = "track_a_$suffix"; password = $password }
Invoke-RestMethod -Method Post -Uri "$base/auth/register" -ContentType "application/json" -Body ($a | ConvertTo-Json)
$loginA = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType "application/json" -Body ($a | ConvertTo-Json)
$headersA = @{
  Authorization = "Bearer $($loginA.data.token)"
  "X-Device-ID" = "device-smoke"
}

$draft = Invoke-RestMethod -Method Post -Uri "$base/posts" -Headers $headersA -ContentType "application/json" -Body (@{
  title = "Tracking smoke"
  content_url = "https://example.com/tracking.jpg"
  req_points = "0"
} | ConvertTo-Json)
$postID = $draft.data.post.id
Invoke-RestMethod -Method Post -Uri "$base/posts/$postID/publish" -Headers $headersA -ContentType "application/json" -Body "{}"
```

5. Upload one SHARE tracking event:

```powershell
$eventID = "share-$suffix"
Invoke-RestMethod -Method Post -Uri "$base/tracking/events" -Headers $headersA -ContentType "application/json" -Body (@{
  events = @(
    @{
      event_id = $eventID
      event_type = "SHARE"
      resource_id = "$postID"
      timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
      payload = @{ source = "post_detail" }
    }
  )
} | ConvertTo-Json -Depth 8)
```

6. Verify the worker consumed `tracking_events`, emitted `SHARE_REWARD` to `economy_events`, and the economy consumer wrote ledger and balance:

```powershell
Start-Sleep -Seconds 5
docker exec photo-community-mysql mysql -uphoto -pphoto123 photo_community -e `
  "SELECT username, points_balance FROM user_account WHERE username='track_a_$suffix';
   SELECT action_type, points_delta, idempotent_key, balance_after
   FROM points_ledger
   WHERE related_resource_id=$postID
   ORDER BY id;"
```

Expected:

- `points_ledger` contains `SHARE_REWARD`.
- `user_account.points_balance` increased by `200` after the publish deduction settles. If publish deduction has also settled, user A should be `9200` (`10000 - 1000 + 200`).

7. Upload the same SHARE event again on the same day. The `SHARE_REWARD` idempotent key is `share:{userID}:{resourceID}:{yyyyMMdd}`, so it should not reward twice:

```powershell
Invoke-RestMethod -Method Post -Uri "$base/tracking/events" -Headers $headersA -ContentType "application/json" -Body (@{
  events = @(
    @{
      event_id = "$eventID-repeat"
      event_type = "SHARE"
      resource_id = "$postID"
      timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
    }
  )
} | ConvertTo-Json -Depth 8)
Start-Sleep -Seconds 5
docker exec photo-community-mysql mysql -uphoto -pphoto123 photo_community -e `
  "SELECT action_type, points_delta, idempotent_key
   FROM points_ledger
   WHERE related_resource_id=$postID AND action_type='SHARE_REWARD';"
```

Expected: only one `SHARE_REWARD` ledger row for the same user/work/date.

8. Trigger rate limiting by sending more than 60 tracking requests within one minute:

```powershell
1..65 | ForEach-Object {
  try {
    Invoke-RestMethod -Method Post -Uri "$base/tracking/events" -Headers $headersA -ContentType "application/json" -Body (@{
      events = @(
        @{
          event_id = "rate-$suffix-$_"
          event_type = "CLICK"
          resource_id = "$postID"
          timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        }
      )
    } | ConvertTo-Json -Depth 8)
  } catch {
    $_.ErrorDetails.Message
  }
}
```

Expected: later responses return HTTP `429` with code `42900`.
