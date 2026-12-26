param([switch]$MissingRuntime)
$ErrorActionPreference = 'Stop'
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if ($identity.IsSystem -or $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Probe is privileged' }
Write-Host "AS00_STANDARD_TOKEN_PASS SID=$($identity.User.Value)"
$runtime = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX\ZeusRuntime\b13689'
$model = Join-Path $runtime 'model.gguf'
if ($MissingRuntime) {
    if (Test-Path -LiteralPath $runtime) { throw 'Expected runtime to be uninstalled' }
    $env:ZEUS_AS00_MISSING_RUNTIME = '1'
    Set-Location -LiteralPath $PSScriptRoot
    & (Join-Path $PSScriptRoot 'bridge.test.exe') '-test.v' '-test.run=^TestZeusInstalledRuntimeAbsentAS00LAB$' '-test.timeout=35s'
    exit $LASTEXITCODE
}
$root = Split-Path (Split-Path $runtime -Parent) -Parent
$app = Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
$version = & $app -version
if ($LASTEXITCODE -ne 0 -or $version -cne '3.0.27-lab') { throw 'Installed product CLI identity failed' }
Write-Host 'AS00_PRODUCT_CLI_PASS'
$fixture = Join-Path $env:TEMP ('zeuvoryx-benign-' + [Guid]::NewGuid().ToString('N') + '.txt')
try {
    [IO.File]::WriteAllBytes($fixture, [Text.Encoding]::ASCII.GetBytes('ZEUVORYX benign installation fixture'))
    $report = & $app -scan $fixture | ConvertFrom-Json
    if ($LASTEXITCODE -ne 0 -or $report.files -ne 1 -or $report.bytes -ne (Get-Item -LiteralPath $fixture).Length -or $report.cancelled -or $report.skipped -ne 0 -or $report.error_count -ne 0 -or @($report.findings | Where-Object { $null -ne $_ }).Count -ne 0) { throw 'Installed native scanner fixture failed' }
    Write-Host 'AS00_PRODUCT_SCAN_PASS'
} finally {
    if (Test-Path -LiteralPath $fixture) { Remove-Item -LiteralPath $fixture }
}
try {
    $file = [IO.File]::Open($app, [IO.FileMode]::Open, [IO.FileAccess]::Write, [IO.FileShare]::Read)
    $file.Dispose()
    throw 'Standard user unexpectedly can write installed product'
} catch [UnauthorizedAccessException] { Write-Host 'AS00_PRODUCT_WRITE_DENIED' }
function Assert-Window([string]$File,[string]$Prefix,[string]$Marker) {
    $p = Start-Process -FilePath $File -WorkingDirectory (Split-Path $File -Parent) -PassThru
    try {
        $end = [DateTime]::UtcNow.AddSeconds(30)
        $ready = $false
        while ([DateTime]::UtcNow -lt $end) {
            $p.Refresh()
            if ($p.HasExited) { throw "Installed process exited before window: $($p.ExitCode)" }
            if ($p.MainWindowHandle -ne 0 -and $p.MainWindowTitle.StartsWith($Prefix,[StringComparison]::Ordinal)) { $ready = $true; break }
            Start-Sleep -Milliseconds 200
        }
        if (!$ready) { throw "Installed window was not observed: $Prefix" }
        Start-Sleep -Seconds 2
        if (!$p.CloseMainWindow() -or !$p.WaitForExit(20000) -or $p.ExitCode -ne 0) { throw "Installed window did not close normally: $Prefix" }
        Write-Host $Marker
    } finally {
        if (!$p.HasExited) { $p.Kill(); $p.WaitForExit() }
        $p.Dispose()
    }
}
Assert-Window $app 'ZEUVORYX | 3.0.27 LAB' 'AS00_MAIN_WINDOW_PASS'
Assert-Window (Join-Path $root 'ClassicsRoom\ClassicsRoom.exe') 'ZEUVORYX Classics' 'AS00_CLASSICS_WINDOW_PASS'
if (!(Test-Path -LiteralPath $model -PathType Leaf)) { throw 'Installed model missing' }
try {
    $handle = [IO.File]::Open($model, [IO.FileMode]::Open, [IO.FileAccess]::Write, [IO.FileShare]::Read)
    $handle.Dispose()
    throw 'Standard user unexpectedly has write access to installed model'
} catch [UnauthorizedAccessException] {
    Write-Host 'AS00_WRITE_DENIED'
}
$sentinel = Join-Path $runtime ('as00-denial-' + [Guid]::NewGuid().ToString('N') + '.tmp')
try {
    $h = [IO.File]::Open($sentinel, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::None)
    $h.Dispose()
    [IO.File]::Delete($sentinel)
    throw 'Standard user unexpectedly has create access in the installed runtime directory'
} catch [UnauthorizedAccessException] {
    Write-Host 'AS00_DIRECTORY_WRITE_DENIED'
}
$env:ZEUS_REAL_RUNTIME_DIR = $runtime
$env:ZEUS_AS00_INSTALLED_PROOF = '1'
Set-Location -LiteralPath $PSScriptRoot
& (Join-Path $PSScriptRoot 'bridge.test.exe') '-test.v' '-test.run=^Test(ZeusRealRuntimeBridgeLAB|ZeusInstalledRuntimeCancelAS00LAB)$' '-test.timeout=120s'
exit $LASTEXITCODE
