# CI-only child: invoked as a fresh non-administrator on an ephemeral Windows runner.
param([Parameter(Mandatory=$true)][string]$ExpectedSid,[switch]$ProfileOnly,[switch]$MissingRuntime)
$ErrorActionPreference = 'Stop'
$id = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($id)
if ($id.User.Value -cne $ExpectedSid -or $id.IsSystem -or $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'P-A.1 privileged or incorrect identity' }
$profileKey = 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\' + $ExpectedSid
$profile = [IO.Path]::GetFullPath([Environment]::ExpandEnvironmentVariables((Get-ItemProperty -LiteralPath $profileKey -Name ProfileImagePath).ProfileImagePath)).TrimEnd('\')
$local = [Environment]::GetFolderPath('LocalApplicationData')
if ($local -ine (Join-Path $profile 'AppData\Local') -or $local -ine $env:LOCALAPPDATA) { throw 'LocalAppData does not match token profile' }
function OrdinaryDir([string]$path) {
    if (!(Test-Path -LiteralPath $path -PathType Container) -or ((Get-Item -LiteralPath $path -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw "Unexpected directory: $path" }
}
function Deny([scriptblock]$Attempt,[string]$Label) {
    try { & $Attempt; throw "Unexpected write/read authorization: $Label" }
    catch [UnauthorizedAccessException] { Write-Host "PA1_DENIED $Label" }
}
foreach ($path in @($profile,(Join-Path $profile 'AppData'),$local)) { OrdinaryDir $path }
$parent = Join-Path $local 'ZEUVORYX'
$root = Join-Path $parent 'ClamAV'
if (!(Test-Path -LiteralPath $parent)) { [void][IO.Directory]::CreateDirectory($parent) }
OrdinaryDir $parent
if (!(Test-Path -LiteralPath $root)) {
    [void][IO.Directory]::CreateDirectory($root)
    OrdinaryDir $root
    $acl = [Security.AccessControl.DirectorySecurity]::new()
    $acl.SetOwner($id.User)
    $acl.SetAccessRuleProtection($true,$false)
    foreach ($sid in @($ExpectedSid,'S-1-5-18','S-1-5-32-544')) {
        $rights = if ($sid -eq $ExpectedSid) { [Security.AccessControl.FileSystemRights]::Modify } else { [Security.AccessControl.FileSystemRights]::FullControl }
        $rule = [Security.AccessControl.FileSystemAccessRule]::new(
            [Security.Principal.SecurityIdentifier]::new($sid),$rights,
            [Security.AccessControl.InheritanceFlags]'ContainerInherit,ObjectInherit',
            [Security.AccessControl.PropagationFlags]::None,[Security.AccessControl.AccessControlType]::Allow)
        $acl.AddAccessRule($rule)
    }
    Set-Acl -LiteralPath $root -AclObject $acl
}
OrdinaryDir $root
$rootAcl = Get-Acl -LiteralPath $root
$rules = $rootAcl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])
if (!$rootAcl.AreAccessRulesProtected -or @($rules | Where-Object { $_.IdentityReference.Value -notin @($ExpectedSid,'S-1-5-18','S-1-5-32-544') }).Count -ne 0) { throw 'Mutable root DACL outside expected scope' }
foreach ($leaf in @('database','logs','temp')) {
    $dir = Join-Path $root $leaf
    if (!(Test-Path -LiteralPath $dir)) { [void][IO.Directory]::CreateDirectory($dir) }
    OrdinaryDir $dir
    $marker = Join-Path $dir 'pa1-acl-proof.txt'
    if (Test-Path -LiteralPath $marker) {
        if ((Get-Item -LiteralPath $marker -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Marker reparse point' }
        if ([IO.File]::ReadAllText($marker) -cne $ExpectedSid) { throw 'Marker belongs to another identity' }
    } else {
        $h = [IO.File]::Open($marker,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
        try { $bytes=[Text.Encoding]::UTF8.GetBytes($ExpectedSid);$h.Write($bytes,0,$bytes.Length) } finally { $h.Dispose() }
    }
    if ([IO.File]::ReadAllText($marker) -cne $ExpectedSid) { throw 'Own mutable path unreadable' }
    Write-Host "PA1_OWN_DATA_WRITE_PASS $leaf SID=$ExpectedSid"
}
$install = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$bin = Join-Path $install 'ClamAV'
OrdinaryDir $bin
$manifest = Get-Content -LiteralPath (Join-Path $install 'product-composition.json') -Raw | ConvertFrom-Json
if ($manifest.pa1.as01c.status -cne 'DEFERRED_UNTIL_P_D' -or $manifest.pa1.as01c.code_in_payload -ne $false -or $manifest.release_authorized -ne $false) { throw 'Composition state differs' }
foreach ($record in $manifest.pa1.clamav.files.PSObject.Properties) {
    $file = Join-Path $bin ($record.Name.Replace('/','\'))
    if ((Get-Item -LiteralPath $file -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Package reparse point' }
    if ((Get-FileHash -LiteralPath $file).Hash.ToLowerInvariant() -cne $record.Value.sha256) { throw 'Standard account installed byte mismatch' }
    Deny { $h=[IO.File]::Open($file,[IO.FileMode]::Open,[IO.FileAccess]::Write,[IO.FileShare]::Read);$h.Dispose() } $record.Name
}
$sentinel=Join-Path $bin ('pa1-denial-'+[Guid]::NewGuid().ToString('N')+'.txt')
Deny { $h=[IO.File]::Open($sentinel,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None);$h.Dispose();[IO.File]::Delete($sentinel) } 'ProgramFiles-create'
$peerConfig = Join-Path $PSScriptRoot 'peer.json'
if (Test-Path -LiteralPath $peerConfig) {
    $peer = Get-Content -LiteralPath $peerConfig -Raw | ConvertFrom-Json
    if ($peer.sid -eq $ExpectedSid -or $peer.path -ieq $root) { throw 'Peer must be a distinct token' }
    foreach ($leaf in @('database','logs','temp')) {
        $foreign = Join-Path (Join-Path $peer.path $leaf) 'pa1-acl-proof.txt'
        Deny { $null=[IO.File]::ReadAllText($foreign) } "peer-$leaf-read"
        Deny { $h=[IO.File]::Open($foreign,[IO.FileMode]::Open,[IO.FileAccess]::Write,[IO.FileShare]::Read);$h.Dispose() } "peer-$leaf-write"
    }
    Write-Host "PA1_PEER_ISOLATION_PASS SID=$ExpectedSid"
}
Write-Host "PA1_ACL_PASS SID=$ExpectedSid"
exit 0
