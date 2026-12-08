[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$runtimeRoot = Join-Path $env:TEMP 'controlefacil-phase11-prd'
$manifestPath = Join-Path $runtimeRoot 'processes.json'
if (-not (Test-Path -LiteralPath $manifestPath -PathType Leaf)) {
  throw "No Go PRD process metadata found at $manifestPath."
}

$metadata = Get-Content -LiteralPath $manifestPath -Raw | ConvertFrom-Json
if ($metadata.state -ne 'running') {
  Write-Output "No active Go PRD instance is recorded. Logs and metadata were retained."
  exit 0
}

$apiProcess = Get-CimInstance Win32_Process -Filter "ProcessId = $([int]$metadata.apiPid)" -ErrorAction SilentlyContinue
if ($null -ne $apiProcess -and
    -not [string]::Equals($apiProcess.ExecutablePath, [string]$metadata.apiExecutable, [StringComparison]::OrdinalIgnoreCase)) {
  throw "API PID $($metadata.apiPid) no longer matches the recorded Go executable; refusing to stop it."
}

$frontendProcess = Get-CimInstance Win32_Process -Filter "ProcessId = $([int]$metadata.frontendPid)" -ErrorAction SilentlyContinue
if ($null -ne $frontendProcess -and
    (-not [string]::Equals($frontendProcess.ExecutablePath, [string]$metadata.frontendExecutable, [StringComparison]::OrdinalIgnoreCase) -or
     $null -eq $frontendProcess.CommandLine -or
     $frontendProcess.CommandLine.IndexOf([string]$metadata.frontendCommandMarker, [StringComparison]::OrdinalIgnoreCase) -lt 0)) {
  throw "Frontend PID $($metadata.frontendPid) no longer matches the recorded Vite process; refusing to stop it."
}

foreach ($processId in @([int]$metadata.frontendPid, [int]$metadata.apiPid)) {
  $process = Get-Process -Id $processId -ErrorAction SilentlyContinue
  if ($null -ne $process) {
    Stop-Process -Id $processId -Force
  }
}

for ($attempt = 0; $attempt -lt 30; $attempt++) {
  $apiListener = @(Get-NetTCPConnection -State Listen -LocalPort ([int]$metadata.apiPort) -ErrorAction SilentlyContinue)
  $frontendListener = @(Get-NetTCPConnection -State Listen -LocalPort ([int]$metadata.frontendPort) -ErrorAction SilentlyContinue)
  if ($apiListener.Count -eq 0 -and $frontendListener.Count -eq 0) {
    break
  }
  Start-Sleep -Milliseconds 250
}
if (@(Get-NetTCPConnection -State Listen -LocalPort ([int]$metadata.apiPort) -ErrorAction SilentlyContinue).Count -gt 0 -or
    @(Get-NetTCPConnection -State Listen -LocalPort ([int]$metadata.frontendPort) -ErrorAction SilentlyContinue).Count -gt 0) {
  throw 'A PRD port is still listening; retained process metadata and logs for inspection.'
}

$metadata.state = 'stopped'
$metadata | ConvertTo-Json | Set-Content -LiteralPath $manifestPath -Encoding UTF8
Write-Output 'Stopped the recorded Go PRD API and frontend. Runtime logs and metadata were retained.'
