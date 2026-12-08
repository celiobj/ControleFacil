[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Net.Http

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$backendGoDir = Join-Path $projectRoot 'backend-go'
$prdEnvironmentFile = Join-Path $projectRoot 'backend\.env.prd'
$runtimeRoot = Join-Path $env:TEMP 'controlefacil-phase11-prd'
$manifestPath = Join-Path $runtimeRoot 'processes.json'
$runDir = Join-Path $runtimeRoot ([Guid]::NewGuid().ToString('N'))
$apiPort = 3000
$frontendPort = 4173
$apiProcess = $null
$frontendProcess = $null

function Get-StatusCode {
  param([string]$Url)

  $client = [System.Net.Http.HttpClient]::new()
  $client.Timeout = [TimeSpan]::FromSeconds(3)
  try {
    $response = $client.GetAsync($Url).GetAwaiter().GetResult()
    try {
      return [int]$response.StatusCode
    }
    finally {
      $response.Dispose()
    }
  }
  finally {
    $client.Dispose()
  }
}

function Assert-PortAvailable {
  param([int]$Port)

  if (@(Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue).Count -gt 0) {
    throw "Port $Port is already in use; no PRD service was started."
  }
}

function Set-ProcessEnvironment {
  param([hashtable]$Values)

  $previous = @{}
  foreach ($name in $Values.Keys) {
    $previous[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
    if ($null -eq $Values[$name]) {
      [Environment]::SetEnvironmentVariable($name, $null, 'Process')
    }
    else {
      [Environment]::SetEnvironmentVariable($name, [string]$Values[$name], 'Process')
    }
  }
  return $previous
}

function Restore-ProcessEnvironment {
  param([hashtable]$Values)

  foreach ($name in $Values.Keys) {
    [Environment]::SetEnvironmentVariable($name, $Values[$name], 'Process')
  }
}

if (-not (Test-Path -LiteralPath $prdEnvironmentFile -PathType Leaf)) {
  throw "PRD environment file not found: $prdEnvironmentFile"
}
if (Test-Path -LiteralPath $manifestPath) {
  $previousRun = Get-Content -LiteralPath $manifestPath -Raw | ConvertFrom-Json
  if ($previousRun.state -eq 'running') {
    throw "A recorded Go PRD instance exists. Stop it with scripts\stop-go-prd.ps1 before starting another."
  }
}
Assert-PortAvailable $apiPort
Assert-PortAvailable $frontendPort

$go = Get-Command go.exe -ErrorAction Stop
$node = Get-Command node.exe -ErrorAction Stop
$npm = Get-Command npm.cmd -ErrorAction Stop
$viteEntry = Join-Path $projectRoot 'frontend\node_modules\vite\bin\vite.js'
if (-not (Test-Path -LiteralPath $viteEntry -PathType Leaf)) {
  throw "Vite is not installed at $viteEntry."
}

New-Item -ItemType Directory -Path $runDir -Force | Out-Null
$apiExecutable = Join-Path $runDir 'controle-facil-go.exe'
$apiStdout = Join-Path $runDir 'go.stdout.log'
$apiStderr = Join-Path $runDir 'go.stderr.log'
$frontendStdout = Join-Path $runDir 'frontend.stdout.log'
$frontendStderr = Join-Path $runDir 'frontend.stderr.log'

try {
  & $npm.Source run build --prefix frontend
  if ($LASTEXITCODE -ne 0) {
    throw "Frontend build failed with exit code $LASTEXITCODE."
  }

  Push-Location $backendGoDir
  try {
    & $go.Source build -trimpath -o $apiExecutable .\cmd\api
    if ($LASTEXITCODE -ne 0) {
      throw "Go API build failed with exit code $LASTEXITCODE."
    }
  }
  finally {
    Pop-Location
  }

  $environment = @{
    APP_ENV = 'prd'
    GO_HOST = '0.0.0.0'
    GO_PORT = [string]$apiPort
    DATABASE_URL = $null
    JWT_SECRET = $null
    UPLOAD_DIR = $null
    GO_TEST_DATABASE_URL = $null
    MIGRATION_TEST_JWT_SECRET = $null
  }
  $previousEnvironment = Set-ProcessEnvironment $environment
  try {
    $apiProcess = Start-Process -FilePath $apiExecutable `
      -WorkingDirectory $projectRoot `
      -RedirectStandardOutput $apiStdout `
      -RedirectStandardError $apiStderr `
      -PassThru
  }
  finally {
    Restore-ProcessEnvironment $previousEnvironment
  }

  $apiReady = $false
  for ($attempt = 0; $attempt -lt 45; $attempt++) {
    if ($apiProcess.HasExited) {
      throw "Go PRD process exited before readiness. Logs: $runDir"
    }
    try {
      $status = Get-StatusCode "http://127.0.0.1:${apiPort}/users"
      if ($status -eq 401) {
        $apiReady = $true
        break
      }
      throw "Go PRD readiness route returned HTTP $status instead of 401."
    }
    catch [System.Net.Http.HttpRequestException] {
      Start-Sleep -Seconds 1
    }
    catch [System.Threading.Tasks.TaskCanceledException] {
      Start-Sleep -Seconds 1
    }
  }
  if (-not $apiReady) {
    throw "Go PRD did not become ready at http://127.0.0.1:${apiPort}/users. Logs: $runDir"
  }

  $frontendProcess = Start-Process -FilePath $node.Source `
    -ArgumentList @($viteEntry, 'preview', '--host', '0.0.0.0', '--port', [string]$frontendPort, '--strictPort') `
    -WorkingDirectory (Join-Path $projectRoot 'frontend') `
    -RedirectStandardOutput $frontendStdout `
    -RedirectStandardError $frontendStderr `
    -PassThru

  $frontendReady = $false
  for ($attempt = 0; $attempt -lt 30; $attempt++) {
    if ($frontendProcess.HasExited) {
      throw "PRD frontend process exited before readiness. Logs: $runDir"
    }
    try {
      if ((Get-StatusCode "http://127.0.0.1:${frontendPort}/") -eq 200) {
        $frontendReady = $true
        break
      }
    }
    catch [System.Net.Http.HttpRequestException] {
      Start-Sleep -Seconds 1
    }
    catch [System.Threading.Tasks.TaskCanceledException] {
      Start-Sleep -Seconds 1
    }
  }
  if (-not $frontendReady) {
    throw "PRD frontend did not become ready at http://127.0.0.1:${frontendPort}/. Logs: $runDir"
  }

  $metadata = @{
    state = 'running'
    apiPid = $apiProcess.Id
    apiExecutable = $apiExecutable
    frontendPid = $frontendProcess.Id
    frontendExecutable = $node.Source
    frontendCommandMarker = $viteEntry
    apiPort = $apiPort
    frontendPort = $frontendPort
    runtimeDir = $runDir
  }
  $metadata | ConvertTo-Json | Set-Content -LiteralPath $manifestPath -Encoding UTF8
  Write-Output "Go PRD API ready at http://127.0.0.1:${apiPort}; frontend ready at http://127.0.0.1:${frontendPort}."
  Write-Output "No database migrations were run. Runtime logs: $runDir"
}
catch {
  foreach ($process in @($frontendProcess, $apiProcess)) {
    if ($null -ne $process -and -not $process.HasExited) {
      Stop-Process -Id $process.Id -Force
    }
  }
  throw
}
