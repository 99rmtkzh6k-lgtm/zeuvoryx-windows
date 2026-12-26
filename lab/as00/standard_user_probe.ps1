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
