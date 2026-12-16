[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$docker = Get-Command docker.exe -ErrorAction Stop
$runtimeDir = Join-Path $env:TEMP "controlefacil-phase10-runtime"
$statePath = Join-Path $runtimeDir "runtime.json"
if (-not (Test-Path -LiteralPath $statePath)) {
  throw "No Phase 10 disposable runtime metadata found at $statePath."
}

$state = Get-Content -LiteralPath $statePath -Raw | ConvertFrom-Json
$frontendRuntimeDir = Join-Path $env:TEMP "controlefacil-phase10-frontend"
$backendRuntimeDir = Join-Path $env:TEMP "controlefacil-phase9-runtime"

if (Test-Path -LiteralPath (Join-Path $frontendRuntimeDir "processes.json")) {
  & (Join-Path $PSScriptRoot "stop-phase10-test-frontend.ps1")
}
if (Test-Path -LiteralPath (Join-Path $backendRuntimeDir "processes.json")) {
  & (Join-Path $PSScriptRoot "stop-migration-backends.ps1")
}

$containerName = [string]$state.postgresContainerName
$labels = & $docker.Source inspect --format '{{.Config.Labels}}' $containerName 2>$null
if ($LASTEXITCODE -eq 0) {
  $expectedLabel = ([string]$state.postgresContainerLabel).Replace("=", ":")
  if ($labels -notmatch [Regex]::Escape($expectedLabel)) {
    throw "PostgreSQL container $containerName does not have the recorded Phase 10 label; refusing to stop it."
  }
  & $docker.Source stop $containerName | Out-Null
  if ($LASTEXITCODE -ne 0) {
    throw "Could not stop the disposable Phase 10 PostgreSQL container $containerName."
  }
}

for ($attempt = 0; $attempt -lt 30; $attempt++) {
  if (@(Get-NetTCPConnection -State Listen -LocalPort ([int]$state.postgresPort) -ErrorAction SilentlyContinue).Count -eq 0) {
    break
  }
  Start-Sleep -Milliseconds 250
}
if (@(Get-NetTCPConnection -State Listen -LocalPort ([int]$state.postgresPort) -ErrorAction SilentlyContinue).Count -gt 0) {
  throw "PostgreSQL port $($state.postgresPort) is still listening; retained Phase 10 metadata for inspection."
}

Remove-Item -LiteralPath $runtimeDir -Recurse -Force
Write-Output "Stopped the Phase 10 frontend, both APIs, and disposable PostgreSQL; test data and uploads were removed."
