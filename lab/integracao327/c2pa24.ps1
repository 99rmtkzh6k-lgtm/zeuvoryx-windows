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
$legacy=Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
$guard=Join-Path $env:GITHUB_WORKSPACE 'lab\pa25\pa25-guard.ps1'
$manifestPin=(Get-FileHash -LiteralPath (Join-Path $Work 'product-composition.json')).Hash.ToLowerInvariant()
function Assert-EmptyProduct {
    foreach($p in @($root,$marker,$reg,$link)){
        if((Test-Path -LiteralPath $p) -or ($null -ne (Get-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue))){throw "Preexisting or residual product path: $p"}
    }
    if(@(Get-Process -Name 'c2patool','ZEUVORYX-3.0.27-LAB' -ErrorAction SilentlyContinue).Count){throw 'Existing or residual product process'}
}
function Assert-Parent([string]$Case){
    if($Case -eq 'clean'){
        if(Test-Path -LiteralPath $parent){throw 'New parent remains after uninstall'}
        return
    }
    if(!(Test-Path -LiteralPath $parent)){throw "Preexisting parent removed: $Case"}
    $k=Get-Item -LiteralPath $parent
    if($Case -eq 'empty'){
        if($k.ValueCount -ne 0 -or $k.SubKeyCount -ne 0){throw 'Preexisting empty parent changed'}
    }elseif($Case -eq 'content'){
        if($k.ValueCount -ne 1 -or $k.SubKeyCount -ne 1 -or $k.GetValue('Other') -cne 'kept' -or $k.GetValueKind('Other').ToString() -cne 'String'){throw 'Preexisting parent content changed'}
        $child=Get-Item -LiteralPath "$parent\Other"
        if($child.ValueCount -ne 1 -or $child.SubKeyCount -ne 0 -or $child.GetValue('Nested') -ne 327 -or $child.GetValueKind('Nested').ToString() -cne 'DWord'){throw 'Preexisting child content changed'}
    }else{throw 'Unknown case'}
}
Assert-EmptyProduct
Assert-Parent 'clean'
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
    Write-Host "C2PA24_SETUP $Label exit=$($p.ExitCode)"
    if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 30|Write-Host}
    if(($p.ExitCode -eq 0) -ne $Accept){throw "Fixture outcome differed: $Label exit=$($p.ExitCode)"}
}
function Assert-Disposal([string]$Label,[int]$Expected){
    $log=Join-Path $Evidence "$Label.log"
    if(!(Select-String -LiteralPath $log -SimpleMatch "PA25_PARENT_DISPOSITION=$Expected")){throw "Wrong parent disposition: $Label"}
    if($Expected -eq 2 -and (Select-String -LiteralPath $log -SimpleMatch 'PA25_PARENT_DISPOSITION=1')){throw "Preexisting parent was marked as newly created: $Label"}
}
function Assert-Seal([string]$Label){
    & $legacy -NoProfile -NonInteractive -File $guard -Mode Check -ManifestSha $manifestPin | Write-Host
    if($LASTEXITCODE -ne 0){throw "Installed ownership or integrity refused: $Label"}
    if(!(Test-Path -LiteralPath $link)){throw 'Missing shortcut'}
    python -m lab.integracao327.c2pa23 verify $Work $root (Join-Path $Evidence "$Label-inventory.json")
    if($LASTEXITCODE -ne 0){throw "Installed payload differs: $Label"}
}
function Assert-Native([string]$Case){
    $tool=Join-Path $root 'media-verifier\c2patool.exe'
    $pin='53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1'
    if((Get-FileHash -LiteralPath $tool).Hash.ToLowerInvariant() -cne $pin){throw 'Helper differs'}
    $v=& $tool '--version'
    if($LASTEXITCODE -ne 0 -or "$v" -cne 'c2patool 0.29.0'){throw 'Installed helper version differs'}
    if((Get-AuthenticodeSignature -LiteralPath $tool).Status.ToString() -ne 'NotSigned'){throw 'Unexpected helper signature status'}
    $test=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
    $out=& $test '-test.v' '-test.run=^TestC2PA(21Negative|22Synthetic)$' 2>&1
    $status=$LASTEXITCODE
    $out|ForEach-Object {Write-Host $_}
    $out|Set-Content -LiteralPath (Join-Path $Evidence "$Case-native-reinstalled.txt")
    if($status -ne 0 -or @($out -match '^--- PASS: TestC2PA(21Negative|22Synthetic) ').Count -ne 2 -or @($out -match '^    --- PASS: TestC2PA21Negative/(Unsigned|Malformed|UnsupportedExtension)').Count -ne 3){throw "Native reinstalled test failed: $Case"}
    if((Get-FileHash -LiteralPath $tool).Hash.ToLowerInvariant() -cne $pin){throw 'Helper changed'}
}
$userSentinel=Join-Path $env:LOCALAPPDATA ('C2PA24-LAB-'+[Guid]::NewGuid().ToString('N')+'.txt')
[IO.File]::WriteAllText($userSentinel,'LAB24 user-data sentinel')
$userPin=(Get-FileHash -LiteralPath $userSentinel).Hash
function Exercise-Case([string]$Case,[int]$Expected){
    Assert-EmptyProduct
    Assert-Parent $Case
    Invoke-Fixture $setup "$Case-initial" $true $setupPin
    Assert-Disposal "$Case-initial" $Expected
    Assert-Seal "$Case-initial"
    if($Case -eq 'clean'){
        # Deliberately alter only the temporary installed fixture's notice, never original assets.
        $leaf=Join-Path $root 'media-verifier\README.md'
        $source=Join-Path $Work 'payload\media-verifier\README.md'
        $original=[IO.File]::ReadAllBytes($source)
        $originalPin=(Get-FileHash -LiteralPath $source).Hash
        if((Get-FileHash -LiteralPath $leaf).Hash -cne $originalPin){throw 'Unexpected original fixture notice hash'}
        [IO.File]::AppendAllText($leaf,"\nLAB24 tamper counterproof")
        $badPin=(Get-FileHash -LiteralPath $leaf).Hash
        if($badPin -ceq $originalPin){throw 'Tamper fixture not changed'}
        Invoke-Fixture $setup 'clean-refused-tampered-payload' $false $setupPin
        if(!(Select-String -LiteralPath (Join-Path $Evidence 'clean-refused-tampered-payload.log') -SimpleMatch 'PA25 ownership guard refused: Check')){throw 'Missing proof of ownership guard refusal'}
        if((Get-FileHash -LiteralPath $leaf).Hash -cne $badPin){throw 'Refused installer modified tampered fixture'}
        [IO.File]::WriteAllBytes($leaf,$original)
        if((Get-FileHash -LiteralPath $leaf).Hash -cne $originalPin){throw 'Fixture restore differs'}
        Assert-Seal 'clean-restored-after-negative'
        Write-Host 'C2PA24_TAMPER_REFUSAL_PASS'
    }
    Invoke-Fixture $setup "$Case-reinstall" $true $setupPin
    Assert-Disposal "$Case-reinstall" 2
    Assert-Seal "$Case-reinstall"
    Assert-Native $Case
    Assert-Seal "$Case-after-native"
    $rec=Get-Content -LiteralPath (Join-Path $Evidence "$Case-after-native-inventory.json") -Raw|ConvertFrom-Json
    $unins=Join-Path $root 'unins000.exe'
    Invoke-Fixture $unins "$Case-uninstall" $true $rec.installed_files.'unins000.exe'.sha256
    Assert-EmptyProduct
    Assert-Parent $Case
    if((Get-FileHash -LiteralPath $userSentinel).Hash -cne $userPin){throw 'User-data sentinel changed'}
    Write-Host "C2PA24_CASE_PASS case=$Case initial=$Expected reinstall=2 registry_preserved=true user_data_preserved=true own_residue=0"
}
Exercise-Case 'clean' 1
# Create a test-owned parent as preexisting input for the installer; do not delete it.
# Its continued presence after uninstall is intentional and required proof, not product residue.
Assert-Parent 'clean'
New-Item -Path $parent | Out-Null
Exercise-Case 'empty' 2
New-ItemProperty -Path $parent -Name Other -Value 'kept' -PropertyType String | Out-Null
New-Item -Path "$parent\Other" | Out-Null
New-ItemProperty -Path "$parent\Other" -Name Nested -Value 327 -PropertyType DWord | Out-Null
Exercise-Case 'content' 2
Assert-Parent 'content'
if((Get-FileHash -LiteralPath $userSentinel).Hash -cne $userPin){throw 'User-data sentinel changed'}
Remove-Item -LiteralPath $userSentinel
Write-Host 'C2PA24_INTENTIONAL_PREEXISTING_TEST_REGISTRY_PRESERVED_NO_MANUAL_REGISTRY_DELETION'
Write-Host 'C2PA24_REINSTALL_POSITIVE_NEGATIVE_PASS_NO_FINAL_EXE'
