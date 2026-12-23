# Runs or tests the service with the settings from infra\.env.
#   powershell -ExecutionPolicy Bypass -File dev.ps1 run
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test
param([ValidateSet('run', 'test')][string]$Command = 'run')
$ErrorActionPreference = 'Stop'

$envFile = Join-Path $PSScriptRoot '..\infra\.env'
if (-not (Test-Path $envFile)) { throw 'infra\.env is missing. Run infra\setup.ps1 first.' }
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
