# Actual installed EXE only. External UI Automation; no test binary, CDP, test DLL or app flags.
param([Parameter(Mandatory=$true)][string]$ExpectedSid)
$ErrorActionPreference='Stop'
if($PSVersionTable.PSEdition -ne 'Desktop' -or ![Environment]::Is64BitProcess){throw 'Expected Windows PowerShell x64 native profile'}
# The parent CI launcher supplies a fresh native profile, not the runner environment.
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if($identity.User.Value -cne $ExpectedSid -or ([Security.Principal.WindowsPrincipal]::new($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Not the expected standard token'}
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$app=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
$receipt=Get-Content -LiteralPath (Join-Path $root 'product-composition.json') -Raw|ConvertFrom-Json
if((Get-FileHash -LiteralPath $app).Hash.ToLowerInvariant() -cne $receipt.identity_exe_sha256){throw 'Installed application SHA differs'}
. (Join-Path $PSScriptRoot 'prove_zeus_uia.ps1')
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
 $target=Wait-AS01 {
  $windows=[System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,[System.Windows.Automation.Condition]::TrueCondition)
  foreach($w in $windows){
   if($w.Current.ProcessId -eq $process.Id -and $w.Current.Name -eq 'ZEUVORYX — Confirmar limpeza'){
    $names=if($answer -eq 'no'){@('No','Não')}else{@('Yes','Sim')}
    Find-AS01Control $w '' $names ([System.Windows.Automation.ControlType]::Button)
   }
  }
 } 15 "native cleanup consent $answer"
 Invoke-AS01Control $target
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
$process=Start-Process -FilePath $app -WorkingDirectory $root -PassThru
try{
 $pr=Get-CimInstance Win32_Process -Filter "ProcessId=$($process.Id)"
 if(!$pr -or $pr.ExecutablePath -ine $app){throw 'Unexpected application process'}
 $owned[$process.Id]=@{created=$pr.CreationDate;name=$pr.Name;path=$app}
 $w=Wait-AS01 {Get-ProductWindow} 45 'installed product window'
 $buttonType=[System.Windows.Automation.ControlType]::Button
 $intro=Find-AS01Control $w '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
 if($intro){Invoke-AS01Control $intro}
 $null=Sample-Own
 Invoke-Button $w '' @('Ferramentas','Tools','Herramientas')
 Invoke-Button $w 'previewCleanup' @('Examinar temporários')
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 Native-Consent 'no'
 $null=Wait-AS01 {if((Read-AS01Text $w) -match 'Limpeza cancelada|Cleanup cancelled|Limpieza cancelada'){$true}} 15 'native denial reflected in product'
 foreach($file in @($old,$recent,$locked,$replace)){if(!(Test-Path -LiteralPath $file -PathType Leaf)){throw 'Deletion without consent'}}
 $refusals=Read-Refusals
 if(@($refusals|Where-Object {$_.path -ieq $old -and $_.reason -eq 'consent_not_granted_or_expired' -and $_.phase -eq 'consent' -and $_.time}).Count -ne 1){throw 'No individual native denial receipt'}
 Write-Host 'PA25_PRODUCT_NATIVE_CONSENT_DENIED_AND_LOGGED'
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
 $finished=Wait-AS01 {
   $events=@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID -and $_.Kind -eq 'scan_finished'})
   if($events.Count -eq 1){$events[0]}elseif($events.Count -gt 1){throw 'Duplicate finish receipt'}
 } 180 'same scan completion receipt'
 $relevant=@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID})
 $saved=Read-Authenticated (Join-Path $auditDir ("report-"+$started.ScanID+".json"))
 if(@($relevant|Where-Object {$_.Kind -eq 'scan_started'}).Count -ne 1 -or $relevant.Count -ne 2 -or $finished.Cancelled -or $saved.scan_id -cne $started.ScanID -or $finished.Files -lt 1024){throw 'Scan receipt continuity not established'}
 Write-Host "PA25_PRODUCT_RECOVERY_RECEIPTS_PASS id=$($started.ScanID) files=$($finished.Files) bytes=$($finished.Bytes)"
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
}finally{
 $lock.Dispose()
 # No forced kill on failure is treated as success.
 $process.Dispose()
}
