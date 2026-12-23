# Prepares local infrastructure. Safe to run repeatedly.
#   powershell -ExecutionPolicy Bypass -File infra\setup.ps1
$ErrorActionPreference = 'Stop'
$infra = $PSScriptRoot
$envFile = Join-Path $infra '.env'

function Assert-Success($what) {
    if ($LASTEXITCODE -ne 0) { throw "$what failed (exit code $LASTEXITCODE)." }
}

# 1. Fill every empty password in .env, keeping any value that is already set.
#    Settings that were added to .env.example later are added to .env too.
$current = @()
if (Test-Path $envFile) { $current = [IO.File]::ReadAllLines($envFile) }
$known = $current | ForEach-Object { if ($_ -match '^([A-Z_]+)=') { $Matches[1] } }
$example = [IO.File]::ReadAllLines((Join-Path $infra '.env.example'))
if ($current) {
    $current += $example | Where-Object { $_ -match '^([A-Z_]+)=' -and $known -notcontains $Matches[1] }
} else {
    $current = $example
}
$rng = [Security.Cryptography.RandomNumberGenerator]::Create()
$settings = @{}
$lines = foreach ($line in $current) {
    if ($line -match '^([A-Z_]+_PASSWORD)=\s*$') {
        $bytes = New-Object byte[] 24
        $rng.GetBytes($bytes)
        $line = $Matches[1] + '=' + (($bytes | ForEach-Object { $_.ToString('x2') }) -join '')
    }
    if ($line -match '^([A-Z_]+)=(.*)$') { $settings[$Matches[1]] = $Matches[2] }
    $line
}
[IO.File]::WriteAllLines($envFile, [string[]]$lines)
Write-Host 'Settings: infra\.env is ready.'

# 2. Start the existing PostgreSQL container and create the service databases.
$pg = $settings['POSTGRES_CONTAINER']
docker start $pg | Out-Null
Assert-Success "Starting PostgreSQL container '$pg'"
$ready = $false
for ($i = 0; $i -lt 30 -and -not $ready; $i++) {
    docker exec $pg pg_isready -q -h localhost
    $ready = $LASTEXITCODE -eq 0
    if (-not $ready) { Start-Sleep -Seconds 1 }
}
if (-not $ready) { throw 'PostgreSQL did not become ready within 30 seconds.' }

$names = 'USER_DB_PASSWORD', 'LEDGER_DB_PASSWORD', 'BUDGET_DB_PASSWORD', 'REPORT_DB_PASSWORD'
foreach ($n in $names) { Set-Item "env:$n" $settings[$n] }
try {
    # Only variable names are passed as arguments, so passwords stay out of the process list.
    $OutputEncoding = [Text.Encoding]::ASCII
    $flags = $names | ForEach-Object { '-e', $_ }
    [IO.File]::ReadAllText((Join-Path $infra 'postgres\init.sql')) |
        docker exec -i @flags $pg sh -c 'psql -X -q -U "${POSTGRES_USER:-postgres}" -d postgres'
    Assert-Success 'Creating the service databases'
} finally {
    foreach ($n in $names) { Remove-Item "env:$n" -ErrorAction SilentlyContinue }
}
Write-Host 'PostgreSQL: user_db, ledger_db, budget_db and report_db are ready.'

# 3. Start Redis and Solace, and wait until both can be used.
docker compose --env-file $envFile -f (Join-Path $infra 'docker-compose.yml') up -d --wait
Assert-Success 'Starting Redis and Solace'
Write-Host 'Redis: ready.'
Write-Host 'Solace: ready. Manager UI: http://localhost:8081 (user admin, password in infra\.env).'
