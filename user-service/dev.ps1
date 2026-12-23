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
foreach ($name in 'USER_DB_PASSWORD', 'REDIS_PASSWORD') {
    if (-not $settings[$name]) { throw "$name is missing in infra\.env. Run infra\setup.ps1 first." }
}

$variables = @{}
Push-Location $PSScriptRoot
try {
    # The key that signs access tokens. Created once and never committed.
    $key = Join-Path $infra 'secrets\jwt-private.pem'
    if ($Command -in 'run', 'docker' -and -not (Test-Path $key)) {
        go run ./cmd/keygen $key
        if ($LASTEXITCODE -ne 0) { throw 'Creating the token signing key failed.' }
        Write-Host 'Created infra\secrets\jwt-private.pem'
    }

    if ($Command -in 'test-solace', 'docker') {
        $compose = 'compose', '--env-file', $envFile, '-f', (Join-Path $infra 'docker-compose.yml')
        if ($Command -eq 'test-solace') {
            docker @compose --profile test run --rm user-service-solace-test
        } else {
            docker @compose --profile app up -d --build user-service
            if ($LASTEXITCODE -eq 0) {
                Write-Host 'Started on http://localhost:8001'
                Write-Host 'Follow the log: docker logs -f finance-user-service'
                Write-Host 'Stop it:        docker stop finance-user-service'
            }
        }
        exit $LASTEXITCODE
    }

    # Unencrypted, which is acceptable only because both run on this computer.
    $database = "postgres://user_svc:$($settings['USER_DB_PASSWORD'])@localhost:5432/user_db?sslmode=disable"
    $redis = "redis://:$($settings['REDIS_PASSWORD'])@localhost:6379/0"
    $new = if ($Command -eq 'run') {
        @{ DATABASE_URL = $database; REDIS_URL = $redis; JWT_PRIVATE_KEY_FILE = $key; TRUSTED_PROXY = '127.0.0.1' }
    } else {
        @{ TEST_DATABASE_URL = $database; TEST_REDIS_URL = $redis }
    }
    foreach ($name in $new.Keys) {
        $variables[$name] = [Environment]::GetEnvironmentVariable($name)
        Set-Item "env:$name" $new[$name]
    }
    if ($Command -eq 'run') { go run ./cmd/user-service } else { go test ./... }
    $code = $LASTEXITCODE
} finally {
    foreach ($name in $variables.Keys) {
        if ($variables[$name]) { Set-Item "env:$name" $variables[$name] } else { Remove-Item "env:$name" }
    }
    Pop-Location
}
exit $code
