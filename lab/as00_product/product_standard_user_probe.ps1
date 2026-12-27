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
using System.ComponentModel;
public sealed class ZvxOwnedProcess : IDisposable {
    // SYNCHRONIZE | PROCESS_QUERY_LIMITED_INFORMATION | PROCESS_TERMINATE.
    // The handle is kept open across process exit; never infer a code from PowerShell null.
    const uint Access = 0x00101001;
    IntPtr handle;
    [DllImport("kernel32.dll",SetLastError=true)] static extern IntPtr OpenProcess(uint access,bool inherit,uint pid);
    [DllImport("kernel32.dll",SetLastError=true)] static extern uint GetProcessId(IntPtr process);
    [DllImport("kernel32.dll",SetLastError=true)] static extern uint WaitForSingleObject(IntPtr process,uint milliseconds);
    [DllImport("kernel32.dll",SetLastError=true)] static extern bool GetExitCodeProcess(IntPtr process,out uint code);
    [DllImport("kernel32.dll",SetLastError=true)] static extern bool TerminateProcess(IntPtr process,uint code);
    [DllImport("kernel32.dll",SetLastError=true)] static extern bool CloseHandle(IntPtr process);
    public ZvxOwnedProcess(uint pid) {
        handle=OpenProcess(Access,false,pid);
        if (handle==IntPtr.Zero) throw new Win32Exception(Marshal.GetLastWin32Error());
        if (GetProcessId(handle)!=pid) {
            Dispose();
            throw new InvalidOperationException("Native process identity mismatch");
        }
    }
    public bool Wait(uint milliseconds) {
        if (handle==IntPtr.Zero) throw new ObjectDisposedException("ZvxOwnedProcess");
        uint result=WaitForSingleObject(handle,milliseconds);
        if (result==0) return true;
        if (result==258) return false;
        throw new Win32Exception(Marshal.GetLastWin32Error());
    }
    public uint ExitCode() {
        if (!Wait(0)) throw new InvalidOperationException("Process is still running");
        uint code;
        if (!GetExitCodeProcess(handle,out code)) throw new Win32Exception(Marshal.GetLastWin32Error());
        return code;
    }
    public void Cleanup() {
        if (Wait(0)) return;
        if (!TerminateProcess(handle,124)) {
            int error=Marshal.GetLastWin32Error();
            if (!Wait(0)) throw new Win32Exception(error);
        }
        if (!Wait(10000)) throw new TimeoutException("Fixture cleanup not observed");
    }
    public void Dispose() {
        if (handle!=IntPtr.Zero) { CloseHandle(handle); handle=IntPtr.Zero; }
    }
}
public static class ZvxWindowObservation {
    [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
}
'@
 . (Join-Path $PSScriptRoot 'prove_zeus_uia.ps1')
function Assert-Window([string]$File,[string]$Prefix,[string]$Marker,[uint32]$ExpectedExit=0,[string[]]$Arguments=@(),[scriptblock]$Interaction) {
    $base = Join-Path $env:TEMP ('as00-window-' + [Guid]::NewGuid().ToString('N'))
    $stdout = $base + '.stdout.log'
    $stderr = $base + '.stderr.log'
    $p = $null
    $native = $null
    $started = [DateTime]::Now
    try {
        $launch = @{FilePath=$File;WorkingDirectory=(Split-Path $File -Parent);RedirectStandardOutput=$stdout;RedirectStandardError=$stderr;PassThru=$true}
        if ($Arguments.Count -gt 0) { $launch.ArgumentList = $Arguments }
        $p = Start-Process @launch
        $native = [ZvxOwnedProcess]::new([uint32]$p.Id)
        Write-Host "AS00_WINDOW_START PID=$($p.Id) FILE=$([IO.Path]::GetFileName($File))"
        $end = [DateTime]::UtcNow.AddSeconds(30)
        $ready = $false
        while ([DateTime]::UtcNow -lt $end) {
            $p.Refresh()
            if ($native.Wait(0)) { throw ("AS00_WINDOW_EARLY_EXIT code=0x{0:X8} expected={1}" -f $native.ExitCode(),$Prefix) }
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
        if ($native.Wait(0)) { throw ("AS00_WINDOW_EXIT_BEFORE_CLOSE code=0x{0:X8} expected={1}" -f $native.ExitCode(),$Prefix) }
        $hwnd = $p.MainWindowHandle
        [uint32]$owner = 0
        $thread = [ZvxWindowObservation]::GetWindowThreadProcessId($hwnd,[ref]$owner)
        $enabled = [ZvxWindowObservation]::IsWindowEnabled($hwnd)
        $visible = [ZvxWindowObservation]::IsWindowVisible($hwnd)
        Write-Host "AS00_WINDOW_BEFORE_CLOSE HWND=$hwnd PID=$owner THREAD=$thread ENABLED=$enabled VISIBLE=$visible TITLE=$($p.MainWindowTitle)"
        if ($hwnd -eq 0 -or $owner -ne $p.Id -or !$p.MainWindowTitle.StartsWith($Prefix,[StringComparison]::Ordinal)) { throw "AS00_WINDOW_CHANGED_BEFORE_CLOSE expected=$Prefix" }
        if ($null -ne $Interaction) {
            try { & $Interaction $hwnd }
            catch {
                try {
                    $diagnosticRoot = [System.Windows.Automation.AutomationElement]::FromHandle($hwnd)
                    Write-AS01TreeDiagnostic $diagnosticRoot
                    $snapshot = Read-AS01Text $diagnosticRoot
                    Write-Host ('AS01_UIA_DIAGNOSTIC ' + $snapshot.Substring(0,[Math]::Min($snapshot.Length,4000)))
                } catch { Write-Host 'AS01_UIA_DIAGNOSTIC_UNAVAILABLE' }
                throw
            }
        }
        $accepted = $p.CloseMainWindow()
        Write-Host "AS00_WINDOW_CLOSE_REQUEST_ACCEPTED=$accepted"
        if (!$accepted) { throw "AS00_WINDOW_CLOSE_REQUEST_REJECTED expected=$Prefix" }
        if (!$native.Wait(20000)) { throw "AS00_WINDOW_CLOSE_TIMEOUT expected=$Prefix" }
        [uint32]$exitCode = $native.ExitCode()
        Write-Host ("AS00_WINDOW_NATIVE_EXIT code=0x{0:X8} expected=0x{1:X8}" -f $exitCode,$ExpectedExit)
        if ($exitCode -ne $ExpectedExit) { throw ("AS00_WINDOW_CLOSE_EXIT_MISMATCH code=0x{0:X8} expected=0x{1:X8} window={2}" -f $exitCode,$ExpectedExit,$Prefix) }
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
        try {
            if ($null -ne $native) {
                try { $native.Cleanup() } finally { $native.Dispose() }
            } elseif ($null -ne $p -and !$p.HasExited) {
                $p.Kill()
                if (!$p.WaitForExit(10000)) { throw 'Process cleanup not observed after native handle acquisition failure' }
            }
        } finally { if ($null -ne $p) { $p.Dispose() } }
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
    $fixtureHandles = Join-Path $env:TEMP ('as01-fixture-handles-' + [Guid]::NewGuid().ToString('N') + '.txt')
    try {
        Add-Type -TypeDefinition @'
using System;
using System.Windows.Forms;
public static class ZvxStandardWindowFixture {
    [STAThread] public static int Main(string[] args) {
        int code = args.Length == 0 ? 0 : int.Parse(args[0]);
        var form = new Form { Text = "ZEUVORYX AS00 Standard Window Fixture", Width=360, Height=200 };
        var input = new TextBox { Name="ZvxUiaInput", AccessibleName="ZvxUiaInput", Top=10, Left=10, Width=250 };
        var button = new Button { Name="ZvxUiaCommit", AccessibleName="ZvxUiaCommit", Text="ZvxUiaCommit", Top=45, Left=10, Width=110 };
        var result = new Label { Text="Waiting", Top=80, Left=10, Width=320 };
        button.Click += (sender,e) => result.Text = "AS01_FIXTURE_RENDERED:" + input.Text;
        form.Controls.Add(input); form.Controls.Add(button); form.Controls.Add(result);
        Application.Run(form);
        return code;
    }
}
'@ -ReferencedAssemblies 'System.Windows.Forms.dll','System.Drawing.dll' -OutputAssembly $fixtureExe -OutputType WindowsApplication
        Assert-Window $fixtureExe 'ZEUVORYX AS00 Standard Window Fixture' 'AS00_STANDARD_WINDOW_FIXTURE_PASS' -Arguments @('0')
        Assert-Window $fixtureExe 'ZEUVORYX AS00 Standard Window Fixture' 'AS00_STANDARD_WINDOW_NONZERO_FIXTURE_PASS' -ExpectedExit 23 -Arguments @('23')
        Assert-Window (Join-Path $PSScriptRoot 'webview-fixture.exe') 'ZEUVORYX provider diagnostic WebView2' 'AS01A_WEBVIEW_FIXTURE_CLOSE_PASS' -Arguments @(('"' + $fixtureHandles + '"')) -Interaction { param($hwnd) Confirm-AS01UiaFixture $hwnd $fixtureHandles }
    } finally {
        if (Test-Path -LiteralPath $fixtureExe) { Remove-Item -LiteralPath $fixtureExe -Force }
        foreach ($receipt in @($fixtureHandles,($fixtureHandles + '.event'))) { if (Test-Path -LiteralPath $receipt) { Remove-Item -LiteralPath $receipt -Force } }
    }
    exit 0
}
$runtime = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX\ZeusRuntime\b13689'
$model = Join-Path $runtime 'model.gguf'
$completeModel = Join-Path $runtime 'model-complete.gguf'
$sttFixtures = Join-Path $PSScriptRoot 'stt-fixtures'
$proveSTT = Test-Path -LiteralPath $sttFixtures -PathType Container
$hybridSTT = $proveSTT -and (Test-Path -LiteralPath (Join-Path $sttFixtures 'hybrid-mode.txt') -PathType Leaf)
if ($proveSTT) {
    $env:ZEUS_AS01B_FIXTURES = $sttFixtures
    if ($hybridSTT) { $env:ZEUS_HYBRID_FIXTURES = $sttFixtures }
}
if ($MissingRuntime) {
    if (Test-Path -LiteralPath $runtime) { throw 'Expected runtime to be uninstalled' }
    $env:ZEUS_AS00_MISSING_RUNTIME = '1'
    Set-Location -LiteralPath $PSScriptRoot
    & (Join-Path $PSScriptRoot 'bridge.test.exe') '-test.v' '-test.run=^TestZeusInstalledRuntimeAbsentAS00LAB$' '-test.timeout=35s'
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    if ($proveSTT) {
        $test = if ($hybridSTT) { '^TestZeusProductHybridAbsentLAB$' } else { '^TestZeusInstalledSTTAbsentAS01BLAB$' }
        & (Join-Path $PSScriptRoot 'bridge.test.exe') '-test.v' "-test.run=$test" '-test.timeout=25s'
        exit $LASTEXITCODE
    }
    exit 0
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
Assert-Window $app 'ZEUVORYX | 3.0.27 LAB' 'AS00_MAIN_WINDOW_PASS' -Interaction { param($hwnd) Confirm-AS01InstalledConversation $hwnd }
Assert-Window (Join-Path $root 'ClassicsRoom\ClassicsRoom.exe') 'ZEUVORYX Classics' 'AS00_CLASSICS_WINDOW_PASS'
if (!(Test-Path -LiteralPath $model -PathType Leaf)) { throw 'Installed model missing' }
try {
    $handle = [IO.File]::Open($model, [IO.FileMode]::Open, [IO.FileAccess]::Write, [IO.FileShare]::Read)
    $handle.Dispose()
    throw 'Standard user unexpectedly has write access to installed model'
} catch [UnauthorizedAccessException] {
    Write-Host 'AS00_WRITE_DENIED'
}
if (!(Test-Path -LiteralPath $completeModel -PathType Leaf)) { throw 'Installed Complete model missing' }
try {
    $handle = [IO.File]::Open($completeModel, [IO.FileMode]::Open, [IO.FileAccess]::Write, [IO.FileShare]::Read)
    $handle.Dispose()
    throw 'Standard user unexpectedly has write access to installed Complete model'
} catch [UnauthorizedAccessException] {
    Write-Host 'AS00_COMPLETE_WRITE_DENIED'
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
if ($proveSTT) {
    $sttRoot = Join-Path $root 'ZeusSTT'
    $worker = Join-Path $sttRoot 'ZeusSTT.exe'
    try {
        $h = [IO.File]::Open($worker,[IO.FileMode]::Open,[IO.FileAccess]::Write,[IO.FileShare]::Read)
        $h.Dispose()
        throw 'Standard user can write installed STT worker'
    } catch [UnauthorizedAccessException] { Write-Host 'AS01B_STT_WRITE_DENIED' }
    Set-Location -LiteralPath $PSScriptRoot
    $test = if ($hybridSTT) { '^TestZeusProductHybridInstalledLAB$' } else { '^TestZeusInstalledSTTAS01BLAB$' }
    & (Join-Path $PSScriptRoot 'bridge.test.exe') '-test.v' "-test.run=$test" '-test.timeout=260s'
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
$env:ZEUS_REAL_RUNTIME_DIR = $runtime
$env:ZEUS_AS00_INSTALLED_PROOF = '1'
$env:ZEUS_LAB_COMPLETE_STATE = 'present'
Set-Location -LiteralPath $PSScriptRoot
& (Join-Path $PSScriptRoot 'bridge.test.exe') '-test.v' '-test.run=^Test(ZeusReal(Runtime|CompleteRuntime)BridgeLAB|ZeusCompleteProvisioningLAB|ZeusInstalled(Complete)?RuntimeCancelAS00LAB)$' '-test.timeout=240s'
exit $LASTEXITCODE
