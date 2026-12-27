param(
 [Parameter(Mandatory=$true)][string]$Work
)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'CI only'}
$work=(Resolve-Path -LiteralPath $Work).Path
$setup=Join-Path $work 'out\ZEUVORYX-327-Product-AS00-LAB.exe'
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$marker='HKLM:\SOFTWARE\ZEUVORYX\LAB327-PA25'
$reg='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$shortcut=Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'ZEUVORYX SHIELD LAB.lnk'
$collision=Join-Path $root 'product-composition.json'
foreach($path in @($root,$marker,$reg,$shortcut)){if(Test-Path -LiteralPath $path){throw "Preexisting product: $path"}}
$manifest=Get-Content -LiteralPath (Join-Path $work 'product-composition.json') -Raw|ConvertFrom-Json
$first=@($manifest.files.PSObject.Properties|Where-Object {$_.Value.bytes -gt 0}|Sort-Object Name)[0]
if(!$first -or $first.Name -notmatch '^[a-zA-Z0-9_.+ ()-]+(/[a-zA-Z0-9_.+ ()-]+)*$' -or $first.Name.Split('/') -contains '..'){throw 'No safe early payload'}
$early=Join-Path $root ($first.Name.Replace('/','\'))
$proof=[ordered]@{scope='actual intermediate installer I/O failure via external conflicting directory; no installer test flag';status='STARTED';installer_sha256=(Get-FileHash -LiteralPath $setup).Hash.ToLowerInvariant();first_payload=$first.Name;expected_first_sha=$first.Value.sha256}
$evidence=Join-Path $work 'midinstall-evidence.json'
function Save-Proof {$proof|ConvertTo-Json -Depth 8|Set-Content -LiteralPath $evidence -Encoding utf8}
Save-Proof
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class ZvxCancelNative {
  public class Item {
    public long Handle; public long Parent; public int Pid; public int Session;
    public string ClassName; public string Text; public bool Enabled; public bool Visible; public int ControlId;
  }
  private delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] private static extern bool EnumWindows(EnumProc f, IntPtr l);
  [DllImport("user32.dll")] private static extern bool EnumChildWindows(IntPtr p, EnumProc f, IntPtr l);
  [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern int GetClassName(IntPtr h, StringBuilder t, int n);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern int GetWindowText(IntPtr h, StringBuilder t, int n);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern IntPtr SendMessageTimeout(IntPtr h, uint m, IntPtr w, StringBuilder l, uint f, uint ms, out UIntPtr r);
  [DllImport("user32.dll", EntryPoint="PostMessageW", SetLastError=true)] private static extern bool PostClick(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll")] private static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] private static extern bool IsWindowEnabled(IntPtr h);
  [DllImport("user32.dll")] private static extern bool IsChild(IntPtr p, IntPtr h);
  [DllImport("kernel32.dll")] private static extern bool ProcessIdToSessionId(uint p, out uint s);
  [DllImport("user32.dll")] private static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] private static extern int GetDlgCtrlID(IntPtr h);
  [StructLayout(LayoutKind.Sequential)] private struct RECT { public int left,top,right,bottom; }
  [StructLayout(LayoutKind.Sequential)] private struct GUI { public uint Size,Flags; public IntPtr Active,Focus,Capture,MenuOwner,MoveSize,Caret; public RECT CaretRect; }
  [DllImport("user32.dll",SetLastError=true)] private static extern bool GetGUIThreadInfo(uint thread,ref GUI info);
  public static long Foreground() { return GetForegroundWindow().ToInt64(); }
  public static bool IsActiveError(Item top,int[] pids) {
    if(top.Parent!=0 || top.ClassName!="#32770" || top.Text!="Erro") return false;
    var h=new IntPtr(top.Handle);
    uint pid; uint tid=GetWindowThreadProcessId(h,out pid);
    if(tid==0 || pid!=(uint)top.Pid || Array.IndexOf(pids,(int)pid)<0 || GetForegroundWindow()!=h) return false;
    var current=Read(h,IntPtr.Zero);
    if(!current.Visible || !current.Enabled || current.ClassName!="#32770" || current.Text!="Erro") return false;
    var info=new GUI(); info.Size=(uint)Marshal.SizeOf(typeof(GUI));
    return GetGUIThreadInfo(tid,ref info) && info.Active==h && GetForegroundWindow()==h;
  }
  private static Item Read(IntPtr h, IntPtr parent) {
    uint pid, sid; GetWindowThreadProcessId(h,out pid); ProcessIdToSessionId(pid,out sid);
    var cls=new StringBuilder(256); GetClassName(h,cls,cls.Capacity);
    var txt=new StringBuilder(2048);
    if(parent==IntPtr.Zero) GetWindowText(h,txt,txt.Capacity);
    else { UIntPtr ignored; SendMessageTimeout(h,0x000D,(IntPtr)txt.Capacity,txt,2,150,out ignored); }
    return new Item {Handle=h.ToInt64(),Parent=parent.ToInt64(),Pid=(int)pid,Session=(int)sid,ClassName=cls.ToString(),Text=txt.ToString(),Enabled=IsWindowEnabled(h),Visible=IsWindowVisible(h),ControlId=GetDlgCtrlID(h)};
  }
  public static Item[] Snapshot(int[] pids) {
    var set=new HashSet<int>(pids); var list=new List<Item>();
    EnumWindows((h,l)=> {
      uint p; GetWindowThreadProcessId(h,out p);
      if(!set.Contains((int)p)) return true;
      var top=Read(h,IntPtr.Zero); list.Add(top);
      if(!top.Visible) return true;
      EnumChildWindows(h,(c,unused)=>{
        uint cp; GetWindowThreadProcessId(c,out cp);
        if(set.Contains((int)cp)) list.Add(Read(c,h)); return true;
      },IntPtr.Zero);
      return true;
    },IntPtr.Zero);
    return list.ToArray();
  }
  public static bool IsExactCancel(Item item, Item top,int[] pids) {
    uint pid; var h=new IntPtr(item.Handle); var parent=new IntPtr(top.Handle);
    GetWindowThreadProcessId(h,out pid);
    if(item.Parent!=top.Handle || item.Pid!=top.Pid || pid!=(uint)top.Pid || !IsChild(parent,h) || !IsActiveError(top,pids)) return false;
    var current=Read(h,parent);
    return current.Enabled && current.Visible && current.Text=="Cancelar instala\u00e7\u00e3o" &&
           current.ClassName=="Button" && current.ControlId==item.ControlId;
  }
  public static bool Click(Item item, Item top, int[] pids) {
    if(!IsExactCancel(item,top,pids) || !IsActiveError(top,pids)) return false;
    return PostClick(new IntPtr(item.Handle),0x00F5,IntPtr.Zero,IntPtr.Zero);
  }
}
'@
Add-Type -TypeDefinition @'
using System;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using System.Security.Cryptography;
public static class PA25Fault {
 public static Task<string> Watch(string early,string expected,string collision,int seconds) {
  return Task.Run(() => {
   var end=DateTime.UtcNow.AddSeconds(seconds);
   while(DateTime.UtcNow<end) {
    if(File.Exists(early)) {
     string hash=null;
     try { using(var f=File.Open(early,FileMode.Open,FileAccess.Read,FileShare.Read)) using(var sha=SHA256.Create()) hash=BitConverter.ToString(sha.ComputeHash(f)).Replace("-","").ToLowerInvariant(); }
     catch(IOException) {}
     if(hash==expected) {
      if(File.Exists(collision)||Directory.Exists(collision)) throw new InvalidOperationException("Fault target already exists");
      Directory.CreateDirectory(collision);
      return hash;
     }
    }
    Thread.Sleep(2);
   }
   throw new TimeoutException("No completed early payload before timeout");
  });
 }
}
'@
$log=Join-Path $work 'midinstall.log'
$watch=[PA25Fault]::Watch($early,$first.Value.sha256,$collision,180)
$p=Start-Process -FilePath $setup -ArgumentList @('/SP-','/SILENT','/NORESTART','/LANG=brazilianportuguese',('/LOG="'+$log+'"')) -PassThru
$owned=[Collections.Generic.HashSet[int]]::new();[void]$owned.Add($p.Id)
$clicked=$false;$inserted=$false
try {
 $deadline=[DateTime]::UtcNow.AddMinutes(5)
 while([DateTime]::UtcNow -lt $deadline){
  if($watch.IsFaulted){throw $watch.Exception}
  if($watch.IsCompleted -and !$inserted){
   $proof.observed_first_sha=$watch.Result
   $proof.fault_directory_created=Test-Path -LiteralPath $collision -PathType Container
   if(!$proof.fault_directory_created){throw 'Fault was not present'}
   $inserted=$true;Save-Proof
  }
  $rows=@(Get-CimInstance Win32_Process)
  do{$n=$owned.Count;foreach($r in $rows){if($owned.Contains([int]$r.ParentProcessId)){[void]$owned.Add([int]$r.ProcessId)}}}while($owned.Count -ne $n)
  if($inserted -and !$clicked){
   $ids=[int[]]@($owned)
   $nativeRows=@([ZvxCancelNative]::Snapshot($ids))
   $proof.last_native_windows=@($nativeRows|Where-Object {$_.Visible}|Select-Object Handle,Parent,Pid,ClassName,Text,Enabled,ControlId)
   $proof.last_foreground=[ZvxCancelNative]::Foreground()
   # DirectUIHWND did not expose the dialog body in native snapshot in run 52102468891.
   # Require the exact actual setup error from its own log, not wizard progress text.
   $errorBlock=$null
   if(Test-Path -LiteralPath $log -PathType Leaf){
    $stream=[IO.File]::Open($log,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::ReadWrite)
    try{$reader=[IO.StreamReader]::new($stream);try{$logText=$reader.ReadToEnd()}finally{$reader.Dispose()}}finally{$stream.Dispose()}
    $at=$logText.LastIndexOf('Message box (Abort/Retry/Ignore):',[StringComparison]::Ordinal)
    if($at -ge 0){
     $candidate=$logText.Substring($at)
     if($candidate.Contains($collision) -and $candidate -match '(?is)MoveFile[^\r\n]*183' -and $candidate -match '(?i)Cannot create a file when that file already exists'){$errorBlock=$candidate}
    }
   }
   if($errorBlock){
    $proof.error_log=$errorBlock
    foreach($top in @($nativeRows|Where-Object {$_.Parent -eq 0 -and $_.ClassName -ceq '#32770' -and $_.Text -ceq 'Erro' -and $_.Visible -and $_.Enabled})){
     if(![ZvxCancelNative]::IsActiveError($top,$ids)){continue}
     $exactLabel='Cancelar instala'+[char]0x00e7+[char]0x00e3+'o'
     $targets=@($nativeRows|Where-Object {$_.Parent -eq $top.Handle -and $_.Pid -eq $top.Pid -and $_.Visible -and $_.Enabled -and $_.ClassName -ceq 'Button' -and $_.Text -ceq $exactLabel})
     if($targets.Count -ne 1 -or ![ZvxCancelNative]::IsExactCancel($targets[0],$top,$ids)){continue}
     if(!(Test-Path -LiteralPath $collision -PathType Container) -or @(Get-ChildItem -LiteralPath $collision -Force).Count -ne 0){throw 'Injected directory changed'}
     $proof.error_dialog=$top|Select-Object Handle,Pid,ClassName,Text
     $proof.error_button=$targets[0]|Select-Object Handle,Parent,Pid,ClassName,Text,ControlId
     $proof.foreground_and_active_verified=$true
     [IO.Directory]::Delete($collision,$false)
     $proof.external_obstruction_removed=$true;Save-Proof
     if(![ZvxCancelNative]::Click($targets[0],$top,$ids)){throw 'Exact foreground modal invocation refused'}
     $clicked=$true; $proof.exact_modal_click_posted=$true;Save-Proof;break
    }
   }
  }
  $p.Refresh()
  if($p.HasExited -and !@($rows|Where-Object {$owned.Contains([int]$_.ProcessId) -and $_.ProcessId -ne $p.Id}).Count){break}
  Start-Sleep -Milliseconds 100
 }
 if(!$p.HasExited){throw 'Setup remained active after intermediate error'}
 $remaining=@(Get-CimInstance Win32_Process|Where-Object {$owned.Contains([int]$_.ProcessId)})
 $proof.remaining_setup_processes=@($remaining|Select-Object Name,ProcessId,ParentProcessId)
 $proof.exit_code=$p.ExitCode
 $proof.error_acknowledged=$clicked
 $proof.residual_root=Test-Path -LiteralPath $root
 $proof.residual_marker=Test-Path -LiteralPath $marker
 $proof.residual_registration=Test-Path -LiteralPath $reg
 $proof.residual_shortcut=Test-Path -LiteralPath $shortcut
 if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 75|Write-Host}
 if(!$inserted -or !$clicked -or $remaining.Count -ne 0 -or $p.ExitCode -notin @(4,5) -or $proof.residual_root -or $proof.residual_marker -or $proof.residual_registration -or $proof.residual_shortcut){throw 'Actual mid-install fault or rollback not established'}
 if((Get-FileHash -LiteralPath $setup).Hash.ToLowerInvariant() -cne $proof.installer_sha256){throw 'Installer bytes changed'}
 $proof.status='PASS_REAL_MIDINSTALL_FAILURE_ROLLBACK';Save-Proof
 Write-Host 'PA25_REAL_MIDINSTALL_FAILURE_ROLLBACK_PASS'
}catch{$proof.status='FAIL';$proof.error=$_.Exception.Message;Save-Proof;if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 45|Write-Host};throw}
finally{$p.Dispose()}
