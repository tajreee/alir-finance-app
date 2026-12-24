# Shows the messages that could not be handled, and sends them again.
#   powershell -ExecutionPolicy Bypass -File infra\solace\dead-messages.ps1
#   powershell -ExecutionPolicy Bypass -File infra\solace\dead-messages.ps1 -Resend q.report.ledger-events
# Find and fix the cause first. Otherwise the messages come straight back.
# The guide is docs/solace/07-dead-messages.md.
param([string]$Resend, [string]$Vpn)
$ErrorActionPreference = 'Stop'

$settings = @{}
foreach ($line in [IO.File]::ReadAllLines((Join-Path $PSScriptRoot '..\.env'))) {
    if ($line -match '^([A-Z_]+)=(.*)$') { $settings[$Matches[1]] = $Matches[2] }
}
if (-not $Vpn) { $Vpn = $settings['SOLACE_VPN'] }
$token = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("admin:$($settings['SOLACE_ADMIN_PASSWORD'])"))

function Invoke-Semp($method, $api, $path, $body) {
    $arguments = @{
        Method = $method; Uri = "http://127.0.0.1:8081/SEMP/v2/$api/msgVpns/$Vpn/$path"; TimeoutSec = 10
        Headers = @{ Authorization = "Basic $token" }; ContentType = 'application/json'
    }
    if ($body) { $arguments.Body = $body | ConvertTo-Json }
    Invoke-RestMethod @arguments
}

function Get-Messages($queue) { @((Invoke-Semp Get monitor "queues/$queue/msgs?count=100").data | Where-Object { $_ }) }

if (-not $Resend) {
    $found = $false
    $queues = @((Invoke-Semp Get config 'queues?count=100').data)
    foreach ($queue in $queues) {
        $name = $queue.deadMsgQueue
        if ($queues.queueName -cnotcontains $name) { continue } # a dead message queue itself has no other one
        foreach ($m in Get-Messages $name) {
            $found = $true
            [pscustomobject]@{
                Queue = $queue.queueName; Message = $m.msgId; Bytes = $m.attachmentSize + $m.contentSize
                Arrived = [DateTimeOffset]::FromUnixTimeSeconds($m.spooledTime).LocalDateTime
            }
        }
    }
    if (-not $found) { Write-Host 'There are no dead messages.' -ForegroundColor Green }
    return
}

$dead = (Invoke-Semp Get config "queues/$Resend").data.deadMsgQueue
$count = 0
while ($messages = Get-Messages $dead) {
    foreach ($m in $messages) {
        # Copy first and delete afterwards. If this stops in between, the message
        # exists twice, which does no harm. The other way round it could be lost.
        Invoke-Semp Put action "queues/$Resend/copyMsgFromQueue" @{ replicationGroupMsgId = $m.replicationGroupMsgId; sourceQueueName = $dead } | Out-Null
        Invoke-Semp Put action "queues/$dead/msgs/$($m.msgId)/delete" @{} | Out-Null
        $count++
    }
    if ($count -ge 1000) { break } # stop if messages come back as fast as we send them
}
Write-Host "Sent $count message(s) to $Resend again. Look at the log of the service, then run this script without -Resend."
