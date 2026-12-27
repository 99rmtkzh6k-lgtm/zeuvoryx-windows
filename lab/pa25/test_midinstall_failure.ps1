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
}catch{$proof.status='FAIL';$proof.error=$_.Exception.Message;Save-Proof;throw}
finally{$p.Dispose()}
