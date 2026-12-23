# Runs or tests the service with the settings from infra\.env.
#   powershell -ExecutionPolicy Bypass -File dev.ps1 run          on Windows, without Solace
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test         all tests except the Solace ones
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test-solace  tests for TODO(solace-2), in Linux
#   powershell -ExecutionPolicy Bypass -File dev.ps1 docker       build and start in Linux, with Solace
param([ValidateSet('run', 'test', 'test-solace', 'docker')][string]$Command = 'run')
$ErrorActionPreference = 'Stop'

$infra = Join-Path $PSScriptRoot '..\infra'
$envFile = Join-Path $infra '.env'
if (-not (Test-Path $envFile)) { throw 'infra\.env is missing. Run infra\setup.ps1 first.' }

if ($Command -in 'test-solace', 'docker') {
    $compose = 'compose', '--env-file', $envFile, '-f', (Join-Path $infra 'docker-compose.yml')
    if ($Command -eq 'test-solace') {
        docker @compose --profile test run --rm user-service-solace-test
        exit $LASTEXITCODE
    }
    docker @compose --profile app up -d --build user-service
    if ($LASTEXITCODE -eq 0) {
        Write-Host 'Started on http://127.0.0.1:8001'
        Write-Host 'Follow the log: docker logs -f finance-user-service'
        Write-Host 'Stop it:        docker stop finance-user-service'
    }
    exit $LASTEXITCODE
}

$password = $null
foreach ($line in [IO.File]::ReadAllLines($envFile)) {
    if ($line -match '^USER_DB_PASSWORD=(.+)$') { $password = $Matches[1] }
}
if (-not $password) { throw 'USER_DB_PASSWORD is empty. Run infra\setup.ps1 first.' }
# Unencrypted, which is acceptable only because the database is on this computer.
$url = "postgres://user_svc:$([Uri]::EscapeDataString($password))@localhost:5432/user_db?sslmode=disable"

$name = if ($Command -eq 'run') { 'DATABASE_URL' } else { 'TEST_DATABASE_URL' }
$previous = [Environment]::GetEnvironmentVariable($name)
Push-Location $PSScriptRoot
try {
    Set-Item "env:$name" $url
    if ($Command -eq 'run') { go run ./cmd/user-service } else { go test ./... }
    $code = $LASTEXITCODE
} finally {
    if ($previous) { Set-Item "env:$name" $previous } else { Remove-Item "env:$name" }
    Pop-Location
}
exit $code
