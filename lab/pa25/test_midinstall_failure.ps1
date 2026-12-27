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
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class ZvxCancelNative {
  public class Item {
    public long Handle; public long Parent; public int Pid; public int Session;
    public string ClassName; public string Text; public bool Enabled; public bool Visible;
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
  private static Item Read(IntPtr h, IntPtr parent) {
    uint pid, sid; GetWindowThreadProcessId(h,out pid); ProcessIdToSessionId(pid,out sid);
    var cls=new StringBuilder(256); GetClassName(h,cls,cls.Capacity);
    var txt=new StringBuilder(2048);
    if(parent==IntPtr.Zero) GetWindowText(h,txt,txt.Capacity);
    else { UIntPtr ignored; SendMessageTimeout(h,0x000D,(IntPtr)txt.Capacity,txt,2,150,out ignored); }
    return new Item {Handle=h.ToInt64(),Parent=parent.ToInt64(),Pid=(int)pid,Session=(int)sid,ClassName=cls.ToString(),Text=txt.ToString(),Enabled=IsWindowEnabled(h),Visible=IsWindowVisible(h)};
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
  public static bool Click(Item item, int[] pids) {
    uint pid; var h=new IntPtr(item.Handle); var parent=new IntPtr(item.Parent);
    GetWindowThreadProcessId(h,out pid);
    if(item.Parent==0 || item.Pid!=(int)pid || Array.IndexOf(pids,(int)pid)<0 || !IsChild(parent,h)) return false;
    var current=Read(h,parent);
    if(!current.Enabled || !current.Visible || current.Text!=item.Text ||
       current.ClassName.IndexOf("button",StringComparison.OrdinalIgnoreCase)<0) return false;
    return PostClick(h,0x00F5,IntPtr.Zero,IntPtr.Zero);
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
   # The first run proved the real OS error but UIA could not acknowledge its dialog.
   # Reuse the prior proven Win32 observer confined to this setup process tree.
   $ids=[int[]]@($owned)
   $nativeRows=@([ZvxCancelNative]::Snapshot($ids))
   $proof.last_native_windows=@($nativeRows|Where-Object {$_.Visible}|Select-Object Handle,Parent,Pid,ClassName,Text,Enabled)
   foreach($top in @($nativeRows|Where-Object {$_.Parent -eq 0 -and $_.Visible})){
    $children=@($nativeRows|Where-Object {$_.Parent -eq $top.Handle -and $_.Visible})
    $context=($top.Text+' '+(($children|Where-Object {$_.ClassName -notmatch 'button'}|ForEach-Object {$_.Text}) -join ' '))
    if($context -notmatch '(?i)product-composition\.json'){continue}
    $targets=@($children|Where-Object {$_.Enabled -and $_.ClassName -match 'button' -and $_.Text.Replace('&','').Trim() -in @('Abort','Abortar','Anular','Cancelar')})
    if($targets.Count -ne 1){continue}
    if(!(Test-Path -LiteralPath $collision -PathType Container) -or @(Get-ChildItem -LiteralPath $collision -Force).Count -ne 0){throw 'Injected directory changed'}
    $proof.error_dialog=$context
    $proof.error_button=$targets[0].Text
    [IO.Directory]::Delete($collision,$false)
    $proof.external_obstruction_removed=$true;Save-Proof
    if(![ZvxCancelNative]::Click($targets[0],$ids)){throw 'Native abort invocation refused'}
    $clicked=$true;break
   }
   if($clicked){continue}
   $windows=[System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,[System.Windows.Automation.Condition]::TrueCondition)
   foreach($w in $windows){
    try {
     if(!$owned.Contains($w.Current.ProcessId)){continue}
     $nodes=$w.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
     $names=@($nodes|ForEach-Object {$_.Current.Name})
     if(($names -join ' ') -notmatch '(?i)product-composition\.json'){continue}
     $b=@($nodes|Where-Object {$_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Button -and $_.Current.IsEnabled -and $_.Current.Name.Replace('&','').Trim() -in @('Abort','Abortar','Anular','Cancelar')})
     if($b.Count -ne 1){continue}
     $pattern=$null
     if(!$b[0].TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pattern)){continue}
     $proof.error_dialog=$names
     if(!(Test-Path -LiteralPath $collision -PathType Container) -or @(Get-ChildItem -LiteralPath $collision -Force).Count -ne 0){throw 'Injected directory changed'}
     # Remove ONLY the external obstruction before acknowledging the actual error.
     [IO.Directory]::Delete($collision,$false)
     $proof.external_obstruction_removed=$true;Save-Proof
     $pattern.Invoke();$clicked=$true;break
    }catch [System.Windows.Automation.ElementNotAvailableException]{}
   }
  }
  $p.Refresh()
  if($p.HasExited -and !@($rows|Where-Object {$owned.Contains([int]$_.ProcessId) -and $_.ProcessId -ne $p.Id}).Count){break}
  Start-Sleep -Milliseconds 100
 }
 if(!$p.HasExited){throw 'Setup remained active after intermediate error'}
 $proof.exit_code=$p.ExitCode
 $proof.error_acknowledged=$clicked
 $proof.residual_root=Test-Path -LiteralPath $root
 $proof.residual_marker=Test-Path -LiteralPath $marker
 $proof.residual_registration=Test-Path -LiteralPath $reg
 $proof.residual_shortcut=Test-Path -LiteralPath $shortcut
 if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 75|Write-Host}
 if(!$inserted -or !$clicked -or $p.ExitCode -notin @(4,5) -or $proof.residual_root -or $proof.residual_marker -or $proof.residual_registration -or $proof.residual_shortcut){throw 'Actual mid-install fault or rollback not established'}
 if((Get-FileHash -LiteralPath $setup).Hash.ToLowerInvariant() -cne $proof.installer_sha256){throw 'Installer bytes changed'}
 $proof.status='PASS_REAL_MIDINSTALL_FAILURE_ROLLBACK';Save-Proof
 Write-Host 'PA25_REAL_MIDINSTALL_FAILURE_ROLLBACK_PASS'
}catch{$proof.status='FAIL';$proof.error=$_.Exception.Message;Save-Proof;if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 45|Write-Host};throw}
finally{$p.Dispose()}
