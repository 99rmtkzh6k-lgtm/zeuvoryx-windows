param(
 [Parameter(Mandatory=$true)][ValidateSet('Check','Seal')][string]$Mode,
 [Parameter(Mandatory=$true)][ValidatePattern('^[a-f0-9]{64}$')][string]$ManifestSha
)
$ErrorActionPreference='Stop'
if (-not [Environment]::Is64BitProcess) { throw '64-bit Windows required' }
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$marker='HKLM:\SOFTWARE\ZEUVORYX\LAB327-PA25'
$registration='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$admins='S-1-5-32-544'; $system='S-1-5-18'; $users='S-1-5-32-545'
$trustedInstaller='S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464'
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
using Microsoft.Win32.SafeHandles;
public static class PA25Native {
 [StructLayout(LayoutKind.Sequential)]
 public struct FileInfo {
  public uint Attributes;
  public System.Runtime.InteropServices.ComTypes.FILETIME Creation, Access, Write;
  public uint Volume, SizeHigh, SizeLow, Links, IndexHigh, IndexLow;
 }
 [DllImport("kernel32.dll", SetLastError=true)]
 public static extern bool GetFileInformationByHandle(SafeFileHandle h, out FileInfo info);
}
'@
function Assert-Ordinary([string]$Path,[bool]$Directory) {
 $i=Get-Item -LiteralPath $Path -Force
 if (($i.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0 -or $i.PSIsContainer -ne $Directory) {throw 'Unexpected file type or reparse point'}
}
function Assert-FileAcl([string]$Path,[bool]$Root) {
 # Read the same Windows owner/group/DACL via .NET Framework, independent of PSModulePath.
 $sections=[Security.AccessControl.AccessControlSections]::Access -bor [Security.AccessControl.AccessControlSections]::Owner -bor [Security.AccessControl.AccessControlSections]::Group
 $attributes=[IO.File]::GetAttributes($Path)
 $acl=if(($attributes -band [IO.FileAttributes]::Directory) -ne 0){
  [IO.Directory]::GetAccessControl($Path,$sections)
 }else{
  [IO.File]::GetAccessControl($Path,$sections)
 }
 $owner=$acl.GetOwner([Security.Principal.SecurityIdentifier]).Value
 if ($owner -ne $admins) {throw 'Installation owner not Administrators'}
 if ($Root -and !$acl.AreAccessRulesProtected) {throw 'Installation root ACL not sealed'}
 $adminFull=$false;$systemFull=$false;$userRead=$false
 foreach($rule in $acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])) {
  $sid=$rule.IdentityReference.Value
  if ($rule.AccessControlType -ne [Security.AccessControl.AccessControlType]::Allow) {throw 'Unexpected ACL type'}
  $rights=[int64]$rule.FileSystemRights
  if ($sid -eq $admins) {if (($rights -band 0x1f01ff) -eq 0x1f01ff){$adminFull=$true}}
  elseif ($sid -eq $system) {if (($rights -band 0x1f01ff) -eq 0x1f01ff){$systemFull=$true}}
  elseif ($sid -eq $users) {
   if (($rights -band (-bnot [int64]0x1200a9)) -ne 0) {throw 'Users can modify installation'}
   if (($rights -band 0x1200a9) -eq 0x1200a9){$userRead=$true}
  } else {throw 'Unexpected principal in installation ACL'}
 }
 if (!$adminFull -or !$systemFull -or !$userRead){throw 'Required installation ACL missing'}
}
function Assert-MarkerAcl {
 $baseKey=[Microsoft.Win32.RegistryKey]::OpenBaseKey([Microsoft.Win32.RegistryHive]::LocalMachine,[Microsoft.Win32.RegistryView]::Registry64)
 $key=$null
 try{
  $key=$baseKey.OpenSubKey('SOFTWARE\ZEUVORYX\LAB327-PA25',$false)
  if($null -eq $key){throw 'Ownership marker unavailable in HKLM64'}
  $acl=$key.GetAccessControl()
 }finally{if($null -ne $key){$key.Dispose()};$baseKey.Dispose()}
 if (!$acl.AreAccessRulesProtected -or $acl.GetOwner([Security.Principal.SecurityIdentifier]).Value -ne $admins){throw 'Ownership marker ACL not sealed'}
 foreach($rule in $acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])) {
  if ($rule.AccessControlType -eq [Security.AccessControl.AccessControlType]::Allow) {
   $rights=[int64]$rule.RegistryRights
   if (($rights -band 0xD0026) -ne 0 -and $rule.IdentityReference.Value -notin @($admins,$system,$trustedInstaller)) {throw 'Ownership marker writable by unexpected principal'}
  }
 }
}
function Seal-MarkerAcl {
 $baseKey=[Microsoft.Win32.RegistryKey]::OpenBaseKey([Microsoft.Win32.RegistryHive]::LocalMachine,[Microsoft.Win32.RegistryView]::Registry64)
 $key=$null
 try {
  $key=$baseKey.OpenSubKey('SOFTWARE\ZEUVORYX\LAB327-PA25',[Microsoft.Win32.RegistryKeyPermissionCheck]::ReadWriteSubTree,[Security.AccessControl.RegistryRights]::FullControl)
  if($null -eq $key){throw 'Cannot seal missing ownership marker'}
  $security=[Security.AccessControl.RegistrySecurity]::new()
  $security.SetAccessRuleProtection($true,$false)
  $security.SetOwner([Security.Principal.SecurityIdentifier]::new($admins))
  foreach($sid in @($admins,$system,$users)){
   $rights=if($sid -eq $users){[Security.AccessControl.RegistryRights]::ReadKey}else{[Security.AccessControl.RegistryRights]::FullControl}
   $rule=[Security.AccessControl.RegistryAccessRule]::new([Security.Principal.SecurityIdentifier]::new($sid),$rights,[Security.AccessControl.AccessControlType]::Allow)
   $security.SetAccessRule($rule)
  }
  $key.SetAccessControl($security)
 }finally{if($null -ne $key){$key.Dispose()};$baseKey.Dispose()}
}
function Read-OrdinaryHash([string]$Path) {
 Assert-Ordinary $Path $false
 Assert-FileAcl $Path $false
 $f=[IO.File]::Open($Path,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
 $sha=[Security.Cryptography.SHA256]::Create()
 try {
  $info=New-Object PA25Native+FileInfo
  if (![PA25Native]::GetFileInformationByHandle($f.SafeFileHandle,[ref]$info) -or $info.Links -ne 1 -or ($info.Attributes -band 0x400) -ne 0) {throw 'Unsafe link count or file attributes'}
  $digest=[BitConverter]::ToString($sha.ComputeHash($f)).Replace('-','').ToLowerInvariant()
  return [pscustomobject]@{hash=$digest;bytes=$f.Length}
 } finally {$sha.Dispose();$f.Dispose()}
}
function Validate-OwnerRecord {
 if (!(Test-Path -LiteralPath $marker) -or !(Test-Path -LiteralPath $registration)) {throw 'Missing protected ownership marker or uninstall registration'}
 Assert-MarkerAcl
 $m=Get-ItemProperty -LiteralPath $marker
 $r=Get-ItemProperty -LiteralPath $registration
 if ($m.ManifestSha -cne $ManifestSha -or $m.Root -ine $root -or $r.DisplayVersion -cne '3.0.27' -or $r.Publisher -cne 'Leonardo A Botelho') {throw 'Ownership marker or registration mismatch'}
 return $m
}
try {
 # The root itself must never be a link. The fixed parent is the OS Program Files folder.
 Assert-Ordinary ([Environment]::GetFolderPath('ProgramFiles')) $true
 if (!(Test-Path -LiteralPath $root)) {
  if ($Mode -eq 'Seal' -or (Test-Path -LiteralPath $marker) -or (Test-Path -LiteralPath $registration)) {throw 'Incomplete prior installation'}
  # Get-Item rather than Test-Path alone to catch dangling links.
  if ($null -ne (Get-Item -LiteralPath $root -Force -ErrorAction SilentlyContinue)){throw 'Unknown root'}
  Write-Output 'PA25_ABSENT_ROOT';exit 0
 }
 Assert-Ordinary $root $true;Assert-FileAcl $root $true
 $record=$null
 if ($Mode -eq 'Check'){$record=Validate-OwnerRecord}
 $mf=Join-Path $root 'product-composition.json'
 $mh=Read-OrdinaryHash $mf
 if ($mh.hash -cne $ManifestSha){throw 'Manifest identity mismatch'}
 $manifest=Get-Content -LiteralPath $mf -Raw | ConvertFrom-Json
 if ($manifest.release_authorized -ne $false -or $manifest.result -cne 'PASS_COMPOSITION_ONLY'){throw 'Unexpected manifest contract'}
 $expected=@{};$dirs=@{}
 foreach($item in $manifest.files.PSObject.Properties){
  $n=$item.Name
  if ($n -notmatch '^[a-zA-Z0-9_.+ ()-]+(/[a-zA-Z0-9_.+ ()-]+)*$' -or $n.Split('/') -contains '..' -or $n.Split('/') -contains '.' -or $expected.ContainsKey($n)){throw 'Unsafe manifest path'}
  $expected.Add($n,$item.Value)
  $parts=$n.Split('/')
  for($i=1;$i -lt $parts.Count;$i++){$dirs[($parts[0..($i-1)] -join '/')]=1}
 }
 $seen=@{};$seenDirs=@{};$unins=@{}
 $queue=New-Object 'System.Collections.Generic.Queue[string]';$queue.Enqueue($root)
 while($queue.Count -gt 0){
  $parent=$queue.Dequeue()
  foreach($item in Get-ChildItem -LiteralPath $parent -Force){
   $rel=$item.FullName.Substring($root.Length+1).Replace('\','/')
   if($item.PSIsContainer) {
    if(!$dirs.ContainsKey($rel)-or $seenDirs.ContainsKey($rel)){throw 'Unknown installed directory'}
    Assert-Ordinary $item.FullName $true;Assert-FileAcl $item.FullName $false
    $seenDirs.Add($rel,1);$queue.Enqueue($item.FullName);continue
   }
   if($seen.ContainsKey($rel)){throw 'Duplicate installed file'}
   $seen.Add($rel,1)
   $actual=Read-OrdinaryHash $item.FullName
   if($rel -ceq 'product-composition.json'){if($actual.hash -cne $ManifestSha){throw 'Manifest changed'};continue}
   if($expected.ContainsKey($rel)){
    $entry=$expected[$rel]
    if($actual.hash -cne $entry.sha256 -or $actual.bytes -ne $entry.bytes){throw 'Installed payload altered'}
   }elseif($rel -cmatch '^unins000\.(exe|dat|msg)$'){
    $unins.Add($rel,$actual.hash)
   }else{throw 'Unknown installed file'}
  }
 }
 foreach($name in $expected.Keys){if(!$seen.ContainsKey($name)){throw 'Installed payload missing'}}
 if(!$unins.ContainsKey('unins000.exe') -or !$unins.ContainsKey('unins000.dat')){throw 'Missing uninstaller metadata'}
 $uninsJson=$unins | ConvertTo-Json -Compress
 if($Mode -eq 'Check'){
  $prior=$record.UninstallerHashes | ConvertFrom-Json
  if(@($prior.PSObject.Properties).Count -ne $unins.Count){throw 'Uninstaller inventory differs'}
  foreach($name in $unins.Keys){if($prior.$name -cne $unins[$name]){throw 'Uninstaller metadata altered'}}
  Write-Output 'PA25_AUTHENTICATED_REINSTALL';exit 0
 }
 # Seal is called only after successful setup. The [Registry] entry manages key uninstall.
 if (!(Test-Path -LiteralPath $marker) -or !(Test-Path -LiteralPath $registration)){throw 'Setup did not create registered ownership marker'}
 Seal-MarkerAcl
 Assert-MarkerAcl
 $created=Get-ItemProperty -LiteralPath $marker
 if($created.ManifestSha -cne $ManifestSha -or $created.Root -ine $root){throw 'Setup ownership marker differs'}
 New-ItemProperty -LiteralPath $marker -Name UninstallerHashes -Value $uninsJson -PropertyType String -Force | Out-Null
 Write-Output 'PA25_OWNERSHIP_SEALED';exit 0
}catch{Write-Error ('PA25_REFUSED: '+$_.Exception.Message) -ErrorAction Continue;exit 1}
