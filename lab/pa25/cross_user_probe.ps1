param([Parameter(Mandatory=$true)][string]$ExpectedSid)
$ErrorActionPreference='Stop'
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if($identity.User.Value -cne $ExpectedSid -or ([Security.Principal.WindowsPrincipal]::new($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Wrong token'}
$target=Get-Content -LiteralPath (Join-Path $PSScriptRoot 'cross-target.json') -Raw|ConvertFrom-Json
if($target.owner -eq $ExpectedSid -or $target.path -notlike 'C:\Users\ZvxLab*\AppData\Local\ZEUVORYX\CleanupAudit'){throw 'Unexpected cross-account target'}
$deniedList=$false;$deniedRead=$false
try{$enumerator=[IO.Directory]::EnumerateFiles($target.path).GetEnumerator();try{$null=$enumerator.MoveNext()}finally{$enumerator.Dispose()}}catch [UnauthorizedAccessException]{$deniedList=$true}
try{$file=[IO.File]::OpenRead((Join-Path $target.path $target.file));$file.Dispose()}catch [UnauthorizedAccessException]{$deniedRead=$true}
if(!$deniedList -or !$deniedRead){throw 'Cross-account log ACL did not deny both list and read'}
Write-Host 'PA25_PRODUCT_CROSS_ACCOUNT_LOG_LIST_AND_READ_DENIED'
