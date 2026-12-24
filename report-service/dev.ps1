# Runs or tests the service with the settings from infra\.env.
#   powershell -ExecutionPolicy Bypass -File dev.ps1 run     start on Windows; Ctrl+C stops it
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
if (-not $settings['REPORT_DB_PASSWORD']) { throw 'REPORT_DB_PASSWORD is missing in infra\.env. Run infra\setup.ps1 first.' }

$variables = @{}
Push-Location $PSScriptRoot
try {
    if ($Command -eq 'docker') {
        docker compose --env-file $envFile -f (Join-Path $infra 'docker-compose.yml') --profile app up -d --build report-service
        if ($LASTEXITCODE -eq 0) {
            Write-Host 'Started on http://localhost:8004'
            Write-Host 'Follow the log: docker logs -f finance-report-service'
            Write-Host 'Stop it:        docker stop finance-report-service'
        }
        exit $LASTEXITCODE
    }

    $new = @{
        # Unencrypted, which is acceptable only because both run on this computer.
        DATABASE_URL = 'jdbc:postgresql://localhost:5432/report_db?sslmode=disable'
        DATABASE_USERNAME = 'report_svc'
        DATABASE_PASSWORD = $settings['REPORT_DB_PASSWORD']
        USER_SERVICE_JWKS_URL = 'http://127.0.0.1:8001/.well-known/jwks.json'
    }
    if ($Command -eq 'run') {
        $new['SOLACE_HOST'] = 'tcp://localhost:55554'
        $new['SOLACE_VPN'] = $settings['SOLACE_VPN']
        $new['SOLACE_USERNAME'] = 'report-service'
        $new['SOLACE_PASSWORD'] = $settings['SOLACE_REPORT_SERVICE_PASSWORD']
    } else {
        # The Solace tests create a temporary message VPN, which needs the administrator.
        $new['SOLACE_HOST'] = 'tcp://localhost:55554'
        $new['SOLACE_SEMP_URL'] = 'http://127.0.0.1:8081'
        $new['SOLACE_ADMIN_PASSWORD'] = $settings['SOLACE_ADMIN_PASSWORD']
    }
    # A terminal that was open while Java was installed does not know it yet.
    if (-not $env:JAVA_HOME) {
        $new['JAVA_HOME'] = [Environment]::GetEnvironmentVariable('JAVA_HOME', 'Machine')
        if (-not $new['JAVA_HOME']) { throw 'Java is not installed. See README.md.' }
    }
    foreach ($name in $new.Keys) {
        $variables[$name] = [Environment]::GetEnvironmentVariable($name)
        Set-Item "env:$name" $new[$name]
    }
    if ($Command -eq 'run') { .\mvnw.cmd -q spring-boot:run } else { .\mvnw.cmd -B -ntp test }
    $code = $LASTEXITCODE
} finally {
    foreach ($name in $variables.Keys) {
        if ($variables[$name]) { Set-Item "env:$name" $variables[$name] } else { Remove-Item "env:$name" -ErrorAction SilentlyContinue }
    }
    Pop-Location
}
exit $code
