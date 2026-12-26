param(
    [Parameter(Mandatory=$true)][string]$ExpectedSid,
    [switch]$MissingRuntime,
    [switch]$ProfileOnly
)
$ErrorActionPreference = 'Stop'
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if ($identity.IsSystem -or $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Probe is privileged' }
if ($identity.User.Value -cne $ExpectedSid) { throw 'Standard user SID does not match the isolated account' }
Write-Host "AS00_STANDARD_TOKEN_PASS SID=$($identity.User.Value)"
# Resolve the loaded profile from the actual Windows token SID, then independently
# compare the environment supplied at process creation. Never repair it in the probe.
$profileKey = 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\' + $identity.User.Value
$profileRaw = (Get-ItemProperty -LiteralPath $profileKey -Name ProfileImagePath).ProfileImagePath
if ([string]::IsNullOrWhiteSpace($profileRaw)) { throw 'Token profile is not registered' }
$profile = [IO.Path]::GetFullPath([Environment]::ExpandEnvironmentVariables($profileRaw)).TrimEnd('\')
if (!(Test-Path -LiteralPath $profile -PathType Container)) { throw 'Token profile directory does not exist' }
if ((Get-Item -LiteralPath $profile -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Unexpected reparse point at isolated profile root' }
# Reject inherited administrator state rather than rewriting the child's environment.
$expectedRoaming = Join-Path $profile 'AppData\Roaming'
$expectedLocal = Join-Path $profile 'AppData\Local'
$expectedTemp = Join-Path $expectedLocal 'Temp'
if ($env:USERPROFILE -ine $profile -or $env:APPDATA -ine $expectedRoaming -or $env:LOCALAPPDATA -ine $expectedLocal) {
    throw "Initial native environment disagrees with token profile: USERPROFILE='$env:USERPROFILE'; APPDATA='$env:APPDATA'; LOCALAPPDATA='$env:LOCALAPPDATA'"
}
# TEMP can be represented by an 8.3 path; use the Win32 long-path API, not string expansion.
Add-Type -TypeDefinition @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;
using System.Text;
public static class ZvxProfilePath {
    [DllImport("kernel32.dll", CharSet=CharSet.Unicode, SetLastError=true, ExactSpelling=true)]
    static extern uint GetLongPathNameW(string input, StringBuilder output, uint size);
    public static string Resolve(string path) {
        StringBuilder result = new StringBuilder(32768);
        uint n = GetLongPathNameW(path,result,(uint)result.Capacity);
        if (n == 0) throw new Win32Exception(Marshal.GetLastWin32Error());
        if (n >= result.Capacity) throw new InvalidOperationException("Long path exceeds capacity");
        return result.ToString();
    }
}
'@
if (!(Test-Path -LiteralPath $env:TEMP -PathType Container) -or !(Test-Path -LiteralPath $env:TMP -PathType Container)) { throw 'Native TEMP/TMP do not exist' }
foreach ($tempPath in @($env:TEMP,$env:TMP)) {
    if ([ZvxProfilePath]::Resolve($tempPath) -ine $expectedTemp) { throw "Native TEMP/TMP disagree with token profile: '$tempPath'" }
}
# Confirm Shell known folders agree with the token profile before launching
# either executable; the Classics host uses these APIs directly.
$knownRoaming = [Environment]::GetFolderPath([Environment+SpecialFolder]::ApplicationData,[Environment+SpecialFolderOption]::DoNotVerify)
$knownLocal = [Environment]::GetFolderPath([Environment+SpecialFolder]::LocalApplicationData,[Environment+SpecialFolderOption]::DoNotVerify)
if ($knownRoaming -ine $env:APPDATA -or $knownLocal -ine $env:LOCALAPPDATA) {
    throw "Isolated token known folders disagree with registry-rooted profile: roaming='$knownRoaming'; local='$knownLocal'"
}
foreach ($dir in @($env:APPDATA,$env:LOCALAPPDATA,$expectedTemp)) {
    [void][IO.Directory]::CreateDirectory($dir)
    $full = [IO.Path]::GetFullPath($dir)
    if (!$full.StartsWith($profile + '\',[StringComparison]::OrdinalIgnoreCase) -or ((Get-Item -LiteralPath $dir -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw 'Isolated profile folder is outside the token profile or is a reparse point'
    }
    $marker = Join-Path $dir ('as00-profile-write-' + [Guid]::NewGuid().ToString('N') + '.tmp')
    try {
        $stream = [IO.File]::Open($marker,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
        try { $stream.WriteByte(1) } finally { $stream.Dispose() }
        if ((Get-Item -LiteralPath $marker).Length -ne 1) { throw 'Profile write fixture differs' }
    } finally { if (Test-Path -LiteralPath $marker) { Remove-Item -LiteralPath $marker } }
}
if ([Environment]::GetFolderPath([Environment+SpecialFolder]::ApplicationData) -ine $env:APPDATA -or [Environment]::GetFolderPath([Environment+SpecialFolder]::LocalApplicationData) -ine $env:LOCALAPPDATA) { throw 'Shell known folders did not resolve to writable token profile' }
Write-Host "AS00_PROFILE_PASS SID=$($identity.User.Value) NATIVE_ENVIRONMENT=PASS"
if ($ProfileOnly) { exit 0 }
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
