$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'CI only' }
$base = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$root = Join-Path $base 'ZeusSTT'
$probe = Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) ('ZEUVORYX-Hybrid-' + [Guid]::NewGuid().ToString('N'))
$sid = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
$name = 'ZvxHyb' + [Guid]::NewGuid().ToString('N').Substring(0,10)
$account = $null
if (Test-Path -LiteralPath $base) { throw 'Existing product tree; do not overwrite' }
if (Test-Path -LiteralPath $probe) { throw 'Existing proof path' }
try {
    New-Item -ItemType Directory -Path $base,$probe | Out-Null
    Copy-Item -LiteralPath "$env:RUNNER_TEMP/hybrid-stage" -Destination $root -Recurse
    Copy-Item -LiteralPath "$env:RUNNER_TEMP/hybrid.test.exe" -Destination $probe
    Copy-Item -LiteralPath "$PSScriptRoot/hybrid_standard_probe.ps1" -Destination (Join-Path $probe 'probe.ps1')
    Copy-Item -LiteralPath "$env:RUNNER_TEMP/natural-fixtures" -Destination (Join-Path $probe 'fixtures') -Recurse
    Copy-Item -LiteralPath "$env:RUNNER_TEMP/spanish-fixtures" -Destination (Join-Path $probe 'fixtures/spanish') -Recurse
    python -B -m lab.as01b_native_whisper.hybrid_controls (Join-Path $probe 'fixtures')
    if ($LASTEXITCODE -ne 0) { throw 'Control generation failed' }
    icacls $root /inheritance:r /grant:r "*${sid}:(OI)(CI)F" '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F'
    if ($LASTEXITCODE -ne 0) { throw 'Mutable negative ACL failed' }
    $manifest = Get-Content -Raw -LiteralPath 'lab/as01b_native_whisper/hybrid_files.json' | ConvertFrom-Json
    $env:ZEUS_STT_PROTECTED_LAB = $root
    $env:ZEUS_STT_WORKER_DIGEST_LAB = $manifest.worker_sha256
    & "$env:RUNNER_TEMP/hybrid.test.exe" '-test.v' '-test.run=^TestZeusSTTUnprotectedLAB$' '-test.timeout=30s'
    if ($LASTEXITCODE -ne 0) { throw 'Writable root was not rejected' }
    icacls $base /setowner '*S-1-5-32-544' /T
    if ($LASTEXITCODE -ne 0) { throw 'Protected owner seal failed' }
    foreach ($folder in @($base,$root,$probe)) {
        icacls $folder /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX' "*${sid}:(OI)(CI)RX"
        if ($LASTEXITCODE -ne 0) { throw 'Protected ACL seal failed' }
    }
    $secret = ConvertTo-SecureString ('Zvx!9a' + [Guid]::NewGuid().ToString('N')) -AsPlainText -Force
    $account = New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX hybrid CI proof'
    $users = Get-LocalGroup -SID 'S-1-5-32-545'
    if (!(Get-LocalGroupMember -Group $users.Name | Where-Object { $_.SID -eq $account.SID })) { Add-LocalGroupMember -Group $users.Name -Member $account }
    . (Join-Path $PSScriptRoot '../as00_product/native_profile_launch.ps1')
    $log = Join-Path $env:RUNNER_TEMP 'hybrid-standard.log'
    Invoke-NativeProfileProbe -User $name -Password $secret -Sid $account.SID.Value -Probe (Join-Path $probe 'probe.ps1') -Log $log -Timeout 250000
    $observed = Get-Content -LiteralPath $log -Raw
    if (!$observed.Contains("HYBRID_STANDARD_TOKEN_PASS SID=$($account.SID.Value)") -or !$observed.Contains('HYBRID_STANDARD_29_LEASED_PT_EN_ES_POSITIVE_NEGATIVE_CANCEL_PASS')) { throw 'Missing standard-token evidence' }
    & "$env:RUNNER_TEMP/hybrid.test.exe" '-test.v' '-test.run=^TestZeusAS01BProtectedWebViewLAB$' '-test.timeout=100s'
    if ($LASTEXITCODE -ne 0) { throw 'Actual WebView protected hybrid bridge failed' }
    if (@(Get-Process -Name ZeusSTT -ErrorAction SilentlyContinue).Count -ne 0) { throw 'Orphan STT process' }
    python -B -c "import json,pathlib,sys; from lab.as01b_stage_protected import inventory,pinned; from lab.as01b_native_whisper.hybrid_stage import manifest_for; assert manifest_for(inventory(pathlib.Path(sys.argv[1])),pinned())==json.loads(pathlib.Path('lab/as01b_native_whisper/hybrid_files.json').read_text(encoding='utf-8'))" $root
    if ($LASTEXITCODE -ne 0) { throw 'Actual protected runtime changed' }
    Write-Host 'HYBRID_PROTECTED_STANDARD_AND_WEBVIEW_PASS'
} finally {
    Remove-Item Env:ZEUS_STT_PROTECTED_LAB -ErrorAction SilentlyContinue
    Remove-Item Env:ZEUS_STT_WORKER_DIGEST_LAB -ErrorAction SilentlyContinue
    if ($null -ne $account) { Remove-LocalUser -SID $account.SID }
    if (Test-Path -LiteralPath $probe) { Remove-Item -LiteralPath $probe -Recurse -Force }
    if (Test-Path -LiteralPath $base) { Remove-Item -LiteralPath $base -Recurse -Force }
    if (Test-Path -LiteralPath $base) { throw 'Hybrid staging cleanup failed' }
}
