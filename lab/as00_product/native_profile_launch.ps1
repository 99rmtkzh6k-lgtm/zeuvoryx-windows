# CI-only launcher: the OS supplies the actual account environment at process birth.
# https://learn.microsoft.com/windows/win32/api/winbase/nf-winbase-createprocesswithlogonw
if (-not ('ZvxLab.NativeProfileLaunch' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;
using System.Text;

namespace ZvxLab {
    public static class NativeProfileLaunch {
        [StructLayout(LayoutKind.Sequential, CharSet=CharSet.Unicode)]
        struct STARTUPINFO {
            public int cb;
            public string reserved, desktop, title;
            public int x,y,xSize,ySize,xChars,yChars,fill,flags;
            public short showWindow,reserved2;
            public IntPtr reservedPtr,stdin,stdout,stderr;
        }
        [StructLayout(LayoutKind.Sequential)]
        struct PROCESS_INFORMATION {
            public IntPtr process, thread;
            public uint processId, threadId;
        }
        [DllImport("advapi32.dll", CharSet=CharSet.Unicode, SetLastError=true, ExactSpelling=true)]
        static extern bool CreateProcessWithLogonW(string user,string domain,IntPtr password,uint logonFlags,
            string app,StringBuilder command,uint creationFlags,IntPtr environment,string directory,
            ref STARTUPINFO startup,out PROCESS_INFORMATION process);
        [DllImport("kernel32.dll",SetLastError=true)] static extern uint WaitForSingleObject(IntPtr handle,uint ms);
        [DllImport("kernel32.dll",SetLastError=true)] static extern bool GetExitCodeProcess(IntPtr handle,out uint code);
        [DllImport("kernel32.dll",SetLastError=true)] static extern bool TerminateProcess(IntPtr handle,uint code);
        [DllImport("kernel32.dll",SetLastError=true)] static extern bool CloseHandle(IntPtr handle);
        public static uint Run(string user, IntPtr password, string app, string command, string directory, uint timeout) {
            STARTUPINFO si = new STARTUPINFO();
            si.cb = Marshal.SizeOf(typeof(STARTUPINFO));
            PROCESS_INFORMATION pi;
            // LOGON_WITH_PROFILE, no caller environment block; do not substitute environment after launch.
            if (!CreateProcessWithLogonW(user,".",password,1,app,new StringBuilder(command),0,IntPtr.Zero,directory,ref si,out pi))
                throw new Win32Exception(Marshal.GetLastWin32Error());
            try {
                uint wait=WaitForSingleObject(pi.process,timeout);
                if (wait != 0) {
                    int error=Marshal.GetLastWin32Error();
                    if (!TerminateProcess(pi.process,124)) throw new Win32Exception(Marshal.GetLastWin32Error());
                    if (WaitForSingleObject(pi.process,10000)!=0) throw new InvalidOperationException("Probe termination not observed");
                    if (wait==258) throw new TimeoutException("Native profile probe timed out");
                    throw new Win32Exception(error);
                }
                uint code;
                if (!GetExitCodeProcess(pi.process,out code)) throw new Win32Exception(Marshal.GetLastWin32Error());
                return code;
            } finally { CloseHandle(pi.thread); CloseHandle(pi.process); }
        }
    }
}
'@
}
function Invoke-NativeProfileProbe {
    param([string]$User,[Security.SecureString]$Password,[string]$Sid,[string]$Probe,
          [string]$Log,[int]$Timeout,[switch]$ProfileOnly,[switch]$MissingRuntime)
    if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'CI-only profile launcher' }
    $root = Split-Path -Parent $Probe
    $output = Join-Path $root ('output-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $output | Out-Null
    & icacls.exe $output /grant:r ("*" + $Sid + ":(OI)(CI)M") | Out-Host
    if ($LASTEXITCODE -ne 0) { throw 'Probe output ACL failed' }
    $childLog = Join-Path $output 'result.log'
    # PowerShell single-quote escaping; paths and SID come from the CI fixture only.
    $p = "'" + $Probe.Replace("'","''") + "'"
    $l = "'" + $childLog.Replace("'","''") + "'"
    $switches = ''
    if ($ProfileOnly) { $switches += ' -ProfileOnly' }
    if ($MissingRuntime) { $switches += ' -MissingRuntime' }
    $body = '& { try { & ' + $p + ' -ExpectedSid ' + $Sid + $switches + ' *>' + $l + '; exit $LASTEXITCODE } catch { $_ | Out-File -Append -LiteralPath ' + $l + '; exit 1 } }'
    # Encoded command is not needed: all inputs are generated fixture paths without double quotes.
    if ($body.Contains('"')) { throw 'Unexpected quote in fixture path' }
    $exe = Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
    $command = '"' + $exe + '" -NoProfile -NonInteractive -MTA -Command "' + $body + '"'
    if ($command.Length -ge 1024) { throw 'Native command exceeds Win32 limit' }
    $ptr = [Runtime.InteropServices.Marshal]::SecureStringToGlobalAllocUnicode($Password)
    try {
        $code = [ZvxLab.NativeProfileLaunch]::Run($User,$ptr,$exe,$command,$root,[uint32]$Timeout)
    } finally {
        [Runtime.InteropServices.Marshal]::ZeroFreeGlobalAllocUnicode($ptr)
        if (Test-Path -LiteralPath $childLog -PathType Leaf) {
            # Copy only the known log, refusing reparse points.
            if ((Get-Item -LiteralPath $childLog -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Unexpected probe log reparse point' }
            Copy-Item -LiteralPath $childLog -Destination $Log
            Get-Content -LiteralPath $Log | Write-Host
        }
        Remove-Item -LiteralPath $output -Recurse -Force
    }
    if ($code -ne 0 -or !(Test-Path -LiteralPath $Log -PathType Leaf)) { throw "Native standard user proof failed: $code" }
}
