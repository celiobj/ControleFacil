[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$runtimeDir = Join-Path $env:TEMP "controlefacil-phase9-runtime"
$metadataPath = Join-Path $runtimeDir "processes.json"
if (-not (Test-Path -LiteralPath $metadataPath)) {
  throw "No Phase 9 runtime metadata found at $metadataPath."
}

$metadata = Get-Content -LiteralPath $metadataPath -Raw | ConvertFrom-Json
$containers = @(docker ps -a --format '{{.Names}}')
if ($LASTEXITCODE -ne 0) {
  throw "Could not verify the recorded Phase 9 Go container."
}

$goContainerName = [string]$metadata.goContainerName
if ($containers -contains $goContainerName) {
  $labels = docker inspect --format '{{.Config.Labels}}' $goContainerName
  if ($LASTEXITCODE -ne 0 -or $labels -notmatch "controlefacil\.phase9:local") {
    throw "Go container $goContainerName is not labelled as a Phase 9 local process; refusing to stop it."
  }
  docker stop $goContainerName | Out-Null
  if ($LASTEXITCODE -ne 0) {
    throw "Could not stop the recorded Go container $goContainerName."
  }
}

$nestProcess = Get-CimInstance Win32_Process -Filter "ProcessId = $([int]$metadata.nestPid)" -ErrorAction SilentlyContinue
if ($null -ne $nestProcess) {
  if (-not [string]::Equals($nestProcess.ExecutablePath, [string]$metadata.nestExecutable, [StringComparison]::OrdinalIgnoreCase) -or
      $nestProcess.CommandLine.IndexOf([string]$metadata.nestCommandMarker, [StringComparison]::OrdinalIgnoreCase) -lt 0) {
    throw "NestJS PID $($metadata.nestPid) no longer matches the recorded process; refusing to stop it."
  }
  Stop-Process -Id ([int]$metadata.nestPid) -Force
}

for ($attempt = 0; $attempt -lt 5; $attempt++) {
  try {
    Remove-Item -LiteralPath $runtimeDir -Recurse -Force
    break
  }
  catch [System.IO.IOException] {
    if ($attempt -eq 4) {
      throw
    }
    Start-Sleep -Seconds 1
  }
}
Write-Output "Stopped the recorded Phase 9 backends and removed their temporary logs and upload directories."
