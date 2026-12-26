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
    [DllImport("oleacc.dll")] static extern int AccessibleChildren(IAccessible container,int start,int count,[Out,MarshalAs(UnmanagedType.LPArray,ArraySubType=UnmanagedType.Struct,SizeParamIndex=2)] object[] children,out int obtained);
    public sealed class Target {
        public IAccessible A; public object Id;
        public string Name; public object Role, Value, State, Action;
        public void Write(string value) { A.set_accValue(Id,value); }
        public string Read() { return A.get_accValue(Id); }
        public void Invoke() { A.accDoDefaultAction(Id); }
    }
    static void Walk(IAccessible a,object id,int depth,List<Target> nodes) {
        if(depth>12||nodes.Count>=120)throw new InvalidOperationException("MSAA traversal bound exceeded");
        var n=new Target{A=a,Id=id,Name=Convert.ToString(Safe(()=>a.get_accName(id))),
            Role=Safe(()=>a.get_accRole(id)),Value=Safe(()=>a.get_accValue(id)),
            State=Safe(()=>a.get_accState(id)),Action=Safe(()=>a.get_accDefaultAction(id))};
        nodes.Add(n);
        if(!(id is int)||(int)id!=0)return;
        int count=a.accChildCount;
        if(count==0)return;
        if(count<0||count>120-nodes.Count)throw new InvalidOperationException("MSAA child count bound exceeded");
        object[] children=new object[count];int obtained;
        int hr=AccessibleChildren(a,0,count,children,out obtained);
        if(hr<0)Marshal.ThrowExceptionForHR(hr);
        if(obtained<0||obtained>count)throw new InvalidOperationException("MSAA invalid child count");
        for(int i=0;i<obtained;i++){
            var child=children[i] as IAccessible;
            if(child!=null)Walk(child,0,depth+1,nodes);
            else if(children[i] is int && (int)children[i]>0)Walk(a,children[i],depth+1,nodes);
            else throw new InvalidOperationException("MSAA invalid child variant");
        }
    }
    public static Target[] Discover(IntPtr hwnd) {
        object obj;Guid iid=typeof(IAccessible).GUID;
        int hr=AccessibleObjectFromWindow(hwnd,unchecked((uint)-4),ref iid,out obj);
        if(hr!=0||obj==null)throw new InvalidOperationException("MSAA root HRESULT 0x"+hr.ToString("X8"));
        var nodes=new List<Target>();Walk((IAccessible)obj,0,0,nodes);return nodes.ToArray();
    }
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
function Emit([string]$Kind,$Data) { Write-Host ($Kind+' '+($Data|ConvertTo-Json -Compress -Depth 7)) }
if(!$ProfileOnly -or $admin -or !$profileMatch){throw 'Standard Windows account mandatory'}
Emit 'CONTEXT' @{sid=$identity.User.Value;administrator=$admin;profile_match=$profileMatch;session=[Diagnostics.Process]::GetCurrentProcess().SessionId;desktop=[ZvxProviderDiag]::Desktop();station=[ZvxProviderDiag]::Station()}
$receipt=Join-Path $env:TEMP ('zvx-webview-action-'+[Guid]::NewGuid().ToString('N')+'.txt')
$eventFile=$receipt+'.event'
$value='ZVX_ACTION_'+[Guid]::NewGuid().ToString('N')
$result='ZVX_UIA_WEBVIEW_RESULT:'+$value
$p=$null
try {
    $p=Start-Process -FilePath (Join-Path $PSScriptRoot 'webview.exe') -ArgumentList @('"'+$receipt+'"') -PassThru
    $end=[DateTime]::UtcNow.AddSeconds(35);$record=$null
    do {
        if($p.HasExited){throw 'Fixture exited before ready'}
        if(Test-Path -LiteralPath $receipt){
            try{$candidate=Get-Content -LiteralPath $receipt -Raw|ConvertFrom-StringData;if($candidate.Count -eq 2 -and $candidate.ContainsKey('pid') -and $candidate.ContainsKey('root')){$record=$candidate;break}}catch{}
        }
        Start-Sleep -Milliseconds 200
    }while([DateTime]::UtcNow -lt $end)
    if($null -eq $record){throw 'Ready receipt deadline'}
    $root=[IntPtr]([long]$record.root);[uint32]$owner=0
    $null=[ZvxProviderDiag]::GetWindowThreadProcessId($root,[ref]$owner)
    if([uint32]$record.pid -ne $p.Id -or $owner -ne $p.Id -or ![ZvxProviderDiag]::IsWindow($root)){throw 'Root identity mismatch'}
    Emit 'FIXTURE_READY' @{pid=$p.Id;root=$root.ToInt64()}
    if(Test-Path -LiteralPath $eventFile){throw 'Unexpected event before interaction'}
    $element=[System.Windows.Automation.AutomationElement]::FromHandle($root)
    $end=[DateTime]::UtcNow.AddSeconds(10);$vp=$null;$ip=$null;$uia=$false;$attempt=0
    do {
        $attempt++;$vp=$null;$ip=$null
        $desc=$element.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
        $edits=@($desc|Where-Object {$_.Current.AutomationId -eq 'diagEdit' -and $_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Edit})
        $buttons=@($desc|Where-Object {$_.Current.AutomationId -eq 'diagButton' -and $_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Button})
        if($edits.Count -eq 1 -and $buttons.Count -eq 1){
            $uia=$edits[0].TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$vp) -and $buttons[0].TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$ip)
            if($uia -and !$vp.Current.IsReadOnly -and $vp.Current.Value -ceq 'ZVX_UIA_WEBVIEW_TEXT'){break}
            $uia=$false
        }
        Start-Sleep -Milliseconds 400
    }while([DateTime]::UtcNow -lt $end)
    Emit 'UIA_READINESS' @{attempts=$attempt;descendants=$desc.Count;edits=$edits.Count;buttons=$buttons.Count;ready=$uia}
    if($uia){
        $method='UIA'
        Emit 'UIA_WRITE_BEFORE' @{value=$vp.Current.Value;target=$value}
        $vp.SetValue($value)
        $clock=[Diagnostics.Stopwatch]::StartNew();$seen=$null;$reads=0
        do {
            $reads++
            # Reacquire the DOM element and pattern instead of relying on an old provider reference.
            $fresh=$element.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
            $matches=@($fresh|Where-Object {$_.Current.AutomationId -eq 'diagEdit' -and $_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Edit})
            $newPattern=$null
            if($matches.Count -eq 1 -and $matches[0].TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$newPattern)){
                $seen=$newPattern.Current.Value
                if($seen -ceq $value){break}
            }
            Start-Sleep -Milliseconds 200
        }while($clock.ElapsedMilliseconds -lt 5000)
        Emit 'UIA_WRITE_READBACK' @{observed=$seen;target=$value;reads=$reads;elapsed_ms=$clock.ElapsedMilliseconds}
        if($seen -cne $value){throw 'UIA value readback mismatch after bounded fresh queries; no second write'} 
        $freshButtons=@($fresh|Where-Object {$_.Current.AutomationId -eq 'diagButton' -and $_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Button})
        $ip=$null
        if($freshButtons.Count -ne 1 -or !$freshButtons[0].TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$ip)){throw 'Fresh button pattern unavailable'}
        Emit 'VALUE_WRITTEN' @{method=$method;value=$value}
        if(Test-Path -LiteralPath $eventFile){throw 'Event existed before invocation'}
        $ip.Invoke()
    }else{
        $method='MSAA'
        $hosts=@([ZvxProviderDiag]::Children($root)|Where-Object {[ZvxProviderDiag]::IsChild($root,$_) -and [ZvxProviderDiag]::Class($_) -ceq 'Chrome_RenderWidgetHostHWND'})
        if($hosts.Count -ne 1){throw "Expected exactly one render host; found $($hosts.Count)"}
        $nodes=@([ZvxProviderDiag]::Discover($hosts[0]))
        foreach($node in $nodes){Emit 'MSAA_NODE' @{role=$node.Role;name=$node.Name;value=$node.Value;state=$node.State;action=$node.Action}}
        if($nodes.Count -eq 0 -or $nodes[0].Role -ne 15){throw 'MSAA document root unavailable'}
        $edits=@($nodes|Where-Object {$_.Role -eq 42 -and $_.Name -ceq 'ZVX_UIA_WEBVIEW_EDIT' -and $_.Value -ceq 'ZVX_UIA_WEBVIEW_TEXT'})
        $buttons=@($nodes|Where-Object {$_.Role -eq 43 -and $_.Name -ceq 'ZVX_UIA_WEBVIEW_BUTTON' -and $_.Action -and $_.Action -notlike 'ERROR:*'})
        if($edits.Count -ne 1 -or $buttons.Count -ne 1){throw "MSAA targets ambiguous/unavailable: edit=$($edits.Count) button=$($buttons.Count)"}
        if($edits[0].State -isnot [int] -or ($edits[0].State -band 64) -or ($edits[0].State -band 1) -or $buttons[0].State -isnot [int] -or ($buttons[0].State -band 1)){throw 'MSAA target is readonly, unavailable or state unknown'}
        $edits[0].Write($value)
        if($edits[0].Read() -cne $value){throw 'MSAA value readback mismatch'}
        Emit 'VALUE_WRITTEN' @{method=$method;value=$value}
        if(Test-Path -LiteralPath $eventFile){throw 'Event existed before invocation'}
        $buttons[0].Invoke()
    }
    $end=[DateTime]::UtcNow.AddSeconds(10);$event=$null
    do {
        if($p.HasExited){throw 'Fixture exited before DOM event'}
        if(Test-Path -LiteralPath $eventFile){try{$event=Get-Content -LiteralPath $eventFile -Raw|ConvertFrom-Json;break}catch{}}
        Start-Sleep -Milliseconds 100
    }while([DateTime]::UtcNow -lt $end)
    if($null -eq $event -or $event.value -cne $value -or $event.result -cne $result -or $event.pid -ne $p.Id){throw 'Actual DOM event / Go receipt mismatch or timeout'}
    Emit 'DOM_EVENT_RECEIPT' @{method=$method;value=$event.value;result=$event.result;pid=$event.pid}
}finally{
    if($null -ne $p){
        if(!$p.HasExited){
            $closed=$p.CloseMainWindow()
            if(!$p.WaitForExit(10000)){$p.Kill();$p.WaitForExit();throw 'Fixture forced cleanup'}
            if(!$closed){throw 'Normal window close not acknowledged'}
        }
        if($p.ExitCode -ne 0){throw "Fixture exit $($p.ExitCode)"}
        $p.Dispose()
    }
    foreach($f in @($receipt,$eventFile)){if(Test-Path -LiteralPath $f){Remove-Item -LiteralPath $f -Force}}
}
Write-Host 'AS01_PROVIDER_ACTION_PASS_NOT_PRODUCT_PASS'
exit 0
