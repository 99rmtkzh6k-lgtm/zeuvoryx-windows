# Diagnostic only: reproduce the web preview and observe the native consent; never invoke its buttons.
param([Parameter(Mandatory=$true)][string]$ExpectedSid)
$ErrorActionPreference='Stop'
if($PSVersionTable.PSEdition -ne 'Desktop' -or ![Environment]::Is64BitProcess){throw 'Expected Windows PowerShell x64'}
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if($identity.User.Value -cne $ExpectedSid -or ([Security.Principal.WindowsPrincipal]::new($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Not the expected standard token'}
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$app=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
$receipt=Get-Content -LiteralPath (Join-Path $root 'product-composition.json') -Raw|ConvertFrom-Json
$installedSha=(Get-FileHash -LiteralPath $app).Hash.ToLowerInvariant()
if($installedSha -cne $receipt.identity_exe_sha256){throw 'Installed application SHA differs'}
Write-Host 'PA25_DIAGNOSTIC_INSTALLED_EXE_SHA256'
Write-Host $installedSha
. (Join-Path $PSScriptRoot 'prove_zeus_uia.ps1')
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class ZvxConsentObserver {
 public class Window {
  public long Handle, Owner, Parent; public uint Pid, Thread;
  public string Title, ClassName; public int ControlId;
  public bool TopLevel, Visible, Enabled, Minimized, Maximized, Foreground, OwnerEnabled, TextReadable;
 }
 private delegate bool EnumProc(IntPtr h, IntPtr l);
 [DllImport("user32.dll",SetLastError=true)] private static extern bool EnumWindows(EnumProc f, IntPtr l);
 [DllImport("user32.dll")] private static extern bool EnumChildWindows(IntPtr h, EnumProc f, IntPtr l);
 [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] private static extern int GetWindowText(IntPtr h,StringBuilder b,int n);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] private static extern int GetClassName(IntPtr h,StringBuilder b,int n);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] private static extern IntPtr SendMessageTimeout(IntPtr h,uint m,IntPtr w,StringBuilder b,uint f,uint ms,out UIntPtr r);
 [DllImport("user32.dll")] private static extern IntPtr GetWindow(IntPtr h,uint c);
 [DllImport("user32.dll")] private static extern IntPtr GetParent(IntPtr h);
 [DllImport("user32.dll")] private static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] private static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] private static extern bool IsWindowEnabled(IntPtr h);
 [DllImport("user32.dll")] private static extern bool IsIconic(IntPtr h);
 [DllImport("user32.dll")] private static extern bool IsZoomed(IntPtr h);
 [DllImport("user32.dll")] private static extern int GetDlgCtrlID(IntPtr h);
 public static long Foreground() { return GetForegroundWindow().ToInt64(); }
 private static Window Read(IntPtr h,bool top,uint expected) {
  uint pid; uint tid=GetWindowThreadProcessId(h,out pid);
  if(tid==0 || pid!=expected) return null;
  var title=new StringBuilder(4096);var cls=new StringBuilder(256);
  bool readable=true;
  if(top) GetWindowText(h,title,title.Capacity);
  else { UIntPtr result; readable=SendMessageTimeout(h,0x000D,(IntPtr)title.Capacity,title,2,150,out result)!=IntPtr.Zero; }
  GetClassName(h,cls,cls.Capacity);
  var owner=GetWindow(h,4);
  return new Window {Handle=h.ToInt64(),Owner=owner.ToInt64(),Parent=top?0:GetParent(h).ToInt64(),Pid=pid,Thread=tid,Title=title.ToString(),ClassName=cls.ToString(),ControlId=GetDlgCtrlID(h),TopLevel=top,Visible=IsWindowVisible(h),Enabled=IsWindowEnabled(h),Minimized=IsIconic(h),Maximized=IsZoomed(h),Foreground=GetForegroundWindow()==h,OwnerEnabled=owner!=IntPtr.Zero&&IsWindowEnabled(owner),TextReadable=readable};
 }
 public static Window[] Snapshot(uint expected) {
  var all=new List<Window>();
  if(!EnumWindows((h,l)=> {
   var w=Read(h,true,expected);if(w==null)return true;
   all.Add(w);
   EnumChildWindows(h,(c,u)=>{var child=Read(c,false,expected);if(child!=null)all.Add(child);return true;},IntPtr.Zero);
   return true;
  },IntPtr.Zero)) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
  return all.ToArray();
 }
}
'@
function Safe-Name([string]$value){
 if($null -eq $value){return ''}
 # Only visible labels and selectors, no ValuePattern contents, command lines, or token values.
 return ($value -replace '(?i)(token|authorization|password|secret|api[-_ ]?key)\s*[:=]\s*\S+','$1=[REDACTED]' -replace '(?i)\b[a-f0-9]{32,}\b','[REDACTED_HEX]')
}
function Emit([string]$kind,$data){
 Write-Host ($kind+' '+($data|ConvertTo-Json -Compress -Depth 8))
}
function Read-Node($node,[string]$path,[string]$source){
 $c=$node.Current
 $isModal=$null;$interaction=$null;$pattern=$null
 if($node.TryGetCurrentPattern([System.Windows.Automation.WindowPattern]::Pattern,[ref]$pattern)){
  $isModal=$pattern.Current.IsModal;$interaction=$pattern.Current.WindowInteractionState.ToString()
 }
 $invoke=$null;$hasInvoke=$node.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$invoke)
 [ordered]@{tree_path=$path;source=$source;pid=$c.ProcessId;hwnd=$c.NativeWindowHandle;name=if($c.IsPassword){'[PASSWORD_CONTROL]'}else{Safe-Name $c.Name};automation_id=Safe-Name $c.AutomationId;class=Safe-Name $c.ClassName;type=$c.ControlType.ProgrammaticName;enabled=$c.IsEnabled;offscreen=$c.IsOffscreen;focus=$c.HasKeyboardFocus;invoke_available=$hasInvoke;is_modal=$isModal;interaction=$interaction}
}
function Dump-Uia($rootElement,[string]$source){
 $walker=[System.Windows.Automation.TreeWalker]::RawViewWalker
 $queue=[Collections.Generic.Queue[object]]::new()
 $queue.Enqueue(@{node=$rootElement;path='0'})
 $count=0;$failed=0
 $deadline=[DateTime]::UtcNow.AddSeconds(25)
 while($queue.Count -gt 0 -and $count -lt 2000 -and [DateTime]::UtcNow -lt $deadline){
  $item=$queue.Dequeue()
  try{
   Emit 'PA25_DIAG_UIA_NODE' (Read-Node $item.node $item.path $source)
   $child=$walker.GetFirstChild($item.node);$index=0
   while($child -and $queue.Count -lt 2000 -and [DateTime]::UtcNow -lt $deadline){
    $queue.Enqueue(@{node=$child;path=($item.path+'.'+$index)})
    $child=$walker.GetNextSibling($child);$index++
   }
   if($child){$failed++;Emit 'PA25_DIAG_UIA_TRUNCATED_CHILDREN' @{source=$source;path=$item.path}}
  }catch{$failed++;Emit 'PA25_DIAG_UIA_READ_ERROR' @{source=$source;path=$item.path;exception=$_.Exception.GetType().FullName}}
  $count++
 }
 Emit 'PA25_DIAG_UIA_TREE_END' @{source=$source;nodes=$count;unvisited=$queue.Count;errors=$failed;complete=($queue.Count -eq 0 -and $failed -eq 0)}
}
function Snapshot([string]$phase){
 $rows=@([ZvxConsentObserver]::Snapshot([uint32]$process.Id))
 Emit 'PA25_DIAG_SNAPSHOT' @{phase=$phase;utc=[DateTime]::UtcNow.ToString('o');product_pid=$process.Id;product_session=$process.SessionId;observer_session=[Diagnostics.Process]::GetCurrentProcess().SessionId;foreground_hwnd=[ZvxConsentObserver]::Foreground();window_count=$rows.Count;selector=@{scope='Desktop immediate children';pid=$process.Id;title='ZEUVORYX — Confirmar limpeza';control_type='Button';names=@('No','Não');automation_id=''}}
 foreach($r in $rows){
  $r.Title=Safe-Name $r.Title
  Emit 'PA25_DIAG_WIN32_WINDOW' $r
 }
 # First compare the original desktop-root selector; then query the same PID's HWNDs directly.
 $desktop=@([System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,[System.Windows.Automation.Condition]::TrueCondition))
 foreach($node in $desktop){
  try{
   if($node.Current.ProcessId -eq $process.Id){
    Emit 'PA25_DIAG_UIA_DESKTOP_CHILD' (Read-Node $node '0' 'desktop-child')
   }
  }catch{Emit 'PA25_DIAG_UIA_DESKTOP_ERROR' @{exception=$_.Exception.GetType().FullName}}
 }
 # Query modal candidates first, independently of the original UIA root visibility. The raw HWND trees include the main app and modal.
 foreach($r in @($rows|Where-Object {$_.TopLevel}|Sort-Object @{Expression={if($_.ClassName -eq '#32770'){0}else{1}}})){
  try{
   $node=[System.Windows.Automation.AutomationElement]::FromHandle([IntPtr]$r.Handle)
   if($node.Current.ProcessId -ne $process.Id){throw 'UIA handle PID differs'}
   Dump-Uia $node ('from-hwnd-'+$r.Handle)
  }catch{Emit 'PA25_DIAG_UIA_HANDLE_ERROR' @{hwnd=$r.Handle;exception=$_.Exception.GetType().FullName}}
 }
 Emit 'PA25_DIAG_SNAPSHOT_END' @{phase=$phase;utc=[DateTime]::UtcNow.ToString('o')}
}
# Recreate only the synthetic cleanup preview state from the previous proof.
$local=[Environment]::GetFolderPath('LocalApplicationData')
$roaming=[Environment]::GetFolderPath('ApplicationData')
$documents=[Environment]::GetFolderPath('MyDocuments')
$temp=Join-Path $local 'Temp'
$qdir=Join-Path $roaming 'ZEUVORYX\quarantine'
$logDir=Join-Path $local 'ZEUVORYX\CleanupAudit'
$auditDir=Join-Path $roaming 'ZEUVORYX\lab305-audit'
if((Test-Path -LiteralPath $auditDir) -or (Test-Path -LiteralPath $logDir)){throw 'Require fresh user profile'}
foreach($dir in @($temp,$documents,$qdir,(Join-Path $local 'ZEUVORYX'))){[IO.Directory]::CreateDirectory($dir)|Out-Null}
$tag='pa25-'+[Guid]::NewGuid().ToString('N')
$old=Join-Path $temp ($tag+'-old.tmp')
$recent=Join-Path $temp ($tag+'-recent.tmp')
$locked=Join-Path $temp ($tag+'-locked.tmp')
$replace=Join-Path $temp ($tag+'-replace.tmp')
$protected=@((Join-Path $documents ($tag+'.tmp')),(Join-Path $qdir ($tag+'.tmp')),(Join-Path (Join-Path $local 'ZEUVORYX') ($tag+'.tmp')))
foreach($file in @($old,$recent,$locked,$replace)+$protected){[IO.File]::WriteAllText($file,$tag);if($file -ne $recent){[IO.File]::SetLastWriteTimeUtc($file,[DateTime]::UtcNow.AddDays(-10))}}
$lock=[IO.File]::Open($locked,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::None)
$process=Start-Process -FilePath $app -WorkingDirectory $root -PassThru
try{
 $pr=Get-CimInstance Win32_Process -Filter "ProcessId=$($process.Id)"
 if(!$pr -or $pr.ExecutablePath -ine $app){throw 'Unexpected application process'}
 Emit 'PA25_DIAG_PROCESS' @{pid=$process.Id;session=$process.SessionId;standard_account=$true}
 $w=Wait-AS01 {
  $process.Refresh()
  if($process.HasExited){throw 'Product exited before diagnostic'}
  if($process.MainWindowHandle -ne 0 -and $process.MainWindowTitle.StartsWith('ZEUVORYX | 3.0.27 LAB')){[System.Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)}
 } 45 'installed product window'
 $buttonType=[System.Windows.Automation.ControlType]::Button
 $intro=Find-AS01Control $w '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
 if($intro){Invoke-AS01Control $intro}
 Invoke-AS01Target $w '' @('Ferramentas','Tools','Herramientas')
 Invoke-AS01Target $w 'previewCleanup' @('Examinar temporários')
 Emit 'PA25_DIAG_WEB_PREVIEW' @{selector='previewCleanup';action='ordinary UIA InvokePattern'}
 Invoke-AS01Target $w 'yes' @('Confirmar','Confirm')
 Emit 'PA25_DIAG_WEB_CONFIRM' @{selector='yes';action='ordinary UIA InvokePattern';native_consent_invoked=$false}
 $result='NOT_FOUND'
 try{
  $target=Wait-AS01 {
   $windows=[System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,[System.Windows.Automation.Condition]::TrueCondition)
   foreach($candidate in $windows){
    if($candidate.Current.ProcessId -eq $process.Id -and $candidate.Current.Name -eq 'ZEUVORYX — Confirmar limpeza'){
     Find-AS01Control $candidate '' @('No','Não') ([System.Windows.Automation.ControlType]::Button)
    }
   }
  } 15 'native cleanup consent no'
  $result='FOUND_NOT_INVOKED'
  Emit 'PA25_DIAG_ORIGINAL_SELECTOR_FOUND' (Read-Node $target '0' 'original-selector')
 }catch{
  if($_.Exception.Message -cne 'AS01 UI Automation timeout: native cleanup consent no'){throw}
  $result='TIMEOUT'
 }
 Snapshot $result
 Emit 'PA25_DIAG_FINISHED' @{result=$result;native_consent_invoked=$false;criteria_approved=$false;synthetic_old_file_present=(Test-Path -LiteralPath $old -PathType Leaf)}
}catch{
 Emit 'PA25_DIAG_ABORT' @{exception=$_.Exception.GetType().FullName;message=Safe-Name $_.Exception.Message}
 try{Snapshot 'PRECONDITION_FAILURE'}catch{Emit 'PA25_DIAG_SNAPSHOT_FAILED' @{exception=$_.Exception.GetType().FullName}}
 throw
}finally{
 $lock.Dispose()
 # No action on the decision dialog; disposable VM teardown is not a shutdown proof.
 $process.Dispose()
}
