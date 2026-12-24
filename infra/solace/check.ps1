# Checks the broker configuration: your work for TODO(solace-1), and what update.ps1 added since. Changes nothing.
#   powershell -ExecutionPolicy Bypass -File infra\solace\check.ps1
param([string]$Vpn)
$ErrorActionPreference = 'Stop'

$settings = @{}
foreach ($line in [IO.File]::ReadAllLines((Join-Path $PSScriptRoot '..\.env'))) {
    if ($line -match '^([A-Z_]+)=(.*)$') { $settings[$Matches[1]] = $Matches[2] }
}
if (-not $Vpn) { $Vpn = $settings['SOLACE_VPN'] }
$token = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("admin:$($settings['SOLACE_ADMIN_PASSWORD'])"))

function Get-Semp($path) {
    $uri = "http://localhost:8081/SEMP/v2/config/$path" + '?count=100'
    , @((Invoke-RestMethod -Uri $uri -Headers @{ Authorization = "Basic $token" } -TimeoutSec 10).data)
}

$script:failed = 0
function Test-Requirement([bool]$ok, [string]$what, [string]$hint) {
    if ($ok) { Write-Host "[ok]   $what" -ForegroundColor Green }
    else {
        $script:failed++
        Write-Host "[todo] $what" -ForegroundColor Yellow
        if ($hint) { Write-Host "       $hint" }
    }
}

# Solace wildcards: "*" matches the rest of one level, a final ">" matches one or more levels.
function Test-Topic([string]$subscription, [string]$topic) {
    $s = $subscription.Split('/'); $t = $topic.Split('/')
    for ($i = 0; $i -lt $s.Count; $i++) {
        if ($s[$i] -ceq '>' -and $i -eq $s.Count - 1) { return $t.Count -gt $i }
        if ($i -ge $t.Count) { return $false }
        if ($s[$i].EndsWith('*')) {
            if (-not $t[$i].StartsWith($s[$i].TrimEnd('*'), [StringComparison]::Ordinal)) { return $false }
        } elseif ($s[$i] -cne $t[$i]) { return $false }
    }
    return $s.Count -eq $t.Count
}

$v = (Get-Semp 'msgVpns') | Where-Object { $_.msgVpnName -ceq $Vpn }
Test-Requirement ([bool]$v) "Message VPN '$Vpn' exists" 'Create it first. Everything else lives inside it.'
if (-not $v) { exit 1 }
Test-Requirement $v.enabled 'The VPN is enabled'
Test-Requirement ($v.maxMsgSpoolUsage -gt 0) 'The VPN has a message spool quota' 'With a quota of 0 the broker cannot store guaranteed messages.'
Test-Requirement ($v.authenticationBasicEnabled -and $v.authenticationBasicType -eq 'internal') 'Clients must log in with a password stored on the broker' 'Look at the basic authentication type in the VPN access settings.'

$users = Get-Semp "msgVpns/$Vpn/clientUsernames"
$acls = Get-Semp "msgVpns/$Vpn/aclProfiles"
$profiles = Get-Semp "msgVpns/$Vpn/clientProfiles"
$queues = Get-Semp "msgVpns/$Vpn/queues"

$default = $users | Where-Object { $_.clientUsername -ceq 'default' }
Test-Requirement (-not $default -or -not $default.enabled) "The 'default' client user is disabled" 'Otherwise anyone who can reach the broker could connect.'

foreach ($name in 'user-service', 'ledger-service', 'budget-service', 'report-service') {
    $u = $users | Where-Object { $_.clientUsername -ceq $name }
    Test-Requirement ($u -and $u.enabled) "Client user '$name' exists and is enabled"
    if (-not $u) { continue }
    $acl = $acls | Where-Object { $_.aclProfileName -ceq $u.aclProfileName }
    Test-Requirement ($acl.clientConnectDefaultAction -eq 'allow') "'$name' is allowed to connect" 'New ACL profiles refuse connections by default.'
    Test-Requirement ($acl.publishTopicDefaultAction -eq 'disallow') "'$name' cannot publish to every topic" 'Disallow by default, then add exceptions.'
    $p = $profiles | Where-Object { $_.clientProfileName -ceq $u.clientProfileName }
    if ($name -in 'user-service', 'ledger-service') {
        Test-Requirement $p.allowGuaranteedMsgSendEnabled "'$name' may send guaranteed messages" 'This is a client profile setting.'
        $own = if ($name -eq 'user-service') { 'finance/user/account/registered/v1' } else { 'finance/ledger/transaction/created/v1' }
        $exceptions = Get-Semp "msgVpns/$Vpn/aclProfiles/$([Uri]::EscapeDataString($u.aclProfileName))/publishTopicExceptions"
        $match = $exceptions | Where-Object { $_ -and (Test-Topic $_.publishTopicException $own) }
        Test-Requirement ([bool]$match) "'$name' may publish $own" 'Add a publish topic exception to its ACL profile.'
    }
    if ($name -ne 'user-service') {
        Test-Requirement $p.allowGuaranteedMsgReceiveEnabled "'$name' may receive guaranteed messages" 'This is a client profile setting.'
    }
}

$ledger = 'finance/ledger/transaction/created/v1', 'finance/ledger/transaction/updated/v1',
          'finance/ledger/transaction/deleted/v1', 'finance/ledger/category/changed/v1'
$expected = @(
    @{ Queue = 'q.ledger.user-events';   Owner = 'ledger-service'; Topics = @('finance/user/account/registered/v1', 'finance/user/account/updated/v1') }
    @{ Queue = 'q.budget.ledger-events'; Owner = 'budget-service'; Topics = $ledger }
    @{ Queue = 'q.report.ledger-events'; Owner = 'report-service'; Topics = $ledger + 'finance/ledger/account/changed/v1' }
)
foreach ($e in $expected) {
    $q = $queues | Where-Object { $_.queueName -ceq $e.Queue }
    Test-Requirement ([bool]$q) "Queue '$($e.Queue)' exists"
    if (-not $q) { continue }
    Test-Requirement ($q.ingressEnabled -and $q.egressEnabled) "  accepts and delivers messages" 'Enable both incoming and outgoing.'
    Test-Requirement ($q.owner -ceq $e.Owner -and $q.permission -eq 'no-access') "  only $($e.Owner) can consume it" 'Set the owner, and give everyone else no access.'
    Test-Requirement ($q.redeliveryEnabled -and $q.maxRedeliveryCount -gt 0) '  has a redelivery limit' '0 means retry forever.'
    $dmq = $queues | Where-Object { $_.queueName -ceq $q.deadMsgQueue }
    Test-Requirement ($q.deadMsgQueue -and $dmq -and $dmq.ingressEnabled) '  has a dead message queue that exists' 'If the named queue is missing, failed messages are silently discarded.'
    $subs = Get-Semp "msgVpns/$Vpn/queues/$([Uri]::EscapeDataString($e.Queue))/subscriptions"
    foreach ($topic in $e.Topics) {
        $match = $subs | Where-Object { $_ -and (Test-Topic $_.subscriptionTopic $topic) }
        Test-Requirement ([bool]$match) "  receives $topic"
    }
}

if ($script:failed) { Write-Host "`n$($script:failed) item(s) left."; exit 1 }
Write-Host "`nThe broker is configured correctly." -ForegroundColor Green
