$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'Only ephemeral Windows CI'}
$work=Join-Path $env:RUNNER_TEMP 'pa25-installer-contract-fixture'
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$marker='HKLM:\SOFTWARE\ZEUVORYX\LAB327-PA25'
$reg='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
if((Test-Path -LiteralPath $root)-or(Test-Path -LiteralPath $marker)-or(Test-Path -LiteralPath $reg)){throw 'Preexisting product; no test'}
python -B -m lab.pa25.installer_fixture $work
if($LASTEXITCODE -ne 0){throw 'Fixture generation failed'}
$iscc=Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'
& $iscc (Join-Path $work 'product.iss')
if($LASTEXITCODE -ne 0){throw 'Fixture Inno compile failed'}
$setup=Join-Path $work 'out\ZEUVORYX-327-Product-AS00-LAB.exe'
$sha=(Get-FileHash -LiteralPath $setup).Hash.ToLowerInvariant()
Write-Host "PA25_FIXTURE_ONLY_SHA256=$sha"
function Invoke-Fixture([string]$Exe,[string]$Label,[bool]$Accept){
 $log=Join-Path $work "$Label.log"
 $args=@('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/LOG="'+$log+'"'))
 if([IO.Path]::GetFileName($Exe) -notmatch '^unins[0-9]+\.exe$'){$args+='/SP-'}
 if($Exe -eq $setup -and (Get-FileHash -LiteralPath $Exe).Hash.ToLowerInvariant() -cne $sha){throw 'Fixture SHA changed'}
 # Wait on the setup process tree, not only the bootstrapper handle.
 $p=Start-Process -FilePath $Exe -ArgumentList $args -Wait -PassThru
 if(Test-Path -LiteralPath $log){Get-Content -LiteralPath $log -Tail 55|Write-Host}
 if(($p.ExitCode -eq 0) -ne $Accept){throw "Fixture setup outcome differed: $Label exit=$($p.ExitCode)"}
}
$legacy=Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
$guard=Join-Path $PSScriptRoot 'pa25-guard.ps1'
$manifestSha=(Get-FileHash -LiteralPath (Join-Path $work 'product-composition.json')).Hash.ToLowerInvariant()
New-Item -ItemType Directory -Path $root|Out-Null
$sentinel=Join-Path $root 'foreign.txt'
[IO.File]::WriteAllText($sentinel,'foreign directory fixture')
Invoke-Fixture $setup 'unknown-root' $false
if([IO.File]::ReadAllText($sentinel) -cne 'foreign directory fixture' -or @(Get-ChildItem -LiteralPath $root -Force).Count -ne 1){throw 'Foreign fixture changed'}
Remove-Item -LiteralPath $sentinel;Remove-Item -LiteralPath $root
Write-Host 'PA25_ACTUAL_FIXTURE_UNKNOWN_ROOT_REFUSAL'
Invoke-Fixture $setup 'fresh-install' $true
& $legacy -NoProfile -NonInteractive -File $guard -Mode Check -ManifestSha $manifestSha
if($LASTEXITCODE -ne 0){throw 'Fixture ownership seal not authentic'}
$userSentinel=Join-Path $env:LOCALAPPDATA ('PA25-fixture-userdata-'+[Guid]::NewGuid().ToString('N')+'.txt')
[IO.File]::WriteAllText($userSentinel,'fixture user data')
try{
 $app=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
 $original=[IO.File]::ReadAllBytes($app)
 [IO.File]::WriteAllText($app,'tampered fixture')
 Invoke-Fixture $setup 'tampered-reinstall' $false
 if([IO.File]::ReadAllText($app)-cne 'tampered fixture'){throw 'Tampered installation modified'}
 [IO.File]::WriteAllBytes($app,$original)
 Invoke-Fixture $setup 'authentic-reinstall' $true
 if([IO.File]::ReadAllText($userSentinel)-cne 'fixture user data'){throw 'User fixture changed'}
 & $legacy -NoProfile -NonInteractive -File $guard -Mode Check -ManifestSha $manifestSha
 if($LASTEXITCODE -ne 0){throw 'Reinstall seal not authentic'}
 Write-Host 'PA25_ACTUAL_FIXTURE_REINSTALL_PRESERVED_DATA'
 Invoke-Fixture (Join-Path $root 'unins000.exe') 'uninstall' $true
 if((Test-Path -LiteralPath $root)-or(Test-Path -LiteralPath $marker)-or(Test-Path -LiteralPath $reg)-or([IO.File]::ReadAllText($userSentinel)-cne 'fixture user data')){throw 'Fixture uninstall residue or user-data change'}
 Write-Host 'PA25_ACTUAL_FIXTURE_UNINSTALL_PRESERVED_DATA'
}finally{if(Test-Path -LiteralPath $userSentinel){Remove-Item -LiteralPath $userSentinel}}
