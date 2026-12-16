[CmdletBinding()]
param(
  [ValidateSet("nestjs", "go")]
  [string]$ApiTarget = "nestjs"
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Net.Http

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

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$frontendDir = Join-Path $projectRoot "frontend"
$backendRuntimeDir = Join-Path $env:TEMP "controlefacil-phase9-runtime"
$runtimeDir = Join-Path $env:TEMP "controlefacil-phase10-frontend"
$port = 5174
$apiPort = if ($ApiTarget -eq "nestjs") { 3330 } else { 3332 }
$process = $null

if (-not (Test-Path -LiteralPath (Join-Path $backendRuntimeDir "processes.json"))) {
  throw "Start the isolated Phase 10 APIs before starting the test frontend."
}
if (Test-Path -LiteralPath $runtimeDir) {
  throw "A Phase 10 test frontend already exists at $runtimeDir; stop it before switching targets."
}
if (@(Get-NetTCPConnection -State Listen -LocalPort $port -ErrorAction SilentlyContinue).Count -gt 0) {
  throw "Port $port is already in use; no test frontend was started."
}

$backendStatus = Get-StatusCode "http://127.0.0.1:${apiPort}/users"
if ($backendStatus -ne 401) {
  throw "The selected local API did not return 401 on its protected readiness route (received HTTP $backendStatus)."
}

$node = Get-Command node.exe -ErrorAction Stop
$viteEntry = Join-Path $frontendDir "node_modules\vite\bin\vite.js"
if (-not (Test-Path -LiteralPath $viteEntry)) {
  throw "Vite is not installed at $viteEntry."
}
New-Item -ItemType Directory -Path $runtimeDir | Out-Null
$stdout = Join-Path $runtimeDir "frontend.stdout.log"
$stderr = Join-Path $runtimeDir "frontend.stderr.log"

try {
  $previous = Set-ProcessEnvironment @{ VITE_PHASE10_API_TARGET = $ApiTarget }
  try {
    $process = Start-Process -FilePath $node.Source `
      -ArgumentList @($viteEntry, "--mode", "phase10", "--host", "127.0.0.1", "--port", [string]$port, "--strictPort") `
      -WorkingDirectory $frontendDir `
      -RedirectStandardOutput $stdout `
      -RedirectStandardError $stderr `
      -PassThru
  }
  finally {
    Restore-ProcessEnvironment $previous
  }

  $ready = $false
  for ($attempt = 0; $attempt -lt 45; $attempt++) {
    if ($process.HasExited) {
      break
    }
    try {
      if ((Get-StatusCode "http://127.0.0.1:${port}/") -eq 200) {
        $ready = $true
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
  if (-not $ready) {
    $logs = @()
    foreach ($logPath in @($stdout, $stderr)) {
      if (Test-Path -LiteralPath $logPath) {
        $logs += "[$logPath]`n$((Get-Content -LiteralPath $logPath -Tail 30) -join "`n")"
      }
    }
    throw "The test frontend did not become ready at http://127.0.0.1:${port}/.`n$($logs -join "`n")"
  }

  $metadata = @{
    frontendPid = $process.Id
    executable = $node.Source
    commandMarker = "node_modules\vite\bin\vite.js"
    apiTarget = $ApiTarget
    runtimeDir = $runtimeDir
  }
  $metadata | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $runtimeDir "processes.json") -Encoding UTF8
  Write-Output "Phase 10 test frontend ready at http://127.0.0.1:${port} (API target: $ApiTarget, PID $($process.Id))."
}
catch {
  if ($null -ne $process -and -not $process.HasExited) {
    Stop-Process -Id $process.Id -Force
  }
  if (Test-Path -LiteralPath $runtimeDir) {
    Remove-Item -LiteralPath $runtimeDir -Recurse -Force
  }
  throw
}
