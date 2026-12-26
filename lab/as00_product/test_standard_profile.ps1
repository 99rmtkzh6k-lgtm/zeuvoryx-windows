# Real standard account fixture, run before artifact acquisition or packaging.
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'CI-only profile proof' }
$name = 'ZvxEnv' + [Guid]::NewGuid().ToString('N').Substring(0,10)
$dir = Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) ('ZEUVORYX-AS00-profile-' + [Guid]::NewGuid().ToString('N'))
$account = $null
try {
    New-Item -ItemType Directory -Path $dir | Out-Null
    & icacls.exe $dir /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX'
    if ($LASTEXITCODE -ne 0) { throw 'Isolated fixture ACL failed' }
    # Compile proven WebView2 action fixture, now with the observed aria-expanded disclosure.
    $fixtureSource = Join-Path $PSScriptRoot 'webview_fixture_windows.go'
    Push-Location (Join-Path $PSScriptRoot '..\..\third_party\go-webview2')
    try {
        & go build -trimpath -o (Join-Path $dir 'webview-fixture.exe') $fixtureSource
        if ($LASTEXITCODE -ne 0) { throw 'Proven WebView2 fixture build failed' }
    } finally { Pop-Location }
    $scriptPath = Join-Path $dir 'probe.ps1'
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'product_standard_user_probe.ps1') -Destination $scriptPath
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'prove_zeus_uia.ps1') -Destination $dir
    $secret = ConvertTo-SecureString ('Zvx!9a' + [Guid]::NewGuid().ToString('N')) -AsPlainText -Force
    $account = New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX CI profile fixture'
    $users = Get-LocalGroup -SID 'S-1-5-32-545'
    if (!(Get-LocalGroupMember -Group $users.Name | Where-Object { $_.SID -eq $account.SID })) {
        Add-LocalGroupMember -Group $users.Name -Member $account
    }
    . (Join-Path $PSScriptRoot 'native_profile_launch.ps1')
    $out = Join-Path $env:RUNNER_TEMP ('as00-profile-' + [Guid]::NewGuid().ToString('N') + '.stdout.log')
    Invoke-NativeProfileProbe -User $name -Password $secret -Sid $account.SID.Value -Probe $scriptPath -Log $out -Timeout 180000 -ProfileOnly
    $observed = Get-Content -LiteralPath $out -Raw
    foreach ($marker in @("AS00_STANDARD_TOKEN_PASS SID=$($account.SID.Value)","AS00_PROFILE_PASS SID=$($account.SID.Value) NATIVE_ENVIRONMENT=PASS",'AS01_UIA_EXPANDED id=diagToggle method=ExpandCollapse','AS01A_UIA_FIXTURE_PASS','AS01A_WEBVIEW_FIXTURE_CLOSE_PASS','AS00_STANDARD_WINDOW_FIXTURE_PASS','AS00_STANDARD_WINDOW_NONZERO_FIXTURE_PASS','AS00_WINDOW_NATIVE_EXIT code=0x00000000 expected=0x00000000','AS00_WINDOW_NATIVE_EXIT code=0x00000017 expected=0x00000017')) {
        if (!$observed.Contains($marker)) { throw "Missing token-bound profile marker: $marker" }
    }
    Write-Host 'AS00_STANDARD_PROFILE_FIXTURE_PASS'
} finally {
    if ($null -ne $account) { Remove-LocalUser -SID $account.SID }
    if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force }
}
