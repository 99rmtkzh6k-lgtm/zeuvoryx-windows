$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows'){throw 'GitHub Windows CI only'}
$repo=(Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$logDir=Join-Path $env:RUNNER_TEMP 'zvx-provider-action'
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
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'action_probe.ps1') -Destination $dir
    Push-Location (Join-Path $repo 'third_party\go-webview2')
    try {
        & go build -trimpath -o (Join-Path $dir 'webview.exe') (Join-Path $PSScriptRoot 'webview_action.go')
        if($LASTEXITCODE -ne 0){throw 'Minimal WebView2 fixture build failed'}
    } finally { Pop-Location }
    @('webview.exe')|ForEach-Object {
        $f=Get-Item -LiteralPath (Join-Path $dir $_)
        [ordered]@{fixture=$f.Name;bytes=$f.Length;sha256=(Get-FileHash -LiteralPath $f.FullName -Algorithm SHA256).Hash.ToLowerInvariant()}
    }|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $logDir 'fixtures.json') -Encoding utf8
    $probe=Join-Path $dir 'action_probe.ps1'
    try {
        $name='ZvxUia'+[Guid]::NewGuid().ToString('N').Substring(0,10)
        $secret=ConvertTo-SecureString ('Zvx!9a'+[Guid]::NewGuid().ToString('N')) -AsPlainText -Force
        $account=New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX provider diagnosis'
        $users=Get-LocalGroup -SID 'S-1-5-32-545'
        if(!(Get-LocalGroupMember -Group $users.Name|Where-Object {$_.SID -eq $account.SID})){Add-LocalGroupMember -Group $users.Name -Member $account}
        . (Join-Path $repo 'lab\as00_product\native_profile_launch.ps1')
        $standard=Join-Path $logDir 'standard-account.log'
        Invoke-NativeProfileProbe -User $name -Password $secret -Sid $account.SID.Value -Probe $probe -Log $standard -Timeout 180000 -ProfileOnly
        if(!(Get-Content -LiteralPath $standard -Raw).Contains('AS01_PROVIDER_ACTION_PASS_NOT_PRODUCT_PASS')){throw 'standard account marker absent'}
    } catch {$failures.Add('standard account: '+$_.Exception.Message)}
    if($failures.Count){throw ('Diagnostic incomplete: '+($failures -join '; '))}
    Write-Host 'AS01_PROVIDER_ACTION_CONFIRMED_NOT_PRODUCT_PASS'
} finally {
    if($null -ne $account){Remove-LocalUser -SID $account.SID}
    if($null -ne $secret){$secret.Dispose()}
    if(Test-Path -LiteralPath $dir){Remove-Item -LiteralPath $dir -Recurse -Force}
}
