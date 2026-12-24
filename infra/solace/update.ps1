# Adds what the broker needs since you set it up in docs/solace/01-broker-setup.md.
# Safe to repeat. It only adds, and never changes or removes your settings.
#   powershell -ExecutionPolicy Bypass -File infra\solace\update.ps1
$ErrorActionPreference = 'Stop'

$settings = @{}
foreach ($line in [IO.File]::ReadAllLines((Join-Path $PSScriptRoot '..\.env'))) {
    if ($line -match '^([A-Z_]+)=(.*)$') { $settings[$Matches[1]] = $Matches[2] }
}
$token = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("admin:$($settings['SOLACE_ADMIN_PASSWORD'])"))
$headers = @{ Authorization = "Basic $token" }
$vpn = "http://127.0.0.1:8081/SEMP/v2/config/msgVpns/$($settings['SOLACE_VPN'])"

# Queue and topic. Each line is the same as adding a subscription to a queue in the manager UI.
$subscriptions = @(
    , @('q.ledger.user-events', 'finance/user/account/updated/v1')   # phase 4: the ledger needs the timezone
)
foreach ($s in $subscriptions) {
    $uri = "$vpn/queues/$($s[0])/subscriptions"
    $known = @((Invoke-RestMethod -Uri "${uri}?count=100" -Headers $headers -TimeoutSec 10).data | ForEach-Object { $_.subscriptionTopic })
    if ($known -ccontains $s[1]) {
        Write-Host "[ok]    $($s[0]) already receives $($s[1])"
    } else {
        $body = @{ subscriptionTopic = $s[1] } | ConvertTo-Json
        Invoke-RestMethod -Method Post -Uri $uri -Headers $headers -ContentType application/json -Body $body -TimeoutSec 10 | Out-Null
        Write-Host "[added] $($s[0]) now receives $($s[1])" -ForegroundColor Green
    }
}
