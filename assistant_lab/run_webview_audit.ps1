# Run only on disposable GitHub-hosted Windows runners. No policy changes.
param([ValidateSet('profile','interrupted','candidate')][string]$Mode='profile')
$ErrorActionPreference = 'Stop'
if ($env:RUNNER_OS -ne 'Windows' -or $env:GITHUB_ACTIONS -ne 'true' -or $env:AUDIT_RUNNER -ne 'github-hosted') {
    throw 'Requires a disposable GitHub-hosted Windows runner'
}
$script = (Resolve-Path -LiteralPath "$PSScriptRoot/test_webview2_candidate.py").Path
$python = (Get-Command python.exe).Source
$name = 'zvx' + [guid]::NewGuid().ToString('N').Substring(0,12)
$work = Join-Path $env:ProgramData $name
$pass = ConvertTo-SecureString ('Aa9!' + [Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))) -AsPlainText -Force
$account = New-LocalUser -Name $name -Password $pass -AccountExpires (Get-Date).AddHours(1)
try {
    $users = Get-LocalGroup -SID 'S-1-5-32-545'
    if ($account.SID.Value -notin (Get-LocalGroupMember -Group $users | ForEach-Object {$_.SID.Value})) {
        Add-LocalGroupMember -Group $users -Member $account
    }
    New-Item -ItemType Directory -Path $work | Out-Null
    icacls $work /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' "*$($account.SID.Value):(OI)(CI)M" | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Isolated test directory unavailable' }
    $root = Split-Path $script
    if ($Mode -ne 'candidate') {
        $target = 'verify_profile.py'
        @'
from pathlib import Path
import os, tempfile
home = Path.home().resolve()
for key in ("APPDATA", "LOCALAPPDATA", "TEMP", "TMP"):
    if not Path(os.environ[key]).resolve().is_relative_to(home):
        raise RuntimeError("Inconsistent " + key)
with tempfile.TemporaryDirectory() as directory:
    (Path(directory) / "probe").write_text("ok")
    if Path("interrupt.test").is_file():
        # Leave the temporary directory behind to exercise parent cleanup.
        Path("child.ready").write_text(str(os.getpid()), encoding="ascii")
        os._exit(73)
print("STANDARD_PROFILE_WRITABLE")
'@ | Set-Content -Encoding utf8 (Join-Path $work $target)
        if ($Mode -eq 'interrupted') {
            New-Item -ItemType File -Path (Join-Path $work 'interrupt.test') | Out-Null
        }
    } else {
        $base = Split-Path $root
        Copy-Item (Join-Path $base 'dist') -Destination $work -Recurse
        $audit = New-Item -ItemType Directory -Path (Join-Path $work 'assistant_lab')
        Copy-Item $script,$(Join-Path $root 'zeus_registry.json') -Destination $audit.FullName
        $target = 'assistant_lab\test_webview2_candidate.py'
    }
    @'
import ctypes, os, runpy, sys, tempfile
from pathlib import Path
for key, csidl in (("USERPROFILE",40),("APPDATA",26),("LOCALAPPDATA",28)):
    buf=ctypes.create_unicode_buffer(260)
    if ctypes.windll.shell32.SHGetFolderPathW(None,csidl|0x8000,None,0,buf) or not buf.value:
        raise RuntimeError("Profile unavailable: "+key)
    os.environ[key]=buf.value
home=Path(os.environ["USERPROFILE"])
if not home.name.lower().startswith("zvx") or ctypes.windll.shell32.IsUserAnAdmin():
    raise RuntimeError("Unexpected Windows user")
temp=Path(os.environ["LOCALAPPDATA"])/"Temp"
temp.mkdir(exist_ok=True)
os.environ.update(TEMP=str(temp),TMP=str(temp),USERNAME=home.name,HOME=str(home),
                  HOMEDRIVE=home.drive,HOMEPATH=str(home)[2:])
tempfile.tempdir=None
print("STANDARD_PROFILE",home.name,tempfile.gettempdir())
target=sys.argv[1]
sys.argv=[target]
try:
    runpy.run_path(target,run_name="__main__")
finally:
    logs=Path(os.environ["APPDATA"])/"ZEUVORYX"/"stability-lab"
    for log in logs.glob("session-*.log"):
        for line in log.read_text(errors="replace").splitlines()[-12:]:
            print("DESKTOP_LOG",line[:240])
'@ | Set-Content -Encoding utf8 (Join-Path $work bootstrap.py)
    $cred = [pscredential]::new("$env:COMPUTERNAME\$name",$pass)
    $out = Join-Path $work 'stdout.log'
    $err = Join-Path $work 'stderr.log'
    $p = Start-Process -FilePath $python -ArgumentList '-u','bootstrap.py',$target -Credential $cred -LoadUserProfile -WorkingDirectory $work -RedirectStandardOutput $out -RedirectStandardError $err -PassThru
    $p.WaitForExit()
    Get-Content $out,$err
    if ($Mode -eq 'candidate' -and (Test-Path "$work\native-webview2-evidence")) {
        Copy-Item "$work\native-webview2-evidence" -Destination $base -Recurse -Force
    }
    if ($Mode -eq 'interrupted') {
        $marker = Get-Content -LiteralPath (Join-Path $work 'child.ready') -Raw
        if ($p.ExitCode -ne 73 -or $marker -ne [string]$p.Id -or !$p.HasExited) {
            throw 'Unexpected child interruption result'
        }
        Write-Host "Verified abrupt exit of test child $marker with code 73"
    } elseif ($p.ExitCode -ne 0) { throw "Standard user audit failed ($($p.ExitCode))" }
} finally {
    $sid = $account.SID.Value
    try {
        $profile = Get-CimInstance Win32_UserProfile -Filter "SID='$sid'"
        # Process exit and release by the Windows profile service are distinct.
        # Never force an unload. Observe this SID only within the existing CI budget.
        $watch = [Diagnostics.Stopwatch]::StartNew()
        if ($profile -and $profile.Loaded) {
            Write-Host 'Profile still loaded after child exit'
            while ($profile -and $profile.Loaded -and $watch.ElapsedMilliseconds -lt 5000) {
                Start-Sleep -Milliseconds 200
                $profile = Get-CimInstance Win32_UserProfile -Filter "SID='$sid'"
            }
        }
        if (!$profile -and $Mode -eq 'interrupted') { throw 'Missing interrupted profile evidence' }
        if ($profile) {
            if ($profile.Special) { throw 'Refusing special profile' }
            if ((Split-Path $profile.LocalPath -Leaf) -ne $name) { throw 'Unexpected profile identity' }
            if ($profile.Loaded) { throw 'Profile service has not released this SID' }
            Write-Host "Profile released, observed wait ms: $($watch.ElapsedMilliseconds)"
            $profile | Remove-CimInstance
            if (Test-Path -LiteralPath $profile.LocalPath) { throw 'Profile directory remains' }
        }
    } finally {
        try { Remove-LocalUser -SID $account.SID }
        finally {
            $pass.Dispose()
            if (Test-Path -LiteralPath $work) { Remove-Item -LiteralPath $work -Recurse -Force }
        }
    }
    if ((Get-CimInstance Win32_UserProfile -Filter "SID='$sid'") -or
        (Get-LocalUser | Where-Object { $_.SID.Value -eq $sid }) -or
        (Test-Path -LiteralPath $work)) { throw 'Incomplete runner cleanup' }
    Write-Host 'Verified temporary account, profile and work directory removed'
}
