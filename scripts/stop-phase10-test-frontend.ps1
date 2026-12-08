[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$runtimeDir = Join-Path $env:TEMP "controlefacil-phase10-frontend"
$metadataPath = Join-Path $runtimeDir "processes.json"
if (-not (Test-Path -LiteralPath $metadataPath)) {
  throw "No Phase 10 test frontend metadata found at $metadataPath."
}

$metadata = Get-Content -LiteralPath $metadataPath -Raw | ConvertFrom-Json
$process = Get-CimInstance Win32_Process -Filter "ProcessId = $([int]$metadata.frontendPid)" -ErrorAction SilentlyContinue
if ($null -ne $process) {
  if (-not [string]::Equals($process.ExecutablePath, [string]$metadata.executable, [StringComparison]::OrdinalIgnoreCase) -or
      $process.CommandLine.IndexOf([string]$metadata.commandMarker, [StringComparison]::OrdinalIgnoreCase) -lt 0) {
    throw "Frontend PID $($metadata.frontendPid) no longer matches the recorded Vite process; refusing to stop it."
  }
  Stop-Process -Id ([int]$metadata.frontendPid) -Force
}

for ($attempt = 0; $attempt -lt 30; $attempt++) {
  $listener = @(Get-NetTCPConnection -State Listen -LocalPort 5174 -ErrorAction SilentlyContinue)
  if ($listener.Count -eq 0) {
    break
  }
  Start-Sleep -Milliseconds 250
}
if (@(Get-NetTCPConnection -State Listen -LocalPort 5174 -ErrorAction SilentlyContinue).Count -gt 0) {
  throw "Port 5174 is still listening; retained frontend metadata and logs for inspection."
}

Remove-Item -LiteralPath $runtimeDir -Recurse -Force
Write-Output "Stopped the recorded Phase 10 test frontend and removed its temporary logs."
