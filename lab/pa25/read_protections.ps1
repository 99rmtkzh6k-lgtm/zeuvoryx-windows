# Read-only security observation; no policy changes, no exclusions added or removed.
param([Parameter(Mandatory=$true)][string]$Output)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'CI only'}
function Read-Value([string]$path,[string]$value){
 if(!(Test-Path -LiteralPath $path)){return [ordered]@{state='KEY_NOT_PRESENT';value=$null}}
 $item=Get-ItemProperty -LiteralPath $path
 $p=$item.PSObject.Properties[$value]
 if($null -eq $p){return [ordered]@{state='VALUE_NOT_PRESENT';value=$null}}
 return [ordered]@{state='OBSERVED';value=$p.Value}
}
function Select-Observed($object,[string[]]$fields){
 $out=[ordered]@{}
 foreach($field in $fields){
  $p=$object.PSObject.Properties[$field]
  if($null -eq $p){$out[$field]=[ordered]@{state='NOT_REPORTED';value=$null}}
  else{$out[$field]=[ordered]@{state='OBSERVED';value=$p.Value}}
 }
 return $out
}
function Hash-Strings($values){
 $text=ConvertTo-Json -InputObject @($values|Where-Object {$null -ne $_}|Sort-Object) -Compress
 $sha=[Security.Cryptography.SHA256]::Create()
 try{[BitConverter]::ToString($sha.ComputeHash([Text.Encoding]::UTF8.GetBytes($text))).Replace('-','').ToLowerInvariant()}finally{$sha.Dispose()}
}
$os=Get-CimInstance Win32_OperatingSystem
$state=[ordered]@{os=$os.Caption;version=$os.Version;product_type=$os.ProductType}
try{
 $status=Get-MpComputerStatus
 $pref=Get-MpPreference
 $state.defender=Select-Observed $status @('AMServiceEnabled','AntivirusEnabled','AntispywareEnabled','RealTimeProtectionEnabled','BehaviorMonitorEnabled','IoavProtectionEnabled','NISEnabled','IsTamperProtected','AMRunningMode')
 $state.defender_preferences=Select-Observed $pref @('DisableRealtimeMonitoring','DisableBehaviorMonitoring','DisableIOAVProtection','DisableScriptScanning','DisableBlockAtFirstSeen','EnableNetworkProtection','EnableControlledFolderAccess')
 $state.defender_exclusions=[ordered]@{}
 foreach($field in @('ExclusionPath','ExclusionProcess','ExclusionExtension','ExclusionIpAddress')){
  $v=$pref.PSObject.Properties[$field]
  if($null -eq $v){$state.defender_exclusions[$field]='NOT_REPORTED'}else{$state.defender_exclusions[$field]=Hash-Strings $v.Value}
 }
}catch{$state.defender='UNREADABLE';$state.defender_error=$_.Exception.GetType().FullName}
try{
 $state.firewall=@(Get-NetFirewallProfile -PolicyStore ActiveStore|Sort-Object Name|Select-Object Name,Enabled,DefaultInboundAction,DefaultOutboundAction,AllowInboundRules,AllowLocalFirewallRules)
}catch{$state.firewall='UNREADABLE';$state.firewall_error=$_.Exception.GetType().FullName}
$state.smartscreen=[ordered]@{
 policy_enabled=Read-Value 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' 'EnableSmartScreen'
 policy_level=Read-Value 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' 'ShellSmartScreenLevel'
 explorer_state=Read-Value 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer' 'SmartScreenEnabled'
}
$state.smart_app_control=[ordered]@{
 registry=Read-Value 'HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy' 'VerifiedAndReputablePolicyState'
 consumer_homologation='NOT_PROVEN'
}
$state|ConvertTo-Json -Depth 10|Set-Content -LiteralPath $Output -Encoding utf8
