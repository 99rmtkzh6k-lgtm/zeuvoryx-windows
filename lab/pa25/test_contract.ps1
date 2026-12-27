$ErrorActionPreference='Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') {throw 'Only isolated Windows CI'}
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$marker='HKLM:\SOFTWARE\ZEUVORYX\LAB327-PA25'
$reg='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$guard=Join-Path $PSScriptRoot 'pa25-guard.ps1'
$legacy=Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
if ((Test-Path -LiteralPath $root) -or (Test-Path -LiteralPath $marker) -or (Test-Path -LiteralPath $reg)){throw 'Existing installation, refusing fixture'}
function Invoke-Guard([string]$Mode,[bool]$Accept) {
 & $legacy -NoProfile -NonInteractive -File $guard -Mode $Mode -ManifestSha $script:sha
 $observed=$LASTEXITCODE
 if (($observed -eq 0) -ne $Accept){throw "Guard result mismatch: $Mode $observed"}
}
try{
 New-Item -ItemType Directory -Path $root|Out-Null
 $app=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
 [IO.File]::WriteAllText($app,'fixture approved bytes')
 $manifest=[ordered]@{result='PASS_COMPOSITION_ONLY';release_authorized=$false;files=@{'ZEUVORYX-3.0.27-LAB.exe'=@{sha256=(Get-FileHash -LiteralPath $app).Hash.ToLowerInvariant();bytes=(Get-Item -LiteralPath $app).Length}}}
 $mf=Join-Path $root 'product-composition.json'
 $manifest|ConvertTo-Json -Depth 7|Set-Content -LiteralPath $mf -Encoding utf8
 $script:sha=(Get-FileHash -LiteralPath $mf).Hash.ToLowerInvariant()
 foreach($name in @('unins000.exe','unins000.dat')){[IO.File]::WriteAllText((Join-Path $root $name),'controlled metadata')}
 & icacls.exe $root /setowner '*S-1-5-32-544' /T;if($LASTEXITCODE -ne 0){throw 'Fixture owner failed'}
 & icacls.exe $root /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX';if($LASTEXITCODE -ne 0){throw 'Fixture ACL failed'}
 Invoke-Guard 'Check' $false
 Write-Host 'PA25_FALSE_DIRECTORY_WITH_COPIED_MANIFEST_REFUSED'
 New-Item -Path $marker -Force|Out-Null
 New-ItemProperty -LiteralPath $marker -Name ManifestSha -Value $script:sha -PropertyType String|Out-Null
 New-ItemProperty -LiteralPath $marker -Name Root -Value $root -PropertyType String|Out-Null
 New-Item -Path $reg -Force|Out-Null
 New-ItemProperty -LiteralPath $reg -Name DisplayVersion -Value '3.0.27' -PropertyType String|Out-Null
 New-ItemProperty -LiteralPath $reg -Name Publisher -Value 'Leonardo A Botelho' -PropertyType String|Out-Null
 Invoke-Guard 'Seal' $true
 Invoke-Guard 'Check' $true
 [IO.File]::WriteAllText($app,'pretend to be approved but altered')
 Invoke-Guard 'Check' $false
 Write-Host 'PA25_FORGED_MARKER_WITH_ALTERED_PAYLOAD_REFUSED'
 [IO.File]::WriteAllText($app,'fixture approved bytes')
 Invoke-Guard 'Check' $true
 Write-Host 'PA25_RESTORED_AUTHENTICATED_FIXTURE_ACCEPTED'
}finally{
 # Only paths that were proven absent at entry and created by this test.
 if(Test-Path -LiteralPath $reg){Remove-Item -LiteralPath $reg -Recurse -Force}
 if(Test-Path -LiteralPath $marker){Remove-Item -LiteralPath $marker -Recurse -Force}
 if(Test-Path -LiteralPath $root){Remove-Item -LiteralPath $root -Recurse -Force}
}
