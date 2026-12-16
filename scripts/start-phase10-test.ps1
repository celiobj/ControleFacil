[CmdletBinding()]
param(
  [ValidateSet("nestjs", "go")]
  [string]$ApiTarget = "nestjs"
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Net.Http

function New-TestSecret {
  $bytes = New-Object byte[] 48
  $random = [System.Security.Cryptography.RandomNumberGenerator]::Create()
  try {
    $random.GetBytes($bytes)
  }
  finally {
    $random.Dispose()
  }
  return [Convert]::ToBase64String($bytes).TrimEnd("=").Replace("+", "-").Replace("/", "_")
}

function Set-ProcessEnvironment {
  param([hashtable]$Values)

  $previous = @{}
  foreach ($name in $Values.Keys) {
    $previous[$name] = [Environment]::GetEnvironmentVariable($name, "Process")
    [Environment]::SetEnvironmentVariable($name, [string]$Values[$name], "Process")
  }
  return $previous
}

function Restore-ProcessEnvironment {
  param([hashtable]$Values)

  foreach ($name in $Values.Keys) {
    [Environment]::SetEnvironmentVariable($name, $Values[$name], "Process")
  }
}

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$backendDir = Join-Path $projectRoot "backend"
$runtimeDir = Join-Path $env:TEMP "controlefacil-phase10-runtime"
$backendRuntimeDir = Join-Path $env:TEMP "controlefacil-phase9-runtime"
$frontendRuntimeDir = Join-Path $env:TEMP "controlefacil-phase10-frontend"
$dbPort = 15440
$dbContainerName = "controlefacil-phase10-postgres"
$dbContainerLabel = "controlefacil.phase10=test"
$dbUser = "controlefacil"
$nestDatabaseName = "controlefacil_nest_test"
$goDatabaseName = "controlefacil_go_test"

if (Test-Path -LiteralPath $runtimeDir) {
  throw "Phase 10 runtime metadata already exists at $runtimeDir; stop or inspect the previous run first."
}
if (Test-Path -LiteralPath $backendRuntimeDir) {
  throw "A migration-backend runtime already exists at $backendRuntimeDir; stop or inspect it before starting Phase 10."
}
if (Test-Path -LiteralPath $frontendRuntimeDir) {
  throw "A Phase 10 frontend runtime already exists at $frontendRuntimeDir; stop or inspect it before starting."
}
if (@(Get-NetTCPConnection -State Listen -LocalPort $dbPort -ErrorAction SilentlyContinue).Count -gt 0) {
  throw "Port $dbPort is already in use; no Phase 10 services were started."
}

$docker = Get-Command docker.exe -ErrorAction Stop
& $docker.Source info *> $null
if ($LASTEXITCODE -ne 0) {
  throw "Docker must be available to create the disposable Phase 10 PostgreSQL database."
}
& $docker.Source image inspect postgres:16 *> $null
if ($LASTEXITCODE -ne 0) {
  throw "The postgres:16 image is not cached; no image was downloaded. Make it available before starting Phase 10."
}

$databasePassword = New-TestSecret
$jwtSecret = New-TestSecret
$encodedPassword = [Uri]::EscapeDataString($databasePassword)
$nestDatabaseUrl = "postgresql://${dbUser}:${encodedPassword}@127.0.0.1:${dbPort}/${nestDatabaseName}?sslmode=disable"
$goDatabaseUrl = "postgresql://${dbUser}:${encodedPassword}@127.0.0.1:${dbPort}/${goDatabaseName}?sslmode=disable"
$dbContainerStarted = $false
$cleanupFailed = $false

New-Item -ItemType Directory -Path $runtimeDir | Out-Null
try {
  $containerId = & $docker.Source run --detach --rm `
    --name $dbContainerName `
    --label $dbContainerLabel `
    --publish "127.0.0.1:${dbPort}:5432" `
    --tmpfs "/var/lib/postgresql/data:rw,size=512m" `
    --env "POSTGRES_USER=$dbUser" `
    --env "POSTGRES_PASSWORD=$databasePassword" `
    --env "POSTGRES_DB=$nestDatabaseName" `
    postgres:16
  if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($containerId)) {
    throw "Could not start the disposable PostgreSQL container."
  }
  $dbContainerStarted = $true

  $state = @{
    postgresContainerName = $dbContainerName
    postgresContainerLabel = $dbContainerLabel
    postgresPort = $dbPort
    nestDatabaseName = $nestDatabaseName
    goDatabaseName = $goDatabaseName
    apiTarget = $ApiTarget
  }
  $state | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $runtimeDir "runtime.json") -Encoding UTF8

  $databaseReady = $false
  for ($attempt = 0; $attempt -lt 60; $attempt++) {
    $status = & $docker.Source exec $dbContainerName pg_isready -U $dbUser -d $nestDatabaseName 2>$null
    if ($LASTEXITCODE -eq 0) {
      $databaseReady = $true
      break
    }
    Start-Sleep -Seconds 1
  }
  if (-not $databaseReady) {
    throw "The disposable PostgreSQL database did not become ready."
  }

  & $docker.Source exec --env "PGPASSWORD=$databasePassword" $dbContainerName `
    createdb --host=127.0.0.1 --username=$dbUser $goDatabaseName
  if ($LASTEXITCODE -ne 0) {
    throw "Could not create the isolated Go test database."
  }

  $node = Get-Command node.exe -ErrorAction Stop
  $prismaCli = Join-Path $backendDir "node_modules\prisma\build\index.js"
  if (-not (Test-Path -LiteralPath $prismaCli)) {
    throw "Prisma CLI is not installed at $prismaCli."
  }
  foreach ($databaseUrl in @($nestDatabaseUrl, $goDatabaseUrl)) {
    $previousDatabaseUrl = [Environment]::GetEnvironmentVariable("DATABASE_URL", "Process")
    [Environment]::SetEnvironmentVariable("DATABASE_URL", $databaseUrl, "Process")
    try {
      Push-Location $backendDir
      try {
        & $node.Source $prismaCli migrate deploy
        if ($LASTEXITCODE -ne 0) {
          throw "Prisma migration deployment failed for a disposable Phase 10 database."
        }
      }
      finally {
        Pop-Location
      }
    }
    finally {
      [Environment]::SetEnvironmentVariable("DATABASE_URL", $previousDatabaseUrl, "Process")
    }
  }

  $previousMigrationEnvironment = Set-ProcessEnvironment @{
    MIGRATION_NEST_DATABASE_URL = $nestDatabaseUrl
    MIGRATION_GO_DATABASE_URL = $goDatabaseUrl
    MIGRATION_TEST_JWT_SECRET = $jwtSecret
  }
  try {
    & (Join-Path $PSScriptRoot "start-migration-backends.ps1")
  }
  finally {
    Restore-ProcessEnvironment $previousMigrationEnvironment
  }

  & (Join-Path $PSScriptRoot "start-phase10-test-frontend.ps1") -ApiTarget $ApiTarget

  Write-Output "Phase 10 test environment is ready."
  Write-Output "Frontend: http://127.0.0.1:5174 (API target: $ApiTarget)"
  Write-Output "NestJS: http://127.0.0.1:3330; Go: http://127.0.0.1:3332"
  Write-Output "PostgreSQL: disposable container with tmpfs only; databases $nestDatabaseName and $goDatabaseName."
  Write-Output "Switch API target by stopping/restarting only the test frontend; rollback with scripts\stop-phase10-test.ps1."
}
catch {
  if (Test-Path -LiteralPath $frontendRuntimeDir) {
    try {
      & (Join-Path $PSScriptRoot "stop-phase10-test-frontend.ps1")
    }
    catch {
      Write-Warning "Could not clean the Phase 10 test frontend automatically: $($_.Exception.Message)"
      $cleanupFailed = $true
    }
  }
  if (Test-Path -LiteralPath (Join-Path $backendRuntimeDir "processes.json")) {
    try {
      & (Join-Path $PSScriptRoot "stop-migration-backends.ps1")
    }
    catch {
      Write-Warning "Could not clean the migration backends automatically: $($_.Exception.Message)"
      $cleanupFailed = $true
    }
  }
  if ($dbContainerStarted) {
    $labels = & $docker.Source inspect --format '{{.Config.Labels}}' $dbContainerName 2>$null
    $expectedLabel = $dbContainerLabel.Replace("=", ":")
    if ($LASTEXITCODE -ne 0) {
      Write-Warning "Could not verify the Phase 10 PostgreSQL label for $dbContainerName."
      $cleanupFailed = $true
    } elseif ($labels -notmatch [Regex]::Escape($expectedLabel)) {
      Write-Warning "PostgreSQL container $dbContainerName has an unexpected label; refusing to stop it."
      $cleanupFailed = $true
    } else {
      & $docker.Source stop $dbContainerName *> $null
      if ($LASTEXITCODE -ne 0) {
        Write-Warning "Could not stop the recorded disposable PostgreSQL container $dbContainerName."
        $cleanupFailed = $true
      }
    }
  }
  if (-not $cleanupFailed -and (Test-Path -LiteralPath $runtimeDir)) {
    Remove-Item -LiteralPath $runtimeDir -Recurse -Force
  } elseif ($cleanupFailed) {
    Write-Warning "Retained Phase 10 runtime metadata at $runtimeDir for explicit cleanup."
  }
  throw
}
