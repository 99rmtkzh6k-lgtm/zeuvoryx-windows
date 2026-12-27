# Orchestrates one internal installer only. Must not be used on a physical or populated machine.
param([Parameter(Mandatory=$true)][string]$Work)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'CI only'}
$work=(Resolve-Path -LiteralPath $Work).Path
$setup=Join-Path $work 'out\ZEUVORYX-327-Product-AS00-LAB.exe'
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$marker='HKLM:\SOFTWARE\ZEUVORYX\LAB327-PA25'
$reg='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$shortcut=Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'ZEUVORYX SHIELD LAB.lnk'
$paths=@($root,$marker,$reg,$shortcut)
foreach($path in $paths){if(Test-Path -LiteralPath $path){throw "Preexisting product: $path"}}
if(@(Get-Process -Name llama-server -ErrorAction SilentlyContinue).Count){throw 'Preexisting runtime'}
$sha=(Get-FileHash -LiteralPath $setup).Hash.ToLowerInvariant()
$manifest=Join-Path $work 'product-composition.json'
$manifestSha=(Get-FileHash -LiteralPath $manifest).Hash.ToLowerInvariant()
$evidence=Join-Path $work 'pa25-lifecycle-evidence.json'
$proof=[ordered]@{status='STARTED';installer_sha256=$sha;manifest_sha256=$manifestSha;release_authorized=$false;consumer_homologation='NOT_PROVEN';criteria=[ordered]@{}}
function Save-Proof {$proof|ConvertTo-Json -Depth 12|Set-Content -LiteralPath $evidence -Encoding utf8}
function Mark([string]$criterion,[string]$status){$proof.criteria[$criterion]=$status;Save-Proof}
function Assert-Package {if((Get-FileHash -LiteralPath $setup).Hash.ToLowerInvariant() -cne $sha){throw 'Installer identity differs'}}
function Invoke-Setup([string]$exe,[string]$label,[bool]$expect){
 Assert-Package
 $args=@('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/LOG="'+(Join-Path $work ($label+'.log'))+'"'))
 if($exe -eq $setup){$args+='/SP-'}
 $p=Start-Process -FilePath $exe -ArgumentList $args -PassThru -Wait
 if(($p.ExitCode -eq 0) -ne $expect){throw "Unexpected setup exit $label $($p.ExitCode)"}
}
function Check-Owned {
 $legacy=Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
 & $legacy -NoProfile -NonInteractive -File (Join-Path $PSScriptRoot 'pa25-guard.ps1') -Mode Check -ManifestSha $manifestSha
 if($LASTEXITCODE -ne 0){throw 'Installed guard check failed'}
}
function Snapshot-UserFiles([string[]]$files){
 $out=[ordered]@{}
 foreach($f in @($files|Sort-Object)){if(!(Test-Path -LiteralPath $f -PathType Leaf)){throw "Missing user file: $f"};$out[$f]=(Get-FileHash -LiteralPath $f).Hash.ToLowerInvariant()}
 return ($out|ConvertTo-Json -Compress)
}
function Snapshot-Protected([string]$label){
 $path=Join-Path $work "protections-$label.json"
 & (Join-Path $PSScriptRoot 'read_protections.ps1') -Output $path
 return (Get-Content -LiteralPath $path -Raw|ConvertFrom-Json)
}
Save-Proof
$accounts=@()
try{
 $before=Snapshot-Protected 'before'
 Assert-Package
 & (Join-Path $PSScriptRoot 'test_midinstall_failure.ps1') -Work $work
 $mid=Get-Content -LiteralPath (Join-Path $work 'midinstall-evidence.json') -Raw|ConvertFrom-Json
 if($mid.status -cne 'PASS_REAL_MIDINSTALL_FAILURE_ROLLBACK' -or $mid.installer_sha256 -cne $sha){throw 'Intermediate failure proof not green on same installer'}
 Mark 'actual_midinstall_rollback' 'PASS'
 # Unknown root refusal on this artifact; remove only our known sentinel.
 New-Item -ItemType Directory -Path $root|Out-Null
 $foreign=Join-Path $root 'pa25-foreign.txt'
 [IO.File]::WriteAllText($foreign,'PA25 foreign directory')
 Invoke-Setup $setup 'unknown-root' $false
 if([IO.File]::ReadAllText($foreign) -cne 'PA25 foreign directory' -or @(Get-ChildItem -LiteralPath $root -Force).Count -ne 1){throw 'Foreign root changed'}
 [IO.File]::Delete($foreign);[IO.Directory]::Delete($root,$false)
 Mark 'unknown_root_refused' 'PASS'
 Invoke-Setup $setup 'fresh-install' $true
 Check-Owned
 if(!(Test-Path -LiteralPath $shortcut -PathType Leaf)){throw 'Shortcut missing'}
 Mark 'installed_manifest_and_marker' 'PASS'
 $probeRoot=Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) ('ZEUVORYX-PA25-'+[Guid]::NewGuid().ToString('N'))
 New-Item -ItemType Directory -Path $probeRoot|Out-Null
 & icacls.exe $probeRoot /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX'|Out-Host
 if($LASTEXITCODE -ne 0){throw 'Probe directory ACL failed'}
 Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'installed_ui_probe.ps1') -Destination $probeRoot
 Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'cross_user_probe.ps1') -Destination $probeRoot
 Copy-Item -LiteralPath (Join-Path $PSScriptRoot '..\as00_product\prove_zeus_uia.ps1') -Destination $probeRoot
 . (Join-Path $PSScriptRoot '..\as00_product\native_profile_launch.ps1')
 $users=Get-LocalGroup -SID 'S-1-5-32-545'
 for($i=0;$i -lt 2;$i++){
  $name='ZvxLab'+[Guid]::NewGuid().ToString('N').Substring(0,10)
  $password=ConvertTo-SecureString ('Zvx!9a'+[Guid]::NewGuid().ToString('N')) -AsPlainText -Force
  $user=New-LocalUser -Name $name -Password $password -Description 'Ephemeral PA25 standard user proof'
  if(!(Get-LocalGroupMember -Group $users.Name|Where-Object {$_.SID -eq $user.SID})){Add-LocalGroupMember -Group $users.Name -Member $user}
  $accounts+=@{name=$name;password=$password;sid=$user.SID.Value}
 }
 $owner=$accounts[0];$other=$accounts[1]
 $log=Join-Path $work 'installed-ui.stdout.log'
 Invoke-NativeProfileProbe -User $owner.name -Password $owner.password -Sid $owner.sid -Probe (Join-Path $probeRoot 'installed_ui_probe.ps1') -Log $log -Timeout 900000
 $result=Get-Content -LiteralPath $log -Raw
 foreach($s in @('PA25_PRODUCT_CLI_100_FILES_3_IOC_PASS','PA25_PRODUCT_NATIVE_CONSENT_DENIED_AND_LOGGED','PA25_PRODUCT_CLEANUP_CONSENT_PROTECTED_DIRECTORIES_TOCTOU_LOG_OWNER_PASS','PA25_PRODUCT_RECOVERY_RECEIPTS_PASS','PA25_PRODUCT_QUARANTINE_ROUNDTRIP_PASS','PA25_PRODUCT_CANCEL_ACTUAL_PASS','AS01A_INSTALLED_GENERATION_PASS','PA25_PRODUCT_RUNTIME_RESOURCES','PA25_PRODUCT_ZERO_OBSERVED_OWN_PROCESSES_PASS')){
  if(!$result.Contains($s)){throw "Missing installed product marker $s"}
  Mark $s 'PASS'
 }
 $profileEntry=Get-ItemProperty -LiteralPath ('HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\'+$owner.sid)
 $profile=[Environment]::ExpandEnvironmentVariables($profileEntry.ProfileImagePath)
 $logDir=Join-Path $profile 'AppData\Local\ZEUVORYX\CleanupAudit'
 $logFiles=@(Get-ChildItem -LiteralPath $logDir -Filter 'cleanup-refusals-*.jsonl' -File)
 if(!$logFiles.Count){throw 'No installed local refusal log'}
 $target=[ordered]@{owner=$owner.sid;path=$logDir;file=$logFiles[0].Name}
 $target|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $probeRoot 'cross-target.json') -Encoding utf8
 Invoke-NativeProfileProbe -User $other.name -Password $other.password -Sid $other.sid -Probe (Join-Path $probeRoot 'cross_user_probe.ps1') -Log (Join-Path $work 'cross-user.stdout.log') -Timeout 120000
 if((Get-Content -LiteralPath (Join-Path $work 'cross-user.stdout.log') -Raw) -notmatch 'PA25_PRODUCT_CROSS_ACCOUNT_LOG_LIST_AND_READ_DENIED'){throw 'No cross-user denial marker'}
 Mark 'installed_log_cross_account' 'PASS'
 $personal=@(Get-ChildItem -LiteralPath (Join-Path $profile 'Documents') -Filter 'pa25-*.tmp' -File)
 if(!$personal.Count){throw 'No actual profile data sentinel'}
 $userFiles=@($personal.FullName)+@($logFiles.FullName)
 $dataBefore=Snapshot-UserFiles $userFiles
 Invoke-Setup $setup 'reinstall' $true
 Check-Owned
 if((Snapshot-UserFiles $userFiles) -cne $dataBefore){throw 'Reinstall changed personal data or refusal log'}
 Mark 'same_artifact_reinstall_preserves_user_data' 'PASS'
 Invoke-Setup (Join-Path $root 'unins000.exe') 'uninstall' $true
 foreach($path in $paths){if(Test-Path -LiteralPath $path){throw "Own uninstall residue: $path"}}
 if((Snapshot-UserFiles $userFiles) -cne $dataBefore){throw 'Uninstall changed personal data or refusal log'}
 if(@(Get-Process -Name llama-server,ZeusSTT -ErrorAction SilentlyContinue).Count){throw 'Own runtime remains after uninstall'}
 Mark 'uninstall_preserves_user_data' 'PASS'
 Assert-Package
 $after=Snapshot-Protected 'after'
 # Equality is necessary, not equivalent to active SmartScreen/SAC consumer proof.
 foreach($field in @('defender','defender_preferences','defender_exclusions','firewall','smartscreen','smart_app_control')){
  $old=$before.$field|ConvertTo-Json -Compress -Depth 12;$new=$after.$field|ConvertTo-Json -Compress -Depth 12
  if(!$old -or !$new -or $old -cne $new -or $old -match 'UNREADABLE|NOT_REPORTED'){Mark ("protection_"+$field) 'NOT_ESTABLISHED'}else{Mark ("protection_"+$field) 'OBSERVED_VALUES_UNCHANGED'}
 }
 $proof.status='MEASURED_CRITERIA_ONLY_REQUIRES_REVIEW'
 Save-Proof
}catch{$proof.status='FAIL';$proof.error=$_.Exception.Message;Save-Proof;throw}
finally{
 # The ephemeral VM is discarded; do not recursively erase the product or user data to manufacture green.
 foreach($account in $accounts){$account.password.Dispose()}
}
