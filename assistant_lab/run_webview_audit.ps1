# Run only on disposable GitHub-hosted Windows runners. No policy changes.
param([Parameter(Mandatory)][string]$ScriptPath)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:AUDIT_RUNNER -ne 'github-hosted') {
    throw 'Requires a disposable GitHub-hosted Windows runner'
}
$script = (Resolve-Path -LiteralPath $ScriptPath).Path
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
    if ((Split-Path $script -Leaf) -eq 'probe.py') {
        Copy-Item $script,$(Join-Path $root 'probe.exe') -Destination $work
        $target = 'probe.py'
    } elseif ((Split-Path $script -Leaf) -eq 'test_webview2_candidate.py') {
        $base = Split-Path $root
        Copy-Item (Join-Path $base 'dist') -Destination $work -Recurse
        $audit = New-Item -ItemType Directory -Path (Join-Path $work 'assistant_lab')
        Copy-Item $script,$(Join-Path $root 'zeus_registry.json') -Destination $audit.FullName
        $target = 'assistant_lab\test_webview2_candidate.py'
    } else { throw 'Unknown audit' }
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
    if ($target -ne 'probe.py' -and (Test-Path "$work\native-webview2-evidence")) {
        Copy-Item "$work\native-webview2-evidence" -Destination $base -Recurse -Force
    }
    if ($p.ExitCode -ne 0) { throw "Standard user audit failed ($($p.ExitCode))" }
} finally {
    Remove-LocalUser -SID $account.SID
    $pass.Dispose()
    if (Test-Path $work) { Remove-Item -LiteralPath $work -Recurse -Force }
}
