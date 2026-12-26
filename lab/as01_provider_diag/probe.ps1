param([Parameter(Mandatory=$true)][string]$ExpectedSid,[switch]$ProfileOnly)
$ErrorActionPreference='Stop'
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if ($identity.User.Value -cne $ExpectedSid) { throw 'Diagnostic SID mismatch' }
$principal=[Security.Principal.WindowsPrincipal]::new($identity)
$admin=$principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
$profileMatch=$env:LOCALAPPDATA -ieq [Environment]::GetFolderPath([Environment+SpecialFolder]::LocalApplicationData)
if($ProfileOnly -and ($admin -or !$profileMatch)){throw 'Expected standard token and OS profile'}
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes,Accessibility
Add-Type -ReferencedAssemblies 'Accessibility.dll' -TypeDefinition @'
using System;
using System.Collections;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
using Accessibility;
public static class ZvxProviderDiag {
    [DllImport("user32.dll")] public static extern bool IsWindow(IntPtr h);
    [DllImport("user32.dll")] public static extern bool IsChild(IntPtr parent,IntPtr child);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint pid);
    [DllImport("kernel32.dll")] static extern uint GetCurrentThreadId();
    [DllImport("user32.dll")] static extern IntPtr GetThreadDesktop(uint tid);
    [DllImport("user32.dll")] static extern IntPtr GetProcessWindowStation();
    [DllImport("user32.dll",CharSet=CharSet.Unicode,ExactSpelling=true,SetLastError=true)] static extern bool GetUserObjectInformationW(IntPtr h,int index,StringBuilder value,int bytes,out int needed);
    [DllImport("user32.dll",CharSet=CharSet.Unicode,ExactSpelling=true)] static extern int GetClassNameW(IntPtr h,StringBuilder value,int count);
    delegate bool EnumChildProc(IntPtr h,IntPtr arg);
    [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr parent,EnumChildProc callback,IntPtr arg);
    [DllImport("oleacc.dll")] static extern int AccessibleObjectFromWindow(IntPtr hwnd,uint objid,ref Guid iid,[MarshalAs(UnmanagedType.Interface)] out object result);
    static string ObjectName(IntPtr h) {
        var b=new StringBuilder(512); int needed;
        if (!GetUserObjectInformationW(h,2,b,b.Capacity*2,out needed)) return "unavailable:"+Marshal.GetLastWin32Error();
        return b.ToString();
    }
    public static string Desktop() { return ObjectName(GetThreadDesktop(GetCurrentThreadId())); }
    public static string Station() { return ObjectName(GetProcessWindowStation()); }
    public static string Class(IntPtr h) { var b=new StringBuilder(512); GetClassNameW(h,b,b.Capacity); return b.ToString(); }
    public static IntPtr[] Children(IntPtr root) {
        var v=new List<IntPtr>(); EnumChildWindows(root,delegate(IntPtr h,IntPtr arg){if(v.Count>=60)return false;v.Add(h);return true;},IntPtr.Zero);
        return v.ToArray();
    }
    static object Safe(Func<object> read) { try{return read();}catch(Exception e){return "ERROR:0x"+Marshal.GetHRForException(e).ToString("X8");} }
    public static Hashtable Msaa(IntPtr hwnd) {
        var result=new Hashtable(); object obj=null; Guid iid=typeof(IAccessible).GUID;
        int hr=AccessibleObjectFromWindow(hwnd,unchecked((uint)-4),ref iid,out obj); // OBJID_CLIENT
        result["hr"]="0x"+hr.ToString("X8");
        if(hr!=0||obj==null)return result;
        try {
            var a=(IAccessible)obj; object self=0;
            result["role"]=Safe(()=>a.get_accRole(self));
            result["name"]=Safe(()=>a.get_accName(self));
            result["value"]=Safe(()=>a.get_accValue(self));
            result["state"]=Safe(()=>a.get_accState(self));
            result["default_action"]=Safe(()=>a.get_accDefaultAction(self));
            result["children"]=Safe(()=>a.accChildCount);
        } finally { if(Marshal.IsComObject(obj))Marshal.ReleaseComObject(obj); }
        return result;
    }
}
'@
function Emit([string]$Kind,$Data) { Write-Host ($Kind+' '+($Data|ConvertTo-Json -Compress -Depth 8)) }
Emit 'CONTEXT' ([ordered]@{sid=$identity.User.Value;administrator=$admin;profile_match=$profileMatch;session=[Diagnostics.Process]::GetCurrentProcess().SessionId;desktop=[ZvxProviderDiag]::Desktop();station=[ZvxProviderDiag]::Station();apartment=[Threading.Thread]::CurrentThread.GetApartmentState().ToString();os=[Environment]::OSVersion.VersionString;framework=[Environment]::Version.ToString()})
function Inspect-Uia($El,[string]$Label) {
    try {
        $c=$El.Current
        $names=@($El.GetSupportedPatterns()|ForEach-Object {$_.ProgrammaticName})
        $value=$null;$p=$null
        if($El.TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$p)){$value=$p.Current.Value}
        $invoke=$null;$hasInvoke=$El.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$invoke)
        Emit 'UIA' ([ordered]@{label=$Label;hwnd=$c.NativeWindowHandle;pid=$c.ProcessId;name=$c.Name;id=$c.AutomationId;class=$c.ClassName;type=$c.ControlType.ProgrammaticName;patterns=$names;value=$value;invoke=$hasInvoke})
    } catch { Emit 'UIA_ERROR' @{label=$Label;message=$_.Exception.Message} }
}
function Inspect-Hwnd([IntPtr]$Hwnd,[string]$Label) {
    [uint32]$owner=0
    $null=[ZvxProviderDiag]::GetWindowThreadProcessId($Hwnd,[ref]$owner)
    Emit 'HWND' @{label=$Label;hwnd=$Hwnd.ToInt64();pid=$owner;class=[ZvxProviderDiag]::Class($Hwnd)}
    try { Inspect-Uia ([System.Windows.Automation.AutomationElement]::FromHandle($Hwnd)) $Label } catch { Emit 'UIA_ERROR' @{label=$Label;message=$_.Exception.Message} }
    try { Emit 'MSAA' @{label=$Label;hwnd=$Hwnd.ToInt64();result=[ZvxProviderDiag]::Msaa($Hwnd)} } catch { Emit 'MSAA_ERROR' @{label=$Label;message=$_.Exception.Message} }
}
function Inspect-Fixture([string]$Exe,[string]$Tag,[string[]]$ExpectedKeys) {
    $receipt=Join-Path $env:TEMP ('zvx-uia-diag-'+[Guid]::NewGuid().ToString('N')+'.txt')
    $p=$null
    try {
        $p=Start-Process -FilePath $Exe -ArgumentList @('"'+$receipt+'"') -PassThru
        $end=[DateTime]::UtcNow.AddSeconds(35)
        $record=$null
        do {
            if($p.HasExited){throw "$Tag fixture exited before receipt"}
            if(Test-Path -LiteralPath $receipt) {
                try {
                    $candidate=Get-Content -LiteralPath $receipt -Raw|ConvertFrom-StringData
                    if($candidate.Count -eq $ExpectedKeys.Count){$record=$candidate;break}
                } catch {}
            }
            Start-Sleep -Milliseconds 200
        } while([DateTime]::UtcNow -lt $end)
        if($null -eq $record){throw "$Tag fixture receipt deadline"}
        foreach($key in $ExpectedKeys){if(!$record.ContainsKey($key)){throw "$Tag missing receipt key $key"}}
        $root=[IntPtr]([long]$record.root)
        [uint32]$owner=0
        $null=[ZvxProviderDiag]::GetWindowThreadProcessId($root,[ref]$owner)
        if([uint32]$record.pid -ne $p.Id -or $owner -ne $p.Id -or ![ZvxProviderDiag]::IsWindow($root)){throw "$Tag root identity mismatch"}
        Emit 'FIXTURE_READY' @{tag=$Tag;pid=$p.Id;root=$root.ToInt64()}
        foreach($key in $ExpectedKeys) {
            if($key -in @('pid','root')){continue}
            $child=[IntPtr]([long]$record[$key]);[uint32]$childOwner=0
            $null=[ZvxProviderDiag]::GetWindowThreadProcessId($child,[ref]$childOwner)
            if($childOwner -ne $p.Id -or ![ZvxProviderDiag]::IsChild($root,$child)){throw "$Tag child identity mismatch $key"}
            Inspect-Hwnd $child "$Tag/$key"
        }
        Inspect-Hwnd $root "$Tag/root"
        try {
            $element=[System.Windows.Automation.AutomationElement]::FromHandle($root)
            $desc=$element.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
            Emit 'UIA_TREE' @{tag=$Tag;count=$desc.Count;limit=40}
            for($i=0;$i -lt [Math]::Min(40,$desc.Count);$i++){Inspect-Uia $desc[$i] "$Tag/descendant-$i"}
        } catch { Emit 'UIA_TREE_ERROR' @{tag=$Tag;message=$_.Exception.Message} }
        if($Tag -eq 'webview2') {
            $children=@([ZvxProviderDiag]::Children($root));Emit 'NATIVE_CHILDREN' @{tag=$Tag;count=$children.Count;limit=60}
            for($i=0;$i -lt $children.Count;$i++) {
                if([ZvxProviderDiag]::IsChild($root,$children[$i])){Inspect-Hwnd $children[$i] "$Tag/native-child-$i"}
            }
        }
        Emit 'FIXTURE_OBSERVATION_COMPLETE' @{tag=$Tag;capability_not_presumed=$true}
    } finally {
        if($null -ne $p) {
            if(!$p.HasExited) {
                $null=$p.CloseMainWindow()
                if(!$p.WaitForExit(10000)){ $p.Kill();$p.WaitForExit();throw "$Tag fixture required forced cleanup" }
            }
            $p.Dispose()
        }
        if(Test-Path -LiteralPath $receipt){Remove-Item -LiteralPath $receipt -Force}
    }
}
$errors=@()
try { Inspect-Fixture (Join-Path $PSScriptRoot 'native.exe') 'native' @('pid','root','winforms_edit','winforms_button','native_edit','native_button') } catch { $errors+=('native: '+$_.Exception.Message);Emit 'FIXTURE_ERROR' @{tag='native';error=$_.Exception.Message} }
try { Inspect-Fixture (Join-Path $PSScriptRoot 'webview.exe') 'webview2' @('pid','root') } catch { $errors+=('webview2: '+$_.Exception.Message);Emit 'FIXTURE_ERROR' @{tag='webview2';error=$_.Exception.Message} }
if($errors.Count){throw ('Incomplete diagnostic: '+($errors -join '; '))}
Write-Host 'AS01_PROVIDER_DIAGNOSTIC_COMPLETE_NOT_PRODUCT_PASS'
exit 0
