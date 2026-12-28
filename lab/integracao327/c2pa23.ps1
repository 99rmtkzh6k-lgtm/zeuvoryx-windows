param(
    [Parameter(Mandatory=$true)][string]$Work,
    [Parameter(Mandatory=$true)][string]$Evidence
)
$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'Only ephemeral Windows CI'}
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$marker='HKLM:\SOFTWARE\ZEUVORYX\LAB327-PA25'
$parent='HKLM:\SOFTWARE\ZEUVORYX'
$reg='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$link=Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'ZEUVORYX SHIELD LAB.lnk'
function Assert-Absent {
    foreach($p in @($root,$marker,$reg,$link)){
        if((Test-Path -LiteralPath $p) -or ($null -ne (Get-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue))){throw "Preexisting or residual fixture path: $p"}
    }
    if(@(Get-Process -Name 'c2patool','ZEUVORYX-3.0.27-LAB' -ErrorAction SilentlyContinue).Count){throw 'Existing or residual product process'}
}
function Parent-State {
    if(!(Test-Path -LiteralPath $parent)){return 'ABSENT'}
    $k=Get-Item -LiteralPath $parent
    $values=[ordered]@{}
    foreach($n in @($k.GetValueNames()|Sort-Object)){$values[$n]=@($k.GetValueKind($n).ToString(),$k.GetValue($n))}
    return ([ordered]@{keys=@($k.GetSubKeyNames()|Sort-Object);values=$values}|ConvertTo-Json -Depth 8 -Compress)
}
Assert-Absent
$beforeParent=Parent-State
$beforeParent | Set-Content -LiteralPath (Join-Path $Evidence 'parent-before.json')
$iscc=Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'
if(!(Test-Path -LiteralPath $iscc -PathType Leaf)){throw 'Historical Inno Setup tool unavailable; no download'}
& $iscc (Join-Path $Work 'product.iss')
if($LASTEXITCODE -ne 0){throw 'Fixture Inno compile failed'}
$setup=Join-Path $Work 'out\ZEUVORYX-327-Product-AS00-LAB.exe'
$setupPin=(Get-FileHash -LiteralPath $setup -Algorithm SHA256).Hash.ToLowerInvariant()
"LAB_FIXTURE_ONLY_SHA256=$setupPin" | Set-Content -LiteralPath (Join-Path $Evidence 'setup-pin.txt')
Write-Host "LAB_FIXTURE_ONLY_SHA256=$setupPin"
function Invoke-Fixture([string]$Exe,[string]$Label,[bool]$Accept,[string]$Pin){
    if((Get-FileHash -LiteralPath $Exe -Algorithm SHA256).Hash.ToLowerInvariant() -cne $Pin){throw "Fixture hash changed: $Label"}
    $log=Join-Path $Evidence "$Label.log"
    $args=@('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/LOG="'+$log+'"'))
    if([IO.Path]::GetFileName($Exe) -notmatch '^unins[0-9]+\.exe$'){$args+='/SP-'}
    $p=Start-Process -FilePath $Exe -ArgumentList $args -Wait -PassThru
    Write-Host "C2PA23_SETUP $Label exit=$($p.ExitCode)"
    if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 35|Write-Host}
    if(($p.ExitCode -eq 0) -ne $Accept){throw "Fixture outcome differed: $Label exit=$($p.ExitCode)"}
}
# Negative first-install counterproof: create only the lab-owned occupied directory.
# The unchanged AS00 installer must decline and leave this sentinel unchanged.
$null=New-Item -ItemType Directory -Path $root
$sentinel=Join-Path $root 'item23-sentinel.txt'
[IO.File]::WriteAllText($sentinel,'LAB23 existing-directory counterproof')
$sentinelSha=(Get-FileHash -LiteralPath $sentinel).Hash
Invoke-Fixture $setup 'refused-existing-root' $false $setupPin
if(!(Test-Path -LiteralPath $sentinel -PathType Leaf) -or (Get-FileHash -LiteralPath $sentinel).Hash -cne $sentinelSha -or @(Get-ChildItem -LiteralPath $root -Force).Count -ne 1){throw 'Existing root sentinel changed'}
foreach($p in @($marker,$reg,$link)){if(Test-Path -LiteralPath $p){throw 'Refused setup created registration or shortcut'}}
if((Parent-State) -cne $beforeParent){throw 'Registry parent changed during refused setup'}
# Only remove the test-owned exact sentinel and empty directory, never recurse.
Remove-Item -LiteralPath $sentinel
Remove-Item -LiteralPath $root
Assert-Absent
Write-Host 'C2PA23_PREEXISTING_ROOT_REFUSAL_PASS'

Invoke-Fixture $setup 'first-install' $true $setupPin
if(!(Test-Path -LiteralPath $reg) -or !(Test-Path -LiteralPath $link)){throw 'Missing installation registration or shortcut'}
if(Test-Path -LiteralPath $marker){throw 'First-install fixture touched P-A ownership marker'}
if((Parent-State) -cne $beforeParent){throw 'First-install fixture changed protected registry parent'}
$acl=Get-Acl -LiteralPath $root
$owner=$acl.GetOwner([Security.Principal.SecurityIdentifier]).Value
if($owner -ne 'S-1-5-32-544' -or !$acl.AreAccessRulesProtected){throw 'Installed root ACL not sealed'}
$acl.Sddl | Set-Content -LiteralPath (Join-Path $Evidence 'installed-root-acl.txt')
$installedReceipt=Join-Path $Evidence 'installed-inventory.json'
python -m lab.integracao327.c2pa23 verify $Work $root $installedReceipt
if($LASTEXITCODE -ne 0){throw 'Installed inventory different'}
$tool=Join-Path $root 'media-verifier\c2patool.exe'
$pin='53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1'
if((Get-FileHash -LiteralPath $tool).Hash.ToLowerInvariant() -cne $pin){throw 'Helper digest differs'}
$version=& $tool '--version'
if($LASTEXITCODE -ne 0 -or "$version" -cne 'c2patool 0.29.0'){throw 'Installed helper version differs'}
$sig=(Get-AuthenticodeSignature -LiteralPath $tool).Status.ToString()
if($sig -ne 'NotSigned'){throw 'Unexpected Authenticode status'}
Write-Host "C2PA23_INSTALLED_HELPER $version $pin $sig"
$test=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
$output=& $test '-test.v' '-test.run=^TestC2PA(21Negative|22Synthetic)$' 2>&1
$status=$LASTEXITCODE
$output|ForEach-Object {Write-Host $_}
$output|Set-Content -LiteralPath (Join-Path $Evidence 'native-installed.txt')
if($status -ne 0 -or @($output -match '^--- PASS: TestC2PA(21Negative|22Synthetic) ').Count -ne 2 -or @($output -match '^    --- PASS: TestC2PA21Negative/(Unsigned|Malformed|UnsupportedExtension)').Count -ne 3){throw 'Installed native positive/negative gates failed'}
if((Get-FileHash -LiteralPath $tool).Hash.ToLowerInvariant() -cne $pin){throw 'Installed helper changed'}
python -m lab.integracao327.c2pa23 verify $Work $root (Join-Path $Evidence 'installed-after.json')
if($LASTEXITCODE -ne 0){throw 'Installed fixture changed during test'}
$before=Get-Content -LiteralPath $installedReceipt -Raw|ConvertFrom-Json
$unins=Join-Path $root 'unins000.exe'
$uninsPin=$before.installed_files.'unins000.exe'.sha256
# One cleanup-only uninstall after first-install proof, not a reinstall test.
Invoke-Fixture $unins 'fixture-cleanup' $true $uninsPin
Assert-Absent
$afterParent=Parent-State
$afterParent|Set-Content -LiteralPath (Join-Path $Evidence 'parent-after.json')
if($afterParent -cne $beforeParent){throw 'Preexisting registry parent altered'}
Write-Host 'C2PA23_FIRST_INSTALL_POSITIVE_NEGATIVE_PASS_NO_REINSTALL_NO_FINAL_EXE'
