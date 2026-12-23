# Runs or tests the gateway.
#   powershell -ExecutionPolicy Bypass -File dev.ps1 run     on Windows; expects user-service on port 8001
#   powershell -ExecutionPolicy Bypass -File dev.ps1 test    all tests
#   powershell -ExecutionPolicy Bypass -File dev.ps1 docker  build and start in Docker
param([ValidateSet('run', 'test', 'docker')][string]$Command = 'run')
$ErrorActionPreference = 'Stop'

Push-Location $PSScriptRoot
try {
    if ($Command -eq 'docker') {
        $envFile = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\infra\.env'))
        if (-not (Test-Path $envFile)) { throw 'infra\.env is missing. Run infra\setup.ps1 first.' }
        docker compose --env-file $envFile -f ..\infra\docker-compose.yml --profile app up -d --build gateway
        if ($LASTEXITCODE -eq 0) {
            Write-Host 'Started on http://localhost:8000'
            Write-Host 'Follow the log: docker logs -f finance-gateway'
            Write-Host 'Stop it:        docker stop finance-gateway'
        }
    } elseif ($Command -eq 'test') {
        go test ./...
    } else {
        $before = $env:USER_SERVICE_URL
        $env:USER_SERVICE_URL = 'http://127.0.0.1:8001'
        try { go run ./cmd/gateway } finally { $env:USER_SERVICE_URL = $before }
    }
    $code = $LASTEXITCODE
} finally {
    Pop-Location
}
exit $code
