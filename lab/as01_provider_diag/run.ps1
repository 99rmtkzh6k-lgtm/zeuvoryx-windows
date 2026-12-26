$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'GitHub Windows CI only'}
$repo=(Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$logDir=Join-Path $env:RUNNER_TEMP 'zvx-provider-diag'
New-Item -ItemType Directory -Path $logDir -Force|Out-Null
$dir=Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) ('ZEUVORYX-UIA-Diag-'+[Guid]::NewGuid().ToString('N'))
$account=$null
$secret=$null
$failures=[Collections.Generic.List[string]]::new()
try {
    New-Item -ItemType Directory -Path $dir|Out-Null
    & icacls.exe $dir /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX'
    if($LASTEXITCODE -ne 0){throw 'Diagnostic fixture ACL failed'}
    foreach($script in Get-ChildItem -LiteralPath $PSScriptRoot -Filter '*.ps1'){
        $tokens=$null;$errors=$null
        $null=[Management.Automation.Language.Parser]::ParseFile($script.FullName,[ref]$tokens,[ref]$errors)
        if($errors.Count){throw ("PowerShell parse failure: "+($errors -join '; '))}
    }
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'probe.ps1') -Destination $dir
    Add-Type -TypeDefinition (Get-Content -LiteralPath (Join-Path $PSScriptRoot 'native.cs') -Raw) -ReferencedAssemblies 'System.Windows.Forms.dll','System.Drawing.dll' -OutputAssembly (Join-Path $dir 'native.exe') -OutputType WindowsApplication
    Push-Location (Join-Path $repo 'third_party\go-webview2')
    try {
        & go build -trimpath -o (Join-Path $dir 'webview.exe') (Join-Path $PSScriptRoot 'webview.go')
        if($LASTEXITCODE -ne 0){throw 'Minimal WebView2 fixture build failed'}
    } finally { Pop-Location }
    @('native.exe','webview.exe')|ForEach-Object {
        $f=Get-Item -LiteralPath (Join-Path $dir $_)
        [ordered]@{fixture=$f.Name;bytes=$f.Length;sha256=(Get-FileHash -LiteralPath $f.FullName -Algorithm SHA256).Hash.ToLowerInvariant()}
    }|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $logDir 'fixtures.json') -Encoding utf8
    $probe=Join-Path $dir 'probe.ps1'
    $legacy=Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
    $sid=[Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    $baseline=Join-Path $logDir 'runner-account.log'
    try {
        & $legacy -NoProfile -NonInteractive -MTA -File $probe -ExpectedSid $sid *> $baseline
        $code=$LASTEXITCODE
        if($code -ne 0 -or !(Get-Content -LiteralPath $baseline -Raw).Contains('AS01_PROVIDER_DIAGNOSTIC_COMPLETE_NOT_PRODUCT_PASS')){throw "baseline collection exit=$code"}
    } catch {$failures.Add('runner account: '+$_.Exception.Message)}
    finally {if(Test-Path -LiteralPath $baseline){Get-Content -LiteralPath $baseline|Write-Host}}
    try {
        $name='ZvxUia'+[Guid]::NewGuid().ToString('N').Substring(0,10)
        $secret=ConvertTo-SecureString ('Zvx!9a'+[Guid]::NewGuid().ToString('N')) -AsPlainText -Force
        $account=New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX provider diagnosis'
        $users=Get-LocalGroup -SID 'S-1-5-32-545'
        if(!(Get-LocalGroupMember -Group $users.Name|Where-Object {$_.SID -eq $account.SID})){Add-LocalGroupMember -Group $users.Name -Member $account}
        . (Join-Path $repo 'lab\as00_product\native_profile_launch.ps1')
        $standard=Join-Path $logDir 'standard-account.log'
        Invoke-NativeProfileProbe -User $name -Password $secret -Sid $account.SID.Value -Probe $probe -Log $standard -Timeout 180000 -ProfileOnly
        if(!(Get-Content -LiteralPath $standard -Raw).Contains('AS01_PROVIDER_DIAGNOSTIC_COMPLETE_NOT_PRODUCT_PASS')){throw 'standard account marker absent'}
    } catch {$failures.Add('standard account: '+$_.Exception.Message)}
    if($failures.Count){throw ('Diagnostic incomplete: '+($failures -join '; '))}
    Write-Host 'AS01_PROVIDER_COMPARISON_COLLECTED_NOT_PRODUCT_PASS'
} finally {
    if($null -ne $account){Remove-LocalUser -SID $account.SID}
    if($null -ne $secret){$secret.Dispose()}
    if(Test-Path -LiteralPath $dir){Remove-Item -LiteralPath $dir -Recurse -Force}
}
