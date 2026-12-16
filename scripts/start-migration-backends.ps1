[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Net.Http

function Get-TestDatabaseTarget {
  param(
    [Parameter(Mandatory = $true)][string]$Name,
    [Parameter(Mandatory = $true)][string]$ConnectionString
  )

  $uri = $null
  if (-not [Uri]::TryCreate($ConnectionString, [UriKind]::Absolute, [ref]$uri)) {
    throw "$Name must be a PostgreSQL connection URL."
  }
  if ($uri.Scheme -notin @("postgres", "postgresql")) {
    throw "$Name must use the postgres or postgresql scheme."
  }

  $hostName = $uri.Host.Trim("[", "]").ToLowerInvariant()
  if ($hostName -notin @("localhost", "127.0.0.1", "::1")) {
    throw "$Name must target loopback; refusing a non-local database."
  }

  $databaseName = [Uri]::UnescapeDataString($uri.AbsolutePath.Trim("/"))
  if ($databaseName -notmatch "^[A-Za-z0-9_]+_test$") {
    throw "$Name database name must end in _test."
  }

  $port = if ($uri.IsDefaultPort -or $uri.Port -lt 1) { 5432 } else { $uri.Port }
  return "$port/$($databaseName.ToLowerInvariant())"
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

function Start-ConfiguredProcess {
  param(
    [Parameter(Mandatory = $true)][string]$FilePath,
    [string[]]$ArgumentList = @(),
    [Parameter(Mandatory = $true)][string]$WorkingDirectory,
    [Parameter(Mandatory = $true)][hashtable]$Environment,
    [Parameter(Mandatory = $true)][string]$StdoutPath,
    [Parameter(Mandatory = $true)][string]$StderrPath
  )

  $previous = Set-ProcessEnvironment $Environment
  try {
    $startParameters = @{
      FilePath = $FilePath
      WorkingDirectory = $WorkingDirectory
      RedirectStandardOutput = $StdoutPath
      RedirectStandardError = $StderrPath
      PassThru = $true
    }
    if ($ArgumentList.Count -gt 0) {
      $startParameters.ArgumentList = $ArgumentList
    }
    return Start-Process @startParameters
  }
  finally {
    Restore-ProcessEnvironment $previous
  }
}

function Stop-StartedProcess {
  param([System.Diagnostics.Process]$Process)

  if ($null -ne $Process -and -not $Process.HasExited) {
    Stop-Process -Id $Process.Id -Force
  }
}

function Wait-ForProtectedRoute {
  param(
    [System.Diagnostics.Process]$Process,
    [string]$ContainerName,
    [string]$Url,
    [string]$Label,
    [string[]]$LogPaths
  )

  $client = [System.Net.Http.HttpClient]::new()
  $client.Timeout = [TimeSpan]::FromSeconds(3)
  try {
    for ($attempt = 0; $attempt -lt 45; $attempt++) {
      if ($null -ne $Process -and $Process.HasExited) {
        break
      }
      if (-not [string]::IsNullOrWhiteSpace($ContainerName)) {
        $containerRunning = & docker inspect --format '{{.State.Running}}' $ContainerName 2>$null
        if ($LASTEXITCODE -ne 0 -or $containerRunning -ne "true") {
          break
        }
      }

      try {
        $response = $client.GetAsync($Url).GetAwaiter().GetResult()
        $status = [int]$response.StatusCode
        $response.Dispose()
        if ($status -eq 401) {
          return
        }
        if ($status -ne 0) {
          throw "$Label returned HTTP $status for the protected readiness route."
        }
      }
      catch [System.Net.Http.HttpRequestException] {
        Start-Sleep -Seconds 1
      }
      catch [System.Threading.Tasks.TaskCanceledException] {
        Start-Sleep -Seconds 1
      }
    }
  }
  finally {
    $client.Dispose()
  }

  foreach ($logPath in $LogPaths) {
    if (Test-Path -LiteralPath $logPath) {
      Write-Error "Last log lines from $logPath`:`n$((Get-Content -LiteralPath $logPath -Tail 40) -join "`n")" `
        -ErrorAction Continue
    }
  }
  if (-not [string]::IsNullOrWhiteSpace($ContainerName)) {
    $containerLogs = & docker logs --tail 40 $ContainerName 2>$null
    if ($LASTEXITCODE -eq 0) {
      Write-Error "Last Go container log lines:`n$($containerLogs -join "`n")" -ErrorAction Continue
    }
  }
  throw "$Label did not become ready at $Url."
}

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$nestDatabaseUrl = $env:MIGRATION_NEST_DATABASE_URL
$goDatabaseUrl = $env:MIGRATION_GO_DATABASE_URL
$jwtSecret = $env:MIGRATION_TEST_JWT_SECRET

if ([string]::IsNullOrWhiteSpace($nestDatabaseUrl) -or
    [string]::IsNullOrWhiteSpace($goDatabaseUrl)) {
  throw "Set MIGRATION_NEST_DATABASE_URL and MIGRATION_GO_DATABASE_URL to separate loopback PostgreSQL databases ending in _test."
}
if ([string]::IsNullOrWhiteSpace($jwtSecret) -or $jwtSecret.Length -lt 32) {
  throw "Set MIGRATION_TEST_JWT_SECRET to a test-only secret of at least 32 characters."
}

$nestDatabaseTarget = Get-TestDatabaseTarget "MIGRATION_NEST_DATABASE_URL" $nestDatabaseUrl
$goDatabaseTarget = Get-TestDatabaseTarget "MIGRATION_GO_DATABASE_URL" $goDatabaseUrl
if ($nestDatabaseTarget -eq $goDatabaseTarget) {
  throw "NestJS and Go must use different disposable test databases."
}

$docker = Get-Command docker.exe -ErrorAction Stop
& $docker.Source info *> $null
if ($LASTEXITCODE -ne 0) {
  throw "Docker must be available to run the Go backend in an isolated Linux container."
}

foreach ($port in @(3330, 3332)) {
  $listeners = @(Get-NetTCPConnection -State Listen -LocalPort $port -ErrorAction SilentlyContinue)
  if ($listeners.Count -gt 0) {
    throw "Port $port is already in use; no server was started."
  }
}

$runtimeDir = Join-Path $env:TEMP "controlefacil-phase9-runtime"
if (Test-Path -LiteralPath $runtimeDir) {
  throw "Runtime directory already exists at $runtimeDir. Stop or inspect the previous run before restarting."
}

$backendDir = Join-Path $projectRoot "backend"
$goDir = Join-Path $projectRoot "backend-go"
$migrationDir = Join-Path $projectRoot "backend\prisma\migrations"
$node = Get-Command node.exe -ErrorAction Stop
$goUriBuilder = [System.UriBuilder]::new($goDatabaseUrl)
$goUriBuilder.Host = "host.docker.internal"
if ($goUriBuilder.Port -lt 1) {
  $goUriBuilder.Port = 5432
}
$goContainerDatabaseUrl = $goUriBuilder.Uri.AbsoluteUri
$goContainerName = "controlefacil-phase9-go-$([Guid]::NewGuid().ToString('N').Substring(0, 8))"

Push-Location $backendDir
try {
  & npm run build
  if ($LASTEXITCODE -ne 0) {
    throw "NestJS build failed with exit code $LASTEXITCODE."
  }
}
finally {
  Pop-Location
}

New-Item -ItemType Directory -Path $runtimeDir | Out-Null
$nestUploadDir = Join-Path $runtimeDir "nest-uploads"
$goUploadDir = Join-Path $runtimeDir "go-uploads"
New-Item -ItemType Directory -Path $nestUploadDir, $goUploadDir | Out-Null

$nestStdout = Join-Path $runtimeDir "nest.stdout.log"
$nestStderr = Join-Path $runtimeDir "nest.stderr.log"
$nestProcess = $null
$goContainerStarted = $false

try {
  $nestProcess = Start-ConfiguredProcess `
    -FilePath $node.Source `
    -ArgumentList @("dist/main.js") `
    -WorkingDirectory $backendDir `
    -Environment @{
      APP_ENV = "local"
      DATABASE_URL = $nestDatabaseUrl
      JWT_SECRET = $jwtSecret
      PORT = "3330"
      UPLOAD_DIR = $nestUploadDir
    } `
    -StdoutPath $nestStdout `
    -StderrPath $nestStderr

  $goEnvironment = Set-ProcessEnvironment @{
    APP_ENV = "local"
    DATABASE_URL = $goContainerDatabaseUrl
    JWT_SECRET = $jwtSecret
    GO_HOST = "0.0.0.0"
    GO_PORT = "3332"
    UPLOAD_DIR = "/uploads"
  }
  try {
    $goContainerId = & $docker.Source run --detach --rm `
      --name $goContainerName `
      --label "controlefacil.phase9=local" `
      --publish "127.0.0.1:3332:3332" `
      --mount "type=bind,source=$goDir,target=/workspace/backend-go,readonly" `
      --mount "type=bind,source=$migrationDir,target=/workspace/backend/prisma/migrations,readonly" `
      --mount "type=bind,source=$goUploadDir,target=/uploads" `
      --workdir /workspace/backend-go `
      --env APP_ENV --env DATABASE_URL --env JWT_SECRET `
      --env GO_HOST --env GO_PORT --env UPLOAD_DIR `
      golang:1.24 go run ./cmd/api
    if ($LASTEXITCODE -ne 0) {
      throw "Go API container failed to start with exit code $LASTEXITCODE."
    }
    if ([string]::IsNullOrWhiteSpace($goContainerId)) {
      throw "Docker did not return a container ID for the Go API."
    }
    $goContainerStarted = $true
  }
  finally {
    Restore-ProcessEnvironment $goEnvironment
  }

  Wait-ForProtectedRoute $nestProcess "" "http://127.0.0.1:3330/users" "NestJS" @($nestStdout, $nestStderr)
  Wait-ForProtectedRoute $null $goContainerName "http://127.0.0.1:3332/users" "Go" @()

  $metadata = @{
    nestPid = $nestProcess.Id
    nestExecutable = $node.Source
    nestCommandMarker = "dist/main.js"
    goContainerName = $goContainerName
    goContainerLabel = "controlefacil.phase9=local"
    runtimeDir = $runtimeDir
  }
  $metadata | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $runtimeDir "processes.json") -Encoding UTF8

  Write-Output "NestJS ready at http://127.0.0.1:3330 (PID $($nestProcess.Id)); Go ready at http://127.0.0.1:3332 (container $goContainerName)."
  Write-Output "Both readiness probes returned 401 without a token. No migrations or frontend processes were started."
  Write-Output "Temporary logs and uploads: $runtimeDir"
  Write-Output "Stop both APIs with: powershell -NoProfile -ExecutionPolicy Bypass -File scripts\stop-migration-backends.ps1"
}
catch {
  if ($goContainerStarted) {
    & $docker.Source stop $goContainerName *> $null
  }
  Stop-StartedProcess $nestProcess
  throw
}
