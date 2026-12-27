# Actual installed EXE only. External UI Automation; no test binary, CDP, test DLL or app flags.
param([Parameter(Mandatory=$true)][string]$ExpectedSid,[switch]$ConsentOnly)
$ErrorActionPreference='Stop'
if($PSVersionTable.PSEdition -ne 'Desktop' -or ![Environment]::Is64BitProcess){throw 'Expected Windows PowerShell x64 native profile'}
# The parent CI launcher supplies a fresh native profile, not the runner environment.
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if($identity.User.Value -cne $ExpectedSid -or ([Security.Principal.WindowsPrincipal]::new($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Not the expected standard token'}
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$app=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
$receipt=Get-Content -LiteralPath (Join-Path $root 'product-composition.json') -Raw|ConvertFrom-Json
$installedSha=(Get-FileHash -LiteralPath $app).Hash.ToLowerInvariant()
if($installedSha -cne $receipt.identity_exe_sha256){throw 'Installed application SHA differs'}
Write-Host 'PA25_PRODUCT_INSTALLED_EXE_SHA256'
Write-Host $installedSha
$approvedQProbe=Join-Path $PSScriptRoot 'prove_zeus_uia.ps1'
$approvedQProbeHash=(Get-FileHash -LiteralPath $approvedQProbe -Algorithm SHA256).Hash.ToLowerInvariant()
if($approvedQProbeHash -cne 'aa51e5d09355e85bcc48b0eb0ab8db2430f875b90e4efce57b56932a235f4670'){throw 'Approved quarantine probe SHA-256 mismatch'}
Write-Host "PA25_PRODUCT_APPROVED_QUARANTINE_PROBE_SHA256=$approvedQProbeHash"
. $approvedQProbe
$profile=[Environment]::GetFolderPath('UserProfile')
$local=[Environment]::GetFolderPath('LocalApplicationData')
$roaming=[Environment]::GetFolderPath('ApplicationData')
$documents=[Environment]::GetFolderPath('MyDocuments')
$temp=Join-Path $local 'Temp'
$auditDir=Join-Path $roaming 'ZEUVORYX\lab305-audit'
$logDir=Join-Path $local 'ZEUVORYX\CleanupAudit'
$qdir=Join-Path $roaming 'ZEUVORYX\quarantine'
if((Test-Path -LiteralPath $auditDir) -or (Test-Path -LiteralPath $logDir)){throw 'Require fresh user profile'}
foreach($dir in @($temp,$documents,$qdir,(Join-Path $local 'ZEUVORYX'))){[IO.Directory]::CreateDirectory($dir)|Out-Null}
$tag='pa25-'+[Guid]::NewGuid().ToString('N')
$old=Join-Path $temp ($tag+'-old.tmp')
$recent=Join-Path $temp ($tag+'-recent.tmp')
$locked=Join-Path $temp ($tag+'-locked.tmp')
$replace=Join-Path $temp ($tag+'-replace.tmp')
$protected=@((Join-Path $documents ($tag+'.tmp')),(Join-Path $qdir ($tag+'.tmp')),(Join-Path (Join-Path $local 'ZEUVORYX') ($tag+'.tmp')))
foreach($file in @($old,$recent,$locked,$replace)+$protected){[IO.File]::WriteAllText($file,$tag);if($file -ne $recent){[IO.File]::SetLastWriteTimeUtc($file,[DateTime]::UtcNow.AddDays(-10))}}
$protectedHashes=@{};foreach($f in $protected){$protectedHashes[$f]=(Get-FileHash -LiteralPath $f).Hash}
$lock=[IO.File]::Open($locked,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::None)
$owned=@{};$samples=[Collections.Generic.List[object]]::new()
function Sample-Own {
 $rows=@(Get-CimInstance Win32_Process)
 do{$n=$owned.Count;foreach($r in $rows){
  $parentId=[int]$r.ParentProcessId;$id=[int]$r.ProcessId
  if($owned.ContainsKey($parentId) -and $r.CreationDate -ge $owned[$parentId].created -and !$owned.ContainsKey($id)){
   $owned[$id]=@{created=$r.CreationDate;name=$r.Name;path=$r.ExecutablePath}
  }
 }}while($owned.Count -ne $n)
 $out=@(foreach($r in $rows){$id=[int]$r.ProcessId;if($owned.ContainsKey($id) -and $r.CreationDate -eq $owned[$id].created){
  $p=Get-Process -Id $id -ErrorAction SilentlyContinue
  if($p){[pscustomobject]@{pid=$id;parent=$r.ParentProcessId;name=$r.Name;path=$r.ExecutablePath;created=$r.CreationDate;handles=$p.HandleCount;working_set=$p.WorkingSet64;private_bytes=$p.PrivateMemorySize64;cpu_seconds=$p.CPU}}
 }})
 foreach($v in $out){$samples.Add($v)}
 return $out
}
function Get-ProductWindow {
 $process.Refresh()
 if($process.HasExited){throw 'Product exited before proof'}
 if($process.MainWindowHandle -ne 0 -and $process.MainWindowTitle.StartsWith('ZEUVORYX | 3.0.27 LAB')){[System.Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)}
}
function Invoke-Button($w,[string]$id,[string[]]$names){Invoke-AS01Target $w $id $names}
function Native-Consent([string]$answer) {
 Invoke-AS01NativeConsent $process $consentOwner $answer
}
function Read-Refusals {
 @(Get-ChildItem -LiteralPath $logDir -Filter 'cleanup-refusals-*.jsonl' -File|ForEach-Object {Get-Content -LiteralPath $_.FullName}|Where-Object {$_}|ForEach-Object {$_|ConvertFrom-Json})
}
function Read-Authenticated($name) {
 # Match the raw Go JSON data exactly; never emit the key or contents to CI.
 $raw=[IO.File]::ReadAllText($name)
 if($raw -cnotmatch '^\{"Data":(.*),"MAC":"([0-9a-f]{64})"\}$'){throw 'Unexpected audit envelope'}
 $data=$Matches[1];$mac=$Matches[2]
 $key=[IO.File]::ReadAllBytes((Join-Path $auditDir 'key.bin'))
 $h=[Security.Cryptography.HMACSHA256]::new($key)
 try{$actual=[BitConverter]::ToString($h.ComputeHash([Text.Encoding]::UTF8.GetBytes($data))).Replace('-','').ToLowerInvariant()}finally{$h.Dispose();[Array]::Clear($key,0,$key.Length)}
 if($actual -cne $mac){throw 'Audit MAC mismatch'}
 return ($data|ConvertFrom-Json)
}
function Read-Events {
 if(Test-Path -LiteralPath $auditDir){@(Get-ChildItem -LiteralPath $auditDir -Filter 'event-*.json' -File|ForEach-Object {Read-Authenticated $_.FullName})}
}
if(!$ConsentOnly){
# Native CLI of the same installed application: exact 100 ordinary files/bytes and 3 benign IOC matches.
$cliDir=Join-Path $temp ($tag+'-cli')
[IO.Directory]::CreateDirectory($cliDir)|Out-Null
$cliBytes=0;$cliIOC=@()
for($i=0;$i -lt 100;$i++){
 $path=Join-Path $cliDir ('{0:D3}.txt' -f $i)
 [IO.File]::WriteAllText($path,('PA25 benign controlled file '+$tag+' '+$i))
 $cliBytes+=(Get-Item -LiteralPath $path).Length
 if($i -lt 3){$cliIOC+=((Get-FileHash -LiteralPath $path).Hash.ToLowerInvariant()+' PA25 benign test')}
}
$iocFile=Join-Path $temp ($tag+'-ioc.txt')
$cliIOC|Set-Content -LiteralPath $iocFile -Encoding ascii
# Native diagnostics are not PowerShell errors. Capture both streams separately under the same standard token.
$cliStdout=Join-Path $temp ($tag+'-cli.stdout.json')
$cliStderr=Join-Path $temp ($tag+'-cli.stderr.log')
$cliArgs=@('-scan',('"'+$cliDir+'"'),'-ioc',('"'+$iocFile+'"'))
$cliProcess=Start-Process -FilePath $app -ArgumentList $cliArgs -NoNewWindow -RedirectStandardOutput $cliStdout -RedirectStandardError $cliStderr -Wait -PassThru
try{$cliExit=$cliProcess.ExitCode}finally{$cliProcess.Dispose()}
$cliOut=Get-Content -LiteralPath $cliStdout -Raw -Encoding UTF8
$cliErr=Get-Content -LiteralPath $cliStderr -Raw -Encoding UTF8
Write-Host 'PA25_PRODUCT_CLI_STDERR_BEGIN'
Write-Host $cliErr
Write-Host 'PA25_PRODUCT_CLI_STDERR_END'
Write-Host 'PA25_PRODUCT_CLI_STDOUT_BEGIN'
Write-Host $cliOut
Write-Host 'PA25_PRODUCT_CLI_STDOUT_END'
Write-Host "PA25_PRODUCT_CLI_EXIT_CODE=$cliExit"
if($null -eq $cliExit -or $cliExit -ne 0){throw "Installed CLI process exit failure: $cliExit"}
if([string]::IsNullOrWhiteSpace($cliOut) -or !$cliOut.TrimStart().StartsWith('{')){throw 'Installed CLI stdout is not a JSON object'}
$report=ConvertFrom-Json -InputObject $cliOut -ErrorAction Stop
if($null -eq $report -or $report -is [array] -or $report.cancelled -isnot [bool]){throw 'Installed CLI invalid JSON report shape'}
foreach($field in @('files','bytes','skipped','error_count','ioc_matches')){
 if($report.$field -isnot [int] -and $report.$field -isnot [long]){throw "Installed CLI missing or invalid integer $field"}
}
if($report.files -ne 100 -or $report.bytes -ne $cliBytes -or $report.cancelled -or $report.skipped -ne 0 -or $report.error_count -ne 0 -or $report.ioc_matches -ne 3 -or @($report.findings|Where-Object {$_.evidence -eq 'ioc_match'}).Count -ne 3){throw 'Installed CLI exact count/byte/IOC regression failed'}
Write-Host "PA25_PRODUCT_CLI_100_FILES_3_IOC_PASS bytes=$cliBytes"
}
$process=Start-Process -FilePath $app -WorkingDirectory $root -PassThru
try{
 $pr=Get-CimInstance Win32_Process -Filter "ProcessId=$($process.Id)"
 if(!$pr -or $pr.ExecutablePath -ine $app){throw 'Unexpected application process'}
 $owned[$process.Id]=@{created=$pr.CreationDate;name=$pr.Name;path=$app}
 $w=Wait-AS01 {Get-ProductWindow} 45 'installed product window'
 $consentOwner=[long]$w.Current.NativeWindowHandle
 if($consentOwner -eq 0){throw 'Installed main window has no HWND'}
 $buttonType=[System.Windows.Automation.ControlType]::Button
 $intro=Find-AS01Control $w '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
 if($intro){Invoke-AS01Control $intro}
 $null=Sample-Own
 Invoke-Button $w '' @('Ferramentas','Tools','Herramientas')
 Invoke-Button $w 'previewCleanup' @('Examinar temporários')
 $hashLock=[Security.Cryptography.SHA256]::Create()
 try{$lock.Position=0;$lockedBefore=[BitConverter]::ToString($hashLock.ComputeHash($lock));$lock.Position=0}finally{$hashLock.Dispose()}
 $beforeDenial=@{};foreach($file in @($old,$recent,$locked,$replace)+$protected){
  # The locked fixture cannot be read while its exclusive handle is held.
  if($file -ne $locked){$beforeDenial[$file]=(Get-FileHash -LiteralPath $file).Hash}
 }
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 Native-Consent 'no'
 $null=Wait-AS01 {if((Read-AS01Text $w) -match 'Limpeza cancelada|Cleanup cancelled|Limpieza cancelada'){$true}} 15 'native denial reflected in product'
 foreach($file in @($old,$recent,$locked,$replace)+$protected){
  if(!(Test-Path -LiteralPath $file -PathType Leaf)){throw 'Deletion without consent'}
  if($file -ne $locked -and (Get-FileHash -LiteralPath $file).Hash -cne $beforeDenial[$file]){throw 'File changed without consent'}
 }
 $hashLock=[Security.Cryptography.SHA256]::Create()
 try{$lock.Position=0;$lockedAfter=[BitConverter]::ToString($hashLock.ComputeHash($lock));$lock.Position=0}finally{$hashLock.Dispose()}
 if($lockedAfter -cne $lockedBefore){throw 'Locked file changed without consent'}
 $refusals=Read-Refusals
 if(@($refusals|Where-Object {$_.path -ieq $old -and $_.reason -eq 'consent_not_granted_or_expired' -and $_.phase -eq 'consent' -and $_.time}).Count -ne 1){throw 'No individual native denial receipt'}
 Write-Host 'PA25_PRODUCT_NATIVE_CONSENT_DENIED_AND_LOGGED'
 if($ConsentOnly){
  Write-Host 'PA25_CONSENT_ONLY_PASS controlled_files_preserved=true;no_positive_consent=true;matrix_executed=false'
  return
 }
 Invoke-Button $w 'previewCleanup' @('Examinar temporários')
 # Swap one eligible file only after preview is displayed; junction targets real Documents.
 $null=Wait-AS01 {Find-AS01Control $w 'yes' @('Confirmar','Confirm') $buttonType} 15 'second cleanup preview'
 [IO.File]::Delete($replace)
 New-Item -ItemType Junction -Path $replace -Target $documents|Out-Null
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 Native-Consent 'yes'
 $null=Wait-AS01 {if(!(Test-Path -LiteralPath $old) -and (Read-AS01Text $w) -match 'removidos|removed|eliminados'){$true}} 30 'consented cleanup'
 if(!(Test-Path -LiteralPath $recent) -or !(Test-Path -LiteralPath $locked) -or !(Test-Path -LiteralPath $replace)){throw 'Unsafe cleanup'}
 foreach($file in $protected){if((Get-FileHash -LiteralPath $file).Hash -cne $protectedHashes[$file]){throw 'Protected actual directory sentinel changed'}}
 $refusals=Read-Refusals
 foreach($file in @($locked,$replace)){if(!@($refusals|Where-Object {$_.path -ieq $file -and $_.reason -and $_.time}).Count){throw 'Missing installed individual refusal'}}
 $acl=[IO.Directory]::GetAccessControl($logDir)
 if($acl.GetOwner([Security.Principal.SecurityIdentifier]).Value -cne $ExpectedSid){throw 'Cleanup log wrong owner'}
 foreach($rule in $acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])){
  if($rule.AccessControlType -eq 'Allow' -and $rule.IdentityReference.Value -notin @($ExpectedSid,'S-1-5-18','S-1-5-32-544') -and ([int64]$rule.FileSystemRights -band 1)){throw 'Unexpected log read principal'}
 }
 Write-Host 'PA25_PRODUCT_CLEANUP_CONSENT_PROTECTED_DIRECTORIES_TOCTOU_LOG_OWNER_PASS'
 # Exercise actual quick scan; controlled files in its real Downloads scope.
 $downloads=Join-Path $profile 'Downloads'
 $scanRoot=Join-Path $downloads $tag;[IO.Directory]::CreateDirectory($scanRoot)|Out-Null
 $bytes=New-Object byte[] (1MB)
 for($i=0;$i -lt 1024;$i++){[IO.File]::WriteAllBytes((Join-Path $scanRoot ('{0:D5}.bin' -f $i)),$bytes)}
 $quarantineTarget=Join-Path $scanRoot ($tag+'-benign-ioc.txt')
 [IO.File]::WriteAllText($quarantineTarget,'ZEUVORYX benign UI quarantine '+$tag)
 # Bind the approved helper to the already-running cumulative matrix session.
 $script:AS01QContext=@{expectedSid=$ExpectedSid;stage='seed_and_scan';failureCaptured=$false;root=$w;target=$null;rowNames=$null;rowSelection=$null;pid=$process.Id;finishClock=$null}
 $ctx=$script:AS01QContext
 $targetHash=(Get-FileHash -LiteralPath $quarantineTarget -Algorithm SHA256).Hash.ToLowerInvariant()
 $ctx['target']=$quarantineTarget;$ctx['targetHash']=$targetHash;$ctx['qdir']=$qdir
 Write-AS01QRecord 'PA25_Q_HASH_BEFORE' ([ordered]@{path=$quarantineTarget;sha256=$targetHash})
 $ctx['stage']='seed_and_scan'
 Write-AS01QSession
 Invoke-Button $w '' @('Inteligência de ameaças','Threat intelligence','Inteligencia de amenazas')
 Set-AS01Value $w 'intelList' @() ($targetHash+' PA25 benign quarantine fixture')
 Invoke-Button $w 'intelImport' @()
 $null=Wait-AS01 {if((Read-AS01Text $w) -match 'Indicadores novos: 1'){$true}} 15 'actual local IOC import'
 Invoke-Button $w '' @('Visão geral','Overview','Vista general')
 $baseline=@(Read-Events)
 Invoke-Button $w 'quick' @('Varredura rápida','Quick scan','Análisis rápido')
 $started=Wait-AS01 {
  $matches=@(Read-Events|Where-Object {$_.Kind -eq 'scan_started' -and $_.ID -notin $baseline.ID})
  if($matches.Count -eq 1){$matches[0]}
 } 15 'new scan start receipt'
 if(@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID -and $_.Kind -eq 'scan_finished'}).Count){throw 'Scan already finished before fault'}
 $snapshot=@(Sample-Own)
 $browser=@($snapshot|Where-Object {$_.name -ieq 'msedgewebview2.exe' -and $_.parent -eq $process.Id})
 if($browser.Count -ne 1){throw 'No unique own WebView2 browser'}
 $row=Get-CimInstance Win32_Process -Filter "ProcessId=$($browser[0].pid)"
 if(!$row -or $row.CreationDate -ne $browser[0].created -or $row.ParentProcessId -ne $process.Id -or !$row.CommandLine -or $row.CommandLine -match '(?i)--type='){throw 'Browser identity changed or ambiguous'}
 $bp=Get-Process -Id $row.ProcessId
 $bp.Kill();if(!$bp.WaitForExit(5000)){throw 'Owned browser did not exit'}
 $recovered=Wait-AS01 {
  $n=Get-ProductWindow
  $new=@(Sample-Own|Where-Object {$_.name -ieq 'msedgewebview2.exe' -and $_.parent -eq $process.Id -and $_.pid -ne $row.ProcessId})
  if($n -and $new.Count -eq 1 -and (Find-AS01Control $n 'quick' @() $buttonType)){$n}
 } 30 'actual replacement browser and UI'
 $w=$recovered
 $ctx['root']=$w
 $finished=Wait-AS01 {
   $events=@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID -and $_.Kind -eq 'scan_finished'})
   if($events.Count -eq 1){$events[0]}elseif($events.Count -gt 1){throw 'Duplicate finish receipt'}
 } 180 'same scan completion receipt'
 $ctx['finishClock']=[Diagnostics.Stopwatch]::StartNew()
 $relevant=@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID})
 $saved=Read-Authenticated (Join-Path $auditDir ("report-"+$started.ScanID+".json"))
 if(@($relevant|Where-Object {$_.Kind -eq 'scan_started'}).Count -ne 1 -or $relevant.Count -ne 2 -or $finished.Cancelled -or $saved.scan_id -cne $started.ScanID -or $finished.Files -lt 1024){throw 'Scan receipt continuity not established'}
 Write-Host "PA25_PRODUCT_RECOVERY_RECEIPTS_PASS id=$($started.ScanID) files=$($finished.Files) bytes=$($finished.Bytes)"
 $ctx['recoveryReceipt']=[ordered]@{scan_id=$started.ScanID;finished_files=$finished.Files;finished_bytes=$finished.Bytes;cancelled=$finished.Cancelled;at_utc=[DateTime]::UtcNow.ToString('o');old_browser_pid=$row.ProcessId}
 # The actual alert and quarantine UI must operate on precisely the unique benign file.
 if(@($saved.findings|Where-Object {$_.path -ieq $quarantineTarget -and $_.evidence -eq 'ioc_match' -and $_.quarantine_eligible}).Count -ne 1){throw 'Expected benign IOC finding absent'}
 $ctx['stage']='open_alerts'
 Invoke-Button $w '' @('Alertas','Alerts','Alertas')
 $ctx['stage']='select_isolate';$ctx['rowNames']=@('Isolar arquivo','Isolate file','Aislar archivo')
 Invoke-AS01QReadyRowAction $w $quarantineTarget $ctx.rowNames 'invoke_isolate'
 $ctx['stage']='confirm_isolate';$ctx['rowNames']=$null
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 $ctx['stage']='verify_isolate'
 $null=Wait-AS01 {if(!(Test-Path -LiteralPath $quarantineTarget)){$true}} 20 'actual quarantine move'
 $meta=@(Get-ChildItem -LiteralPath $qdir -File -Filter '*.json'|ForEach-Object {Get-Content -LiteralPath $_.FullName -Raw|ConvertFrom-Json}|Where-Object {$_.original -ieq $quarantineTarget})
 if($meta.Count -ne 1 -or $meta[0].sha256 -cne $targetHash){throw 'Quarantine metadata identity mismatch'}
 $binary=Join-Path $qdir ($meta[0].id+'.bin')
 $metadataPath=Join-Path $qdir ($meta[0].id+'.json')
 $quarantineHash=(Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
 $originalResidual=Test-Path -LiteralPath $quarantineTarget -PathType Leaf
 Write-AS01QRecord 'PA25_Q_HASH_DURING' ([ordered]@{original=$quarantineTarget;original_exists=$originalResidual;item_id=$meta[0].id;metadata_sha256=$meta[0].sha256;blob_sha256=$quarantineHash})
 if($quarantineHash -cne $targetHash -or $originalResidual){throw 'Quarantine bytes or original absence differ'}
 Write-Host 'PA25_Q_ISOLATION_BYTES_CONFIRMED'
 $ctx['stage']='open_quarantine'
 Invoke-Button $w '' @('Quarentena','Quarantine','Cuarentena')
 $ctx['stage']='select_restore';$ctx['rowNames']=@('Restaurar','Restore')
 Invoke-AS01QReadyRowAction $w $quarantineTarget $ctx.rowNames 'invoke_restore'
 $ctx['stage']='confirm_restore';$ctx['rowNames']=$null
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 $ctx['stage']='verify_restore'
 $null=Wait-AS01 {if((Test-Path -LiteralPath $quarantineTarget -PathType Leaf) -and !(Test-Path -LiteralPath $binary) -and !(Test-Path -LiteralPath $metadataPath)){$true}} 20 'actual quarantine restore and removal of blob and metadata'
 $restoredHash=(Get-FileHash -LiteralPath $quarantineTarget -Algorithm SHA256).Hash.ToLowerInvariant()
 $blobResidual=Test-Path -LiteralPath $binary
 $metadataResidual=Test-Path -LiteralPath $metadataPath
 Write-AS01QRecord 'PA25_Q_HASH_AFTER' ([ordered]@{path=$quarantineTarget;sha256=$restoredHash;blob_exists=$blobResidual;metadata_exists=$metadataResidual})
 if($restoredHash -cne $targetHash -or $blobResidual -or $metadataResidual){throw 'Restored bytes or residual quarantine state differ'}
 $ctx['stage']='roundtrip_completed'
 Write-AS01QRecord 'PA25_Q_RECOVERY_RECEIPT' $ctx.recoveryReceipt
 Write-AS01QFileState
 Write-Host 'PA25_PRODUCT_QUARANTINE_ROUNDTRIP_PASS'
 Invoke-Button $w '' @('Visão geral','Overview','Vista general')
 $previous=@(Read-Events)
 Invoke-Button $w 'quick' @('Varredura rápida','Quick scan','Análisis rápido')
 $second=Wait-AS01 {
  $v=@(Read-Events|Where-Object {$_.Kind -eq 'scan_started' -and $_.ID -notin $previous.ID})
  if($v.Count -eq 1){$v[0]}
 } 15 'second actual scan'
 $cancel=Wait-AS01 {
  $control=Find-AS01Control $w 'stop' @('Cancelar','Cancel') $buttonType
  if($control -and $control.Current.IsEnabled){$control}
 } 15 'actual cancel enabled'
 if(@(Read-Events|Where-Object {$_.ScanID -eq $second.ScanID -and $_.Kind -eq 'scan_finished'}).Count){throw 'Second scan already finished'}
 $timer=[Diagnostics.Stopwatch]::StartNew()
 Invoke-AS01Control $cancel
 $done=$null
 while($timer.ElapsedMilliseconds -le 2000){
  $v=@(Read-Events|Where-Object {$_.ScanID -eq $second.ScanID -and $_.Kind -eq 'scan_finished'})
  if($v.Count -eq 1){$done=$v[0];break}
  Start-Sleep -Milliseconds 20
 }
 if(!$done -or !$done.Cancelled -or $timer.ElapsedMilliseconds -gt 2000){throw 'Installed actual cancellation <=2s not established'}
 Write-Host "PA25_PRODUCT_CANCEL_ACTUAL_PASS milliseconds=$($timer.ElapsedMilliseconds)"
 # Real installed Zeus UI. Its process must be measured, not inferred from a test bridge.
 Confirm-AS01InstalledConversation $process.MainWindowHandle
 $runtime=@(Sample-Own|Where-Object {$_.name -ieq 'llama-server.exe' -and $_.path -and $_.path.StartsWith($root+'\ZeusRuntime\',[StringComparison]::OrdinalIgnoreCase)})
 if(!$runtime.Count -or @($runtime|Where-Object {$_.handles -le 0 -or $_.working_set -le 0}).Count){throw 'No measured installed llama-server'}
 Write-Host ('PA25_PRODUCT_RUNTIME_RESOURCES '+($runtime|ConvertTo-Json -Compress -Depth 4))
 $null=Sample-Own
 if(!$process.CloseMainWindow()){throw 'Voluntary close not accepted'}
 if(!$process.WaitForExit(30000) -or $process.ExitCode -ne 0){throw 'Product normal close failed'}
 $null=Wait-AS01 {if(@(Sample-Own).Count -eq 0){$true}} 30 'zero observed own processes'
 Write-Host ('PA25_PRODUCT_HANDLE_SAMPLES '+($samples|ConvertTo-Json -Compress -Depth 4))
 Write-Host 'PA25_PRODUCT_ZERO_OBSERVED_OWN_PROCESSES_PASS'
}catch{
 if('ZvxNativeConsent' -as [type]){Write-AS01NativeConsentDump ([uint32]$process.Id)}
 throw
}finally{
 $lock.Dispose()
 # No forced kill on failure is treated as success.
 $process.Dispose()
}
