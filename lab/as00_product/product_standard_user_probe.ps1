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
# Same window-close probe is used by a known WinForms control and both real
# installed applications. Separate request, exit and timeout observations.
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class ZvxWindowObservation {
    [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
}
'@
function Assert-Window([string]$File,[string]$Prefix,[string]$Marker) {
    $base = Join-Path $env:TEMP ('as00-window-' + [Guid]::NewGuid().ToString('N'))
    $stdout = $base + '.stdout.log'
    $stderr = $base + '.stderr.log'
    $p = $null
    $started = [DateTime]::Now
    try {
        $p = Start-Process -FilePath $File -WorkingDirectory (Split-Path $File -Parent) -RedirectStandardOutput $stdout -RedirectStandardError $stderr -PassThru
        Write-Host "AS00_WINDOW_START PID=$($p.Id) FILE=$([IO.Path]::GetFileName($File))"
        $end = [DateTime]::UtcNow.AddSeconds(30)
        $ready = $false
        while ([DateTime]::UtcNow -lt $end) {
            $p.Refresh()
            if ($p.HasExited) { throw ("AS00_WINDOW_EARLY_EXIT code=0x{0:X8} expected={1}" -f $p.ExitCode,$Prefix) }
            if ($p.MainWindowHandle -ne 0 -and $p.MainWindowTitle.StartsWith($Prefix,[StringComparison]::Ordinal)) {
                $ready = $true
                Write-Host "AS00_WINDOW_OBSERVED PID=$($p.Id) HWND=$($p.MainWindowHandle) TITLE=$($p.MainWindowTitle)"
                break
            }
            Start-Sleep -Milliseconds 200
        }
        if (!$ready) { throw "AS00_WINDOW_NOT_OBSERVED expected=$Prefix" }
        Start-Sleep -Seconds 2
        $p.Refresh()
        if ($p.HasExited) { throw ("AS00_WINDOW_EXIT_BEFORE_CLOSE code=0x{0:X8} expected={1}" -f $p.ExitCode,$Prefix) }
        $hwnd = $p.MainWindowHandle
        [uint32]$owner = 0
        $thread = [ZvxWindowObservation]::GetWindowThreadProcessId($hwnd,[ref]$owner)
        $enabled = [ZvxWindowObservation]::IsWindowEnabled($hwnd)
        $visible = [ZvxWindowObservation]::IsWindowVisible($hwnd)
        Write-Host "AS00_WINDOW_BEFORE_CLOSE HWND=$hwnd PID=$owner THREAD=$thread ENABLED=$enabled VISIBLE=$visible TITLE=$($p.MainWindowTitle)"
        if ($hwnd -eq 0 -or $owner -ne $p.Id -or !$p.MainWindowTitle.StartsWith($Prefix,[StringComparison]::Ordinal)) { throw "AS00_WINDOW_CHANGED_BEFORE_CLOSE expected=$Prefix" }
        $accepted = $p.CloseMainWindow()
        Write-Host "AS00_WINDOW_CLOSE_REQUEST_ACCEPTED=$accepted"
        if (!$accepted) { throw "AS00_WINDOW_CLOSE_REQUEST_REJECTED expected=$Prefix" }
        if (!$p.WaitForExit(20000)) { throw "AS00_WINDOW_CLOSE_TIMEOUT expected=$Prefix" }
        $p.WaitForExit()
        $p.Refresh()
        Write-Host ("AS00_WINDOW_EXIT code=0x{0:X8}" -f $p.ExitCode)
        if ($p.ExitCode -ne 0) { throw ("AS00_WINDOW_CLOSE_NONZERO code=0x{0:X8} expected={1}" -f $p.ExitCode,$Prefix) }
        Write-Host $Marker
    } catch {
        # Windows application events are supplemental evidence, never the pass gate.
        try {
            $leaf = [IO.Path]::GetFileName($File)
            Get-WinEvent -FilterHashtable @{LogName='Application';StartTime=$started;Id=1000,1001,1026} -ErrorAction SilentlyContinue |
                Where-Object { $_.Message -and $_.Message.IndexOf($leaf,[StringComparison]::OrdinalIgnoreCase) -ge 0 } |
                Select-Object -First 3 | ForEach-Object { Write-Host ("AS00_WINDOW_EVENT ID=$($_.Id) " + $_.Message) }
        } catch { Write-Host 'AS00_WINDOW_EVENT_QUERY_UNAVAILABLE' }
        throw
    } finally {
        if ($null -ne $p) {
            if (!$p.HasExited) { $p.Kill(); $p.WaitForExit() }
            $p.Dispose()
        }
        foreach ($log in @($stdout,$stderr)) {
            if (Test-Path -LiteralPath $log) {
                Write-Host "AS00_WINDOW_CAPTURE $([IO.Path]::GetFileName($log))"
                Get-Content -LiteralPath $log -Tail 60 | Write-Host
                Remove-Item -LiteralPath $log -Force
            }
        }
    }
}
if ($ProfileOnly) {
    $fixtureExe = Join-Path $env:TEMP ('as00-standard-window-' + [Guid]::NewGuid().ToString('N') + '.exe')
    try {
        Add-Type -TypeDefinition @'
using System;
using System.Windows.Forms;
public static class ZvxStandardWindowFixture {
    [STAThread] public static void Main() {
        Application.Run(new Form { Text = "ZEUVORYX AS00 Standard Window Fixture", Width=360, Height=200 });
    }
}
'@ -ReferencedAssemblies 'System.Windows.Forms.dll','System.Drawing.dll' -OutputAssembly $fixtureExe -OutputType WindowsApplication
        Assert-Window $fixtureExe 'ZEUVORYX AS00 Standard Window Fixture' 'AS00_STANDARD_WINDOW_FIXTURE_PASS'
    } finally { if (Test-Path -LiteralPath $fixtureExe) { Remove-Item -LiteralPath $fixtureExe -Force } }
    exit 0
}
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
