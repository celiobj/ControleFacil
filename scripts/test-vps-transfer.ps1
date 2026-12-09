param(
    [Parameter(Mandatory = $true)][string]$Postgres16Bin,
    [Parameter(Mandatory = $true)][string]$Postgres17Bin
)

$ErrorActionPreference = 'Stop'
$root = Join-Path ([System.IO.Path]::GetTempPath()) ("controle-transfer-test-" + [guid]::NewGuid().ToString('N'))
$source = Join-Path $root 'pg16'
$target = Join-Path $root 'pg17'
$started = @()
$cleanupFailed = $false
$createdRoot = $false

function Invoke-Checked {
    param([string]$Program, [string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}

function Free-Port {
    $listener = [System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback, 0)
    try {
        $listener.Start()
        return $listener.LocalEndpoint.Port
    } finally { $listener.Stop() }
}

function Psql {
    param([string]$Bin, [int]$Port, [string]$Database, [string[]]$Extra)
    Invoke-Checked (Join-Path $Bin 'psql.exe') (@('-X', '-q', '-v', 'ON_ERROR_STOP=1', '-h', '127.0.0.1', '-p', "$Port", '-U', 'transfer_test', '-d', $Database) + $Extra)
}

try {
    foreach ($pair in @(@($Postgres16Bin, '16'), @($Postgres17Bin, '17'))) {
        foreach ($name in @('initdb.exe', 'pg_ctl.exe', 'psql.exe', 'pg_dump.exe', 'pg_restore.exe')) {
            if (-not (Test-Path -LiteralPath (Join-Path $pair[0] $name) -PathType Leaf)) { throw "Missing $name in $($pair[0])" }
        }
        $version = & (Join-Path $pair[0] 'pg_ctl.exe') --version
        if ($LASTEXITCODE -ne 0 -or $version -notmatch ("PostgreSQL\) " + $pair[1] + '\.')) {
            throw "Expected PostgreSQL $($pair[1]) tools in $($pair[0])"
        }
    }

    New-Item -ItemType Directory -Path $root | Out-Null
    $createdRoot = $true
    $port16 = Free-Port
    do { $port17 = Free-Port } while ($port17 -eq $port16)
    foreach ($instance in @(@($Postgres16Bin, $source, $port16), @($Postgres17Bin, $target, $port17))) {
        $bin, $data, $port = $instance
        Invoke-Checked (Join-Path $bin 'initdb.exe') @('-D', $data, '-U', 'transfer_test', '-A', 'trust', '--encoding=UTF8', '--locale=C')
        Invoke-Checked (Join-Path $bin 'pg_ctl.exe') @('-D', $data, '-l', (Join-Path $root "pg-$port.log"), '-o', "-h 127.0.0.1 -p $port", '-w', 'start')
        $started += ,@($bin, $data)
        Psql $bin $port 'postgres' @('-c', 'CREATE DATABASE transfer_test')
    }

    $history = @'
CREATE TABLE public."_prisma_migrations" (
  id varchar(36) PRIMARY KEY, checksum varchar(64) NOT NULL,
  finished_at timestamp(3), migration_name varchar(255) NOT NULL,
  logs text, rolled_back_at timestamp(3),
  started_at timestamp(3) NOT NULL DEFAULT current_timestamp,
  applied_steps_count integer NOT NULL DEFAULT 0
);
'@
    Psql $Postgres16Bin $port16 'transfer_test' @('-c', $history)
    $migrations = Join-Path $PSScriptRoot '..\backend\prisma\migrations'
    $migrationDirs = @(Get-ChildItem -LiteralPath $migrations -Directory | Sort-Object Name)
    if ($migrationDirs.Count -eq 0) { throw 'No Prisma migrations found' }
    foreach ($dir in $migrationDirs) {
        if ($dir.Name -notmatch '^\d{14}_[a-z0-9_]+$') { throw 'Invalid migration directory name' }
        $sqlFile = Join-Path $dir.FullName 'migration.sql'
        Psql $Postgres16Bin $port16 'transfer_test' @('-f', $sqlFile)
        $hash = (Get-FileHash -LiteralPath $sqlFile -Algorithm SHA256).Hash.ToLowerInvariant()
        $id = [guid]::NewGuid().ToString()
        Psql $Postgres16Bin $port16 'transfer_test' @('-c', "INSERT INTO public.`"_prisma_migrations`" (id, checksum, migration_name, finished_at, applied_steps_count) VALUES ('$id', '$hash', '$($dir.Name)', now(), 1)")
    }

    $seed = @'
INSERT INTO properties (id, code, title, type, address, neighborhood, city, state, updated_at)
VALUES ('property-test', 'TEST-1', 'Synthetic property', 'CASA', 'Test street', 'Test', 'Test', 'XX', now());
INSERT INTO property_documents (id, property_id, type, status, title, file_name, file_path, file_size, updated_at)
VALUES ('document-test', 'property-test', 'OTHER', 'VALID', 'Synthetic document', 'original name.txt',
        'properties/property-test/documents/stored-name.txt', 15, now());
'@
    Psql $Postgres16Bin $port16 'transfer_test' @('-c', $seed)
    $uploads = Join-Path $root 'uploads-source'
    $storedFile = Join-Path $uploads 'properties\property-test\documents\stored-name.txt'
    New-Item -ItemType Directory -Path (Split-Path $storedFile -Parent) -Force | Out-Null
    [System.IO.File]::WriteAllText($storedFile, 'synthetic data!', [System.Text.Encoding]::ASCII)
    $copiedUploads = Join-Path $root 'uploads-copy'
    Copy-Item -LiteralPath $uploads -Destination $copiedUploads -Recurse

    $archive = Join-Path $root 'test.dump'
    Invoke-Checked (Join-Path $Postgres17Bin 'pg_dump.exe') @('-h', '127.0.0.1', '-p', "$port16", '-U', 'transfer_test', '-d', 'transfer_test', '-Fc', '--no-owner', '--no-acl', '-f', $archive)
    Invoke-Checked (Join-Path $Postgres17Bin 'pg_restore.exe') @('-h', '127.0.0.1', '-p', "$port17", '-U', 'transfer_test', '-d', 'transfer_test', '--exit-on-error', '--no-owner', '--no-acl', $archive)

    $snapshot = Join-Path $PSScriptRoot 'transfer-db-snapshot.sql'
    $before = @(Psql $Postgres16Bin $port16 'transfer_test' @('-A', '-t', '-f', $snapshot))
    $after = @(Psql $Postgres17Bin $port17 'transfer_test' @('-A', '-t', '-f', $snapshot))
    if ($before.Count -eq 0 -or (Compare-Object $before $after)) { throw 'Table counts or row contents differ' }
    $historyCount = @(Psql $Postgres17Bin $port17 'transfer_test' @('-A', '-t', '-c', 'SELECT count(*) FROM public."_prisma_migrations"'))[-1]
    if ([int]$historyCount -ne $migrationDirs.Count) { throw 'Prisma migration history count differs' }
    $doc = @(Psql $Postgres17Bin $port17 'transfer_test' @('-A', '-t', '-c', "SELECT file_path || '|' || file_name || '|' || file_size FROM property_documents WHERE property_id = 'property-test'"))[-1]
    if ($doc -ne 'properties/property-test/documents/stored-name.txt|original name.txt|15') { throw 'Document metadata differs' }
    $copiedFile = Join-Path $copiedUploads 'properties\property-test\documents\stored-name.txt'
    if ((Get-Item -LiteralPath $copiedFile).Length -ne 15 -or
        (Get-FileHash -LiteralPath $storedFile -Algorithm SHA256).Hash -ne (Get-FileHash -LiteralPath $copiedFile -Algorithm SHA256).Hash) {
        throw 'Document size or SHA-256 differs'
    }
    Write-Output "PASS: PostgreSQL 16 -> 17; $($before.Count) table/sequence snapshots; $historyCount Prisma migrations; document path, name, size and SHA-256."
} finally {
    for ($i = $started.Count - 1; $i -ge 0; $i--) {
        & (Join-Path $started[$i][0] 'pg_ctl.exe') -D $started[$i][1] -m fast -w stop
        if ($LASTEXITCODE -ne 0) { $cleanupFailed = $true; Write-Error "Could not stop disposable cluster $($started[$i][1])" -ErrorAction Continue }
    }
    if ($createdRoot -and (Test-Path -LiteralPath $root) -and -not $cleanupFailed) {
        Remove-Item -LiteralPath $root -Recurse -Force
    }
    if ($cleanupFailed) { throw "Disposable cluster cleanup failed; inspect $root" }
}
