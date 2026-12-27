# Actual installed EXE only. External UI Automation; no test binary, CDP, test DLL or app flags.
param([Parameter(Mandatory=$true)][string]$ExpectedSid,[switch]$ConsentOnly,[switch]$ZeusMeasurementOnly)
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

# Shared real installed runtime measurement; isolated entry or existing cumulative app.
function Invoke-PA25ZeusMeasurementOnly([Diagnostics.Process]$ExistingProcess) {
 Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class ZvxMeasureNative {
 [DllImport("kernel32.dll",SetLastError=true)] static extern IntPtr OpenProcess(uint access,bool inherit,uint pid);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool CloseHandle(IntPtr h);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool IsWow64Process2(IntPtr h,out ushort process,out ushort native);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool IsProcessInJob(IntPtr h,IntPtr job,out bool result);
 static IntPtr Open(uint pid) {
  IntPtr h=OpenProcess(0x1000,false,pid);
  if(h==IntPtr.Zero) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
  return h;
 }
 public static string Architecture(uint pid) {
  IntPtr h=Open(pid);
  try { ushort p,n; if(!IsWow64Process2(h,out p,out n)) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error()); return String.Format("process_machine=0x{0:X4};native_machine=0x{1:X4}",p,n); }
  finally { CloseHandle(h); }
 }
 public static bool JobMembership(uint pid) {
  IntPtr h=Open(pid);
  try { bool b; if(!IsProcessInJob(h,IntPtr.Zero,out b)) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error()); return b; }
  finally { CloseHandle(h); }
 }
}
'@
 $clock=[Diagnostics.Stopwatch]::StartNew()
 $state=[hashtable]::Synchronized(@{stop=$false;phase='before_conversation';completed=0;fatal=$null;seen_during=0;seen_qualified_during=0;qualified_snapshots=0;post_absent=0;post_present=0;peak_working_set=0L;max_handles=0})
 $queue=[Collections.Concurrent.ConcurrentQueue[string]]::new()
 function Drain-Measurement {
  $line=$null
  while($queue.TryDequeue([ref]$line)){Write-Host $line; $line=$null}
 }
 function Mark-Measurement([string]$phase) {
  $state.phase=$phase
  Write-Host ('PA25_ZEUS_TIMING '+([ordered]@{phase=$phase;elapsed_ms=$clock.ElapsedMilliseconds;utc=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json -Compress))
  Drain-Measurement
  if($state.fatal){throw "Sampler failed: $($state.fatal)"}
 }
 Write-Host ('PA25_ZEUS_SESSION '+([ordered]@{sid=$ExpectedSid;admin=$false;session_id=(Get-Process -Id $PID).SessionId;probe_pid=$PID;ps_version=$PSVersionTable.PSVersion.ToString();ps_edition=$PSVersionTable.PSEdition;is_64bit_process=[Environment]::Is64BitProcess;is_64bit_os=[Environment]::Is64BitOperatingSystem;architecture=[ZvxMeasureNative]::Architecture([uint32]$PID)}|ConvertTo-Json -Compress))
 $launchHere=$null -eq $ExistingProcess
 $installRoot=Split-Path -Parent $app
 $process=if($launchHere){Start-Process -FilePath $app -WorkingDirectory $installRoot -PassThru}else{$ExistingProcess}
 $procId=$process.Id
 $sampler=[PowerShell]::Create()
 $async=$null
 try {
  $null=$sampler.AddScript({
   param($state,$queue,$clock,$productId,$installRoot)
   $ErrorActionPreference='Stop'
   function Observe([scriptblock]$Read) {
    try {
     $v=& $Read
     if($null -eq $v){return @{state='null';value=$null}}
     if(($v -is [ValueType]) -and $v -isnot [bool] -and $v -eq 0){return @{state='zero';value=$v}}
     return @{state='ok';value=$v}
    } catch {return @{state='error';value=$null;error=$_.Exception.Message;type=$_.Exception.GetType().FullName;id=$_.FullyQualifiedErrorId}}
   }
   function DateValue($v){if($null -ne $v){$v.ToUniversalTime().ToString('o')}}
   try {
    while(!$state.stop){
     $start=$clock.ElapsedMilliseconds
     $phase=$state.phase
     $rows=@(Get-CimInstance -Query 'SELECT ProcessId,ParentProcessId,Name,SessionId,CreationDate,ExecutablePath FROM Win32_Process' -ErrorAction Stop)
     $byId=@{}; foreach($r in $rows){$byId[[int]$r.ProcessId]=$r}
     $candidates=@($rows|Where-Object {$_.Name -ieq 'llama-server.exe'})
     $result=@(foreach($r in $candidates){
      $chain=@();$cursor=$r;$visited=@{}
      while($null -ne $cursor){
       $id=[int]$cursor.ProcessId
       if($visited.ContainsKey($id)){ $chain+=@{state='cycle';pid=$id};break }
       $visited[$id]=$true
       $chain+=@{state='observed';pid=$id;parent_pid=$cursor.ParentProcessId;name=$cursor.Name;created=(DateValue $cursor.CreationDate);session_id=$cursor.SessionId;path=$cursor.ExecutablePath}
       $parent=[int]$cursor.ParentProcessId
       if($parent -eq 0){break}
       if(!$byId.ContainsKey($parent)){ $chain+=@{state='parent_not_in_snapshot';pid=$parent};break }
       $next=$byId[$parent]
       if($next.CreationDate -and $cursor.CreationDate -and $next.CreationDate -gt $cursor.CreationDate){$chain+=@{state='parent_pid_reused';pid=$parent};break}
       $cursor=$next
      }
      $p=$null
      $get=Observe {Get-Process -Id ([int]$r.ProcessId) -ErrorAction Stop}
      if($get.state -eq 'ok'){$p=$get.value;$get.value=$true}
      $refresh=if($p){Observe {$p.Refresh();$true}}else{@{state='not_collected';reason='Get-Process failed'}}
      $fields=[ordered]@{}
      foreach($name in @('HandleCount','WorkingSet64','PrivateMemorySize64','CPU','Path','MainModule','SessionId','StartTime','HasExited')){
       if(!$p -or $refresh.state -ne 'ok'){$fields[$name]=@{state='not_collected';reason='Refresh or process lookup failed'};continue}
       $fields[$name]=Observe {
        if($name -eq 'MainModule'){$m=$p.MainModule;if($m){$m.FileName}}
        elseif($name -eq 'StartTime'){DateValue $p.StartTime}
        else{$p.$name}
       }
      }
      $arch=Observe {[ZvxMeasureNative]::Architecture([uint32]$r.ProcessId)}
      $job=Observe {[ZvxMeasureNative]::JobMembership([uint32]$r.ProcessId)}
      $path=Observe {$r.ExecutablePath}
      $identity=if($fields.StartTime.state -eq 'ok' -and $r.CreationDate){
       if([Math]::Abs(([DateTime]::Parse($fields.StartTime.value).ToUniversalTime()-$r.CreationDate.ToUniversalTime()).TotalSeconds) -le 1){'start_time_matches'}else{'start_time_differs'}
      }else{'not_verified'}
      $owned=@($chain|Where-Object {$_.state -eq 'observed' -and $_.pid -eq $productId}).Count -gt 0
      $qual=$owned -and ([int]$r.ParentProcessId -eq $productId) -and $identity -eq 'start_time_matches' -and $path.state -eq 'ok' -and $path.value.StartsWith(($installRoot+'\ZeusRuntime\'),[StringComparison]::OrdinalIgnoreCase) -and $fields.HandleCount.state -eq 'ok' -and $fields.HandleCount.value -gt 0 -and $fields.WorkingSet64.state -eq 'ok' -and $fields.WorkingSet64.value -gt 0 -and $fields.HasExited.state -eq 'ok' -and $fields.HasExited.value -eq $false
      if($phase -eq 'generation_in_flight'){
       $state.seen_during++
       if($qual){
        $state.seen_qualified_during++
        $state.peak_working_set=[Math]::Max([long]$state.peak_working_set,[long]$fields.WorkingSet64.value)
        $state.max_handles=[Math]::Max([int]$state.max_handles,[int]$fields.HandleCount.value)
       }
      }
      if($p){$p.Dispose()}
      [ordered]@{name=$r.Name;pid=$r.ProcessId;parent_pid=$r.ParentProcessId;session_id=$r.SessionId;created=(DateValue $r.CreationDate);cim_path=$path;parent_chain=$chain;owned_chain=$owned;get_process=$get;refresh=$refresh;properties=$fields;identity=$identity;architecture=$arch;any_job=$job;qualified=$qual}
     })
     if($phase -eq 'generation_in_flight' -and @($result|Where-Object {$_.qualified}).Count){$state.qualified_snapshots++}
     if($phase -eq 'after_generation_response'){
      if(!$candidates.Count){$state.post_absent++}else{$state.post_present++}
     }
     $mem=Observe {$m=[ZvxAS01Memory]::Read();@{total=$m.Total;available=$m.Available;load=$m.Load}}
     $queue.Enqueue('PA25_ZEUS_SAMPLE '+([ordered]@{phase=$phase;start_ms=$start;end_ms=$clock.ElapsedMilliseconds;utc=[DateTime]::UtcNow.ToString('o');enumeration='complete';candidate_count=$candidates.Count;absence_confirmed=(!$candidates.Count);memory=$mem;candidates=$result}|ConvertTo-Json -Compress -Depth 12))
     $state.completed++
     Start-Sleep -Milliseconds 250
    }
   } catch {
    $state.fatal=$_.Exception.Message
    $queue.Enqueue('PA25_ZEUS_SAMPLER_ERROR '+([ordered]@{phase=$state.phase;elapsed_ms=$clock.ElapsedMilliseconds;error=$_.Exception.Message;id=$_.FullyQualifiedErrorId}|ConvertTo-Json -Compress))
   }
  }).AddArgument($state).AddArgument($queue).AddArgument($clock).AddArgument($procId).AddArgument($installRoot)
  $async=$sampler.BeginInvoke()
  $limit=$clock.ElapsedMilliseconds+15000
  while($state.completed -lt 1 -and !$state.fatal -and $clock.ElapsedMilliseconds -lt $limit){Start-Sleep -Milliseconds 100}
  if($state.fatal -or $state.completed -lt 1){throw 'No successful baseline process snapshot'}
  Mark-Measurement 'before_conversation'
  $w=Wait-AS01 {
   if($state.fatal){throw "Sampler failed: $($state.fatal)"}
   $process.Refresh()
   if($process.HasExited){throw 'Product exited before Zeus diagnostic'}
   if($process.MainWindowHandle -ne 0 -and $process.MainWindowTitle.StartsWith('ZEUVORYX | 3.0.27 LAB')){[System.Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)}
  } 45 'installed product window'
  Write-Host "PA25_ZEUS_APP_PID=$procId"
  # Same approved conversation routine; timestamps at request and response boundaries.
    $root = $w
    $buttonType = [System.Windows.Automation.ControlType]::Button
    $null = Wait-AS01 { Find-AS01Control $root 'zCompanionToggle' @('Conversar','Talk') $buttonType } 25 'actual Zeus toggle'
    # First-opening overlay can exist on a fresh profile. Dismiss its own explicit button only.
    $intro = Find-AS01Control $root '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
    if ($intro) { Invoke-AS01Control $intro }
    Expand-AS01Target $root 'zCompanionToggle'
    Set-AS01Value $root 'zCompanionName' @('Como devo chamar você?','What should I call you?','¿Cómo debo llamarte?') 'LAB AS01A'
    Invoke-AS01Target $root 'zCompanionUse' @('Continuar','Continue')
    $questionNames = @('Converse com Zeus','Ask about a feature','Pregunta sobre una función')
    $ask = Wait-AS01 { Find-AS01Control $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar') $buttonType } 10 'ask button'
    $language = switch ($ask.Current.Name) { 'Ask' {'en'} 'Preguntar' {'es'} 'Perguntar' {'pt'} default { throw "AS01 unexpected locale: $($ask.Current.Name)" } }
    $prompts = (@{
        pt=@('Qual é a capital do Brasil?','Escreva uma saudação curta e amigável em português.','Criação local não verificada','A geração local não está disponível agora')
        en=@('What is the capital of Brazil?','Write a short and friendly greeting in English.','Unverified local creation','Local generation is unavailable now')
        es=@('¿Cuál es la capital de Brasil?','Escribe un saludo breve y amable en español.','Creación local no verificada','La generación local no está disponible ahora')
    })[$language]
    Set-AS01Value $root 'zCompanionQuestion' $questionNames $prompts[0]
    Mark-Measurement 'fact_request'
    Invoke-AS01Target $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar')
    $fact = Wait-AS01 {
        if($state.fatal){throw "Sampler failed: $($state.fatal)"}
        $text = Read-AS01Text $root
        if ($text.Contains($prompts[0]) -and $text -match '(?i)Bras[ií]lia' -and $text.Contains('https://www.ibge.gov.br/biblioteca/visualizacao/livros/liv64824_transparencia_mapa_limite_uf.pdf')) { $text }
    } 15 'verified fact and exact source'
    Write-Host "AS01A_INSTALLED_TEXT_PASS language=$language fact=Brasilia source=IBGE"
    Mark-Measurement 'fact_response'
    $before = [ZvxAS01Memory]::Read()
    Set-AS01Value $root 'zCompanionQuestion' $questionNames $prompts[1]
    Mark-Measurement 'generation_in_flight'
    Invoke-AS01Target $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar')
    Write-Host ('PA25_ZEUS_INVOKE_RETURN_MS='+$clock.ElapsedMilliseconds)
    $creation = Wait-AS01 {
        if($state.fatal){throw "Sampler failed: $($state.fatal)"}
        $text = Read-AS01Text $root
        if (($text.Contains($prompts[2]) -and $text.Contains('unverified-local-generation')) -or $text.Contains($prompts[3])) { $text }
    } 45 'real generation or explicit resource fallback'
    Mark-Measurement 'after_generation_response'
    $after = [ZvxAS01Memory]::Read()
    $firstPolicy = Get-AS01Policy $before
    $lastPolicy = Get-AS01Policy $after
    Write-Host "AS01A_RESOURCE_OBSERVED total=$($before.Total) available_before=$($before.Available) available_after=$($after.Available) profiles=$firstPolicy,$lastPolicy"
    if ($creation.Contains($prompts[2]) -and $creation.Contains('unverified-local-generation')) {
        # Actual production UIA only: require the question and a nonempty answer after the label.
        if (!$creation.Contains($prompts[1]) -or $creation -notmatch ('(?s)' + [regex]::Escape($prompts[2]) + '[^\r\n]{0,140}\.\s+\S+')) { throw 'AS01 generated response not observed in accessibility text' }
        $excerpt = [regex]::Match($creation,('(?s)' + [regex]::Escape($prompts[2]) + '[^\r\n]{0,700}')).Value
        Write-Host ("AS01A_INSTALLED_GENERATION_PASS profiles=$firstPolicy,$lastPolicy response_accessibility=" + $excerpt)
    } elseif ($creation.Contains($prompts[3]) -and $firstPolicy -eq 'eco' -and $lastPolicy -eq 'eco') {
        # Both eligible models must be in this installer; ECO still fails closed.
        throw "ECO fallback: generation not demonstrated, profiles=$firstPolicy,$lastPolicy"
    } else { throw 'AS01 eligible or changing resources but generation not demonstrated; inspect actual runner' }
  $postDeadline=$clock.ElapsedMilliseconds+3000
  while($clock.ElapsedMilliseconds -lt $postDeadline){Drain-Measurement;if($state.fatal){throw "Sampler failed: $($state.fatal)"};Start-Sleep -Milliseconds 100}
  $state.stop=$true
  $null=$sampler.EndInvoke($async);$async=$null
  Drain-Measurement
  if($state.fatal){throw "Sampler failed: $($state.fatal)"}
  $summary=[ordered]@{snapshots=$state.completed;during_candidates=$state.seen_during;during_qualified=$state.seen_qualified_during;qualified_snapshots=$state.qualified_snapshots;post_absent=$state.post_absent;post_present=$state.post_present;peak_working_set_bytes=$state.peak_working_set;max_handles=$state.max_handles;matrix_executed=(!$launchHere)}
  Write-Host ('PA25_ZEUS_MEASUREMENT_SUMMARY '+($summary|ConvertTo-Json -Compress))
  if($state.qualified_snapshots -lt 2){throw 'Fewer than two fully qualified installed llama-server snapshots during generation'}
  if($state.post_absent -lt 2 -or $state.post_present -ne 0){throw 'Runtime absence not sustained after generation; inspect post-response snapshots'}
  Write-Host ('PA25_PRODUCT_RUNTIME_RESOURCES '+($summary|ConvertTo-Json -Compress))
  Write-Host 'PA25_ZEUS_MEASUREMENT_DIAGNOSTIC_COMPLETE'
 }finally{
  $state.stop=$true
  if($async){try{$null=$sampler.EndInvoke($async)}catch{Write-Host ('PA25_ZEUS_SAMPLER_END_ERROR '+$_.Exception.Message)}}
  Drain-Measurement
  $sampler.Dispose()
  # Never stop the model to satisfy measurement. The cumulative caller owns its app handle.
  if($launchHere){$process.Dispose()}
 }
}
if($ZeusMeasurementOnly){
 Invoke-PA25ZeusMeasurementOnly
 return
}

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
 Invoke-PA25ZeusMeasurementOnly -ExistingProcess $process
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
