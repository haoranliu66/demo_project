param(
    [string]$BaseUrl = "http://localhost:8081"
)

$ErrorActionPreference = "Stop"

function Write-Step {
    param([string]$Name)
    Write-Host ""
    Write-Host "==> $Name"
}

function Invoke-SmokeRequest {
    param(
        [string]$Name,
        [string]$Method,
        [string]$Url,
        [object]$Body = $null,
        [hashtable]$Headers = @{}
    )

    Write-Step $Name
    $requestHeaders = @{}
    foreach ($key in $Headers.Keys) {
        $requestHeaders[$key] = $Headers[$key]
    }

    $params = @{
        Method = $Method
        Uri = $Url
        Headers = $requestHeaders
        TimeoutSec = 20
        UseBasicParsing = $true
    }

    if ($null -ne $Body) {
        $params["ContentType"] = "application/json"
        $params["Body"] = ($Body | ConvertTo-Json -Depth 20 -Compress)
    }

    try {
        $resp = Invoke-WebRequest @params
        Write-Host "HTTP $($resp.StatusCode)"
        Write-Host $resp.Content
        if ([string]::IsNullOrWhiteSpace($resp.Content)) {
            return $null
        }
        return $resp.Content | ConvertFrom-Json
    } catch {
        $statusCode = "unknown"
        $body = ""
        if ($_.Exception.Response) {
            $statusCode = [int]$_.Exception.Response.StatusCode
            $stream = $_.Exception.Response.GetResponseStream()
            if ($stream) {
                $reader = New-Object System.IO.StreamReader($stream)
                $body = $reader.ReadToEnd()
            }
        }
        Write-Host "HTTP $statusCode"
        if ($body) {
            Write-Host $body
        }
        throw "Step '$Name' failed: $($_.Exception.Message)"
    }
}

$BaseUrl = $BaseUrl.TrimEnd("/")
$ts = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
$username = "smoke_api_$ts"
$password = "Password123!"
$deviceID = "smoke-device-$ts"

try {
    Invoke-SmokeRequest -Name "healthz" -Method GET -Url "$BaseUrl/healthz" | Out-Null

    Invoke-SmokeRequest -Name "register" -Method POST -Url "$BaseUrl/api/v1/auth/register" -Body @{
        username = $username
        password = $password
    } | Out-Null

    $login = Invoke-SmokeRequest -Name "login" -Method POST -Url "$BaseUrl/api/v1/auth/login" -Body @{
        username = $username
        password = $password
    }
    $token = $login.data.token
    if ([string]::IsNullOrWhiteSpace($token)) {
        throw "login did not return data.token"
    }
    $authHeaders = @{ Authorization = "Bearer $token" }

    Invoke-SmokeRequest -Name "users/me" -Method GET -Url "$BaseUrl/api/v1/users/me" -Headers $authHeaders | Out-Null

    $create = Invoke-SmokeRequest -Name "create post" -Method POST -Url "$BaseUrl/api/v1/posts" -Headers $authHeaders -Body @{
        title = "Smoke API $ts"
        description = "smoke api script"
        content_url = "https://example.com/smoke-api.jpg"
        thumbnail_url = "https://example.com/smoke-api-thumb.jpg"
        req_points = "0"
        req_group_id = "0"
        geo_limit_code = ""
    }
    $postID = $create.data.post.id
    if ([string]::IsNullOrWhiteSpace($postID)) {
        throw "create post did not return data.post.id"
    }

    Invoke-SmokeRequest -Name "publish post" -Method POST -Url "$BaseUrl/api/v1/posts/$postID/publish" -Headers $authHeaders | Out-Null

    Invoke-SmokeRequest -Name "public posts" -Method GET -Url "$BaseUrl/api/v1/posts/public?page=1&page_size=20" | Out-Null

    $detailHeaders = @{
        Authorization = "Bearer $token"
        "X-Device-ID" = $deviceID
    }
    Invoke-SmokeRequest -Name "get post detail" -Method GET -Url "$BaseUrl/api/v1/posts/$postID" -Headers $detailHeaders | Out-Null

    $trackingHeaders = @{
        Authorization = "Bearer $token"
        "X-Device-ID" = $deviceID
    }
    Invoke-SmokeRequest -Name "tracking/events" -Method POST -Url "$BaseUrl/api/v1/tracking/events" -Headers $trackingHeaders -Body @{
        events = @(
            @{
                event_id = "smoke-share-$ts"
                event_type = "SHARE"
                resource_id = "$postID"
                timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
                payload = @{
                    source = "smoke-api"
                }
            }
        )
    } | Out-Null

    Write-Host ""
    Write-Host "Smoke test completed."
    Write-Host "username=$username"
    Write-Host "post_id=$postID"
} catch {
    Write-Error $_
    exit 1
}
