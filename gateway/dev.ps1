# Runs or tests the gateway with the settings from infra\.env.
#   powershell -ExecutionPolicy Bypass -File dev.ps1 run     on Windows; expects the services on ports 8001 to 8004
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test    all tests
#   powershell -ExecutionPolicy Bypass -File dev.ps1 docker  build and start in Docker
param([ValidateSet('run', 'test', 'docker')][string]$Command = 'run')
$ErrorActionPreference = 'Stop'

$infra = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\infra'))
$envFile = Join-Path $infra '.env'
if (-not (Test-Path $envFile)) { throw 'infra\.env is missing. Run infra\setup.ps1 first.' }
$settings = @{}
foreach ($line in [IO.File]::ReadAllLines($envFile)) {
    if ($line -match '^([A-Z_]+)=(.*)$') { $settings[$Matches[1]] = $Matches[2] }
}
if (-not $settings['REDIS_PASSWORD']) { throw 'REDIS_PASSWORD is missing in infra\.env. Run infra\setup.ps1 first.' }

$variables = @{}
Push-Location $PSScriptRoot
try {
    if ($Command -eq 'docker') {
        docker compose --env-file $envFile -f (Join-Path $infra 'docker-compose.yml') --profile app up -d --build gateway
        if ($LASTEXITCODE -eq 0) {
            Write-Host 'Started on http://localhost:8000'
            Write-Host 'Follow the log: docker logs -f finance-gateway'
            Write-Host 'Stop it:        docker stop finance-gateway'
        }
        exit $LASTEXITCODE
    }

    $redis = "redis://:$($settings['REDIS_PASSWORD'])@localhost:6379/0"
    $new = if ($Command -eq 'run') {
        @{ USER_SERVICE_URL = 'http://127.0.0.1:8001'; LEDGER_SERVICE_URL = 'http://127.0.0.1:8002'; BUDGET_SERVICE_URL = 'http://127.0.0.1:8003'; REPORT_SERVICE_URL = 'http://127.0.0.1:8004'; REDIS_URL = $redis; CORS_ALLOWED_ORIGINS = "$($settings['CORS_ALLOWED_ORIGINS'])" }
    } else {
        @{ TEST_REDIS_URL = $redis }
    }
    foreach ($name in $new.Keys) {
        $variables[$name] = [Environment]::GetEnvironmentVariable($name)
        Set-Item "env:$name" $new[$name]
    }
    if ($Command -eq 'run') { go run ./cmd/gateway } else { go test ./... }
    $code = $LASTEXITCODE
} finally {
    foreach ($name in $variables.Keys) {
        if ($variables[$name]) { Set-Item "env:$name" $variables[$name] } else { Remove-Item "env:$name" -ErrorAction SilentlyContinue }
    }
    Pop-Location
}
exit $code
