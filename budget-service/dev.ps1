# Runs or tests the service with the settings from infra\.env.
#   powershell -ExecutionPolicy Bypass -File dev.ps1 run          on Windows, without Solace
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test         all tests except the Solace ones
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test-solace  Solace tests, in Linux
#   powershell -ExecutionPolicy Bypass -File dev.ps1 docker       build and start in Linux, with Solace
param([ValidateSet('run', 'test', 'test-solace', 'docker')][string]$Command = 'run')
$ErrorActionPreference = 'Stop'

$infra = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\infra'))
$envFile = Join-Path $infra '.env'
if (-not (Test-Path $envFile)) { throw 'infra\.env is missing. Run infra\setup.ps1 first.' }
$settings = @{}
foreach ($line in [IO.File]::ReadAllLines($envFile)) {
    if ($line -match '^([A-Z_]+)=(.*)$') { $settings[$Matches[1]] = $Matches[2] }
}
if (-not $settings['BUDGET_DB_PASSWORD']) { throw 'BUDGET_DB_PASSWORD is missing in infra\.env. Run infra\setup.ps1 first.' }

$variables = @{}
Push-Location $PSScriptRoot
try {
    if ($Command -in 'test-solace', 'docker') {
        $compose = 'compose', '--env-file', $envFile, '-f', (Join-Path $infra 'docker-compose.yml')
        if ($Command -eq 'test-solace') {
            docker @compose --profile test run --rm budget-service-solace-test
        } else {
            docker @compose --profile app up -d --build budget-service
            if ($LASTEXITCODE -eq 0) {
                Write-Host 'Started on http://localhost:8003'
                Write-Host 'Follow the log: docker logs -f finance-budget-service'
                Write-Host 'Stop it:        docker stop finance-budget-service'
            }
        }
        exit $LASTEXITCODE
    }

    # Unencrypted, which is acceptable only because both run on this computer.
    $database = "postgres://budget_svc:$($settings['BUDGET_DB_PASSWORD'])@localhost:5432/budget_db?sslmode=disable"
    $new = if ($Command -eq 'run') {
        @{ DATABASE_URL = $database; USER_SERVICE_JWKS_URL = 'http://127.0.0.1:8001/.well-known/jwks.json' }
    } else {
        @{ TEST_DATABASE_URL = $database }
    }
    foreach ($name in $new.Keys) {
        $variables[$name] = [Environment]::GetEnvironmentVariable($name)
        Set-Item "env:$name" $new[$name]
    }
    if ($Command -eq 'run') { go run ./cmd/budget-service } else { go test ./... }
    $code = $LASTEXITCODE
} finally {
    foreach ($name in $variables.Keys) {
        if ($variables[$name]) { Set-Item "env:$name" $variables[$name] } else { Remove-Item "env:$name" }
    }
    Pop-Location
}
exit $code
