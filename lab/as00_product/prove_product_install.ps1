param(
    [Parameter(Mandatory=$true)][string]$Work,
    [Parameter(Mandatory=$true)][string]$ProbeExe,
    [Parameter(Mandatory=$true)][string]$Evidence,
    [string]$STTFixtures
)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'This proof is restricted to the ephemeral Windows CI runner' }
$workPath = (Resolve-Path -LiteralPath $Work).Path
$installer = Join-Path $workPath 'out\ZEUVORYX-327-Product-AS00-LAB.exe'
$root = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$runtime = Join-Path $root 'ZeusRuntime\b13689'
$manifest = Get-Content -LiteralPath (Join-Path $workPath 'product-composition.json') -Raw | ConvertFrom-Json
$proof = [ordered]@{scope='isolated Windows CI full offline product installer'; status='STARTED'; package_sha256=(Get-FileHash -LiteralPath $installer).Hash.ToLowerInvariant(); package_bytes=(Get-Item -LiteralPath $installer).Length; standard_user=$false; cancel_native=$false; uninstall=$false; fallback_after_uninstall=$false}
function Save-Proof { $proof | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $Evidence -Encoding utf8 }
function Invoke-Setup([string]$Exe, [string]$Log) {
    $arguments = @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/LOG="' + $Log + '"'))
    if ([IO.Path]::GetFileName($Exe) -notmatch '^unins[0-9]+\.exe$') { $arguments += '/SP-' }
    $p = Start-Process -FilePath $Exe -ArgumentList $arguments -Wait -PassThru
    if ($p.ExitCode -ne 0) { throw "Installer lifecycle failed: $($p.ExitCode)" }
}
Save-Proof
if (Test-Path -LiteralPath $root) { throw 'Preexisting ZEUVORYX directory; refuse to modify' }
if (@(Get-Process -Name llama-server -ErrorAction SilentlyContinue).Count -ne 0) { throw 'Preexisting runtime process' }
$probeRoot = Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) ('ZEUVORYX-AS00-' + [Guid]::NewGuid().ToString('N'))
$name = 'ZvxLab' + [Guid]::NewGuid().ToString('N').Substring(0,10)
$account = $null
try {
    # Recheck the exact executable immediately before running setup.
    $identityEvidence = Join-Path $workPath 'installer-identity-before-execution.json'
    & (Join-Path $PSScriptRoot 'verify_product_identity.ps1') -Installer $installer -Evidence $identityEvidence
    $proof.product_installer_identity = Get-Content -LiteralPath $identityEvidence -Raw | ConvertFrom-Json
    $preflightIdentity = Get-Content -LiteralPath (Join-Path $workPath 'installer-identity-preflight.json') -Raw | ConvertFrom-Json
    if ($preflightIdentity.result -ne 'PASS' -or $proof.product_installer_identity.sha256 -ne $proof.package_sha256 -or $proof.product_installer_identity.sha256 -ne $preflightIdentity.sha256) { throw 'Installer bytes or identity changed since preflight' }
    Save-Proof
    # The installer is an offline payload. No runtime download or execution happens in setup.
    $legacyPS = Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
    & $legacyPS -NoProfile -NonInteractive -File (Join-Path $PSScriptRoot 'test_product_cancel.ps1') -Installer $installer -Evidence (Join-Path $workPath 'cancel-evidence.json')
    if ($LASTEXITCODE -ne 0 -or (Get-Content -LiteralPath (Join-Path $workPath 'cancel-evidence.json') -Raw | ConvertFrom-Json).status -cne 'PASS_CANCEL_BEFORE_INSTALL') { throw 'Actual setup cancellation proof failed' }
    $proof.cancel_setup_before_install = $true
    Save-Proof
    # Refuse an existing installation without deleting or modifying its contents.
    New-Item -ItemType Directory -Path $root | Out-Null
    $sentinel = Join-Path $root 'as00-existing-installation-sentinel.txt'
    [IO.File]::WriteAllText($sentinel, 'AS00 existing product must remain untouched')
    $refusal = Start-Process -FilePath $installer -ArgumentList @('/SP-','/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/LOG="' + (Join-Path $workPath 'refusal.log') + '"')) -Wait -PassThru
    if ($refusal.ExitCode -eq 0 -or @(Get-ChildItem -LiteralPath $root -Force).Count -ne 1 -or [IO.File]::ReadAllText($sentinel) -cne 'AS00 existing product must remain untouched') { throw 'Existing product refusal failed' }
    Remove-Item -LiteralPath $sentinel
    Remove-Item -LiteralPath $root
    $proof.existing_install_refused = $true
    Save-Proof
    Invoke-Setup $installer (Join-Path $workPath 'install.log')
    $proof.installed = $true

    $installedManifest = Join-Path $root 'product-composition.json'
    if ((Get-FileHash -LiteralPath $installedManifest).Hash -ne (Get-FileHash -LiteralPath (Join-Path $workPath 'product-composition.json')).Hash) { throw 'Installed product receipt mismatch' }
    $expectedPaths = @('product-composition.json')
    foreach ($record in $manifest.files.PSObject.Properties) {
        $path = Join-Path $root ($record.Name.Replace('/','\'))
        if (!(Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing installed payload: $($record.Name)" }
        if ((Get-FileHash -LiteralPath $path).Hash.ToLowerInvariant() -ne $record.Value.sha256 -or (Get-Item -LiteralPath $path).Length -ne $record.Value.bytes) { throw "Installed payload mismatch: $($record.Name)" }
        $expectedPaths += $record.Name
    }
    $actualPaths = @(Get-ChildItem -LiteralPath $root -File -Recurse -Force | ForEach-Object { $_.FullName.Substring($root.Length + 1).Replace('\','/') })
    $ownedUninstaller = @($actualPaths | Where-Object { $_ -match '^unins[0-9]{3}\.(exe|dat|msg)$' })
    if (@($ownedUninstaller | Where-Object { $_ -match '\.exe$' }).Count -ne 1 -or @($ownedUninstaller | Where-Object { $_ -match '\.dat$' }).Count -ne 1) { throw 'Missing installer-owned metadata' }
    if (Compare-Object ($expectedPaths | Sort-Object) ($actualPaths | Where-Object { $_ -notin $ownedUninstaller } | Sort-Object)) { throw 'Installed product inventory differs' }
    $shortcut = Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'ZEUVORYX SHIELD LAB.lnk'
    if (!(Test-Path -LiteralPath $shortcut -PathType Leaf)) { throw 'Product shortcut missing' }
    $app = Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
    $link = (New-Object -ComObject WScript.Shell).CreateShortcut($shortcut)
    if ($link.TargetPath -ine $app -or $link.WorkingDirectory -ine $root -or $link.IconLocation -ine ($app + ',0')) { throw "Shortcut identity mismatch: $($link.TargetPath) / $($link.IconLocation)" }
    $reg = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
    $registration = Get-ItemProperty -LiteralPath $reg
    if ($registration.DisplayVersion -cne '3.0.27' -or $registration.Publisher -cne 'Leonardo A Botelho' -or ($registration.DisplayIcon -ine $app -and $registration.DisplayIcon -ine ($app + ',0'))) { throw 'Product uninstall registration differs' }
    $proof.installed_inventory_count = $expectedPaths.Count
    $proof.installed_payload_files = $manifest.file_count
    $proof.shortcut = $true
    $proof.uninstall_registration = $true
    Save-Proof
    # Use a newly created non-administrator solely in the ephemeral runner.
    New-Item -ItemType Directory -Path $probeRoot | Out-Null
    & icacls.exe $probeRoot /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX'
    if ($LASTEXITCODE -ne 0) { throw 'Probe directory ACL failed' }
    Copy-Item -LiteralPath $ProbeExe -Destination (Join-Path $probeRoot 'bridge.test.exe')
    New-Item -ItemType Directory -Path (Join-Path $probeRoot 'zeuscore') | Out-Null
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot '..\..\zeuscore\lab-runtime-manifest.json') -Destination (Join-Path $probeRoot 'zeuscore\lab-runtime-manifest.json')
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'product_standard_user_probe.ps1') -Destination (Join-Path $probeRoot 'product_standard_user_probe.ps1')
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'prove_zeus_uia.ps1') -Destination $probeRoot
    if ($STTFixtures) {
        if (!(Test-Path -LiteralPath $STTFixtures -PathType Container)) { throw 'STT fixtures missing' }
        Copy-Item -LiteralPath $STTFixtures -Destination (Join-Path $probeRoot 'stt-fixtures') -Recurse
    }
    $secret = ConvertTo-SecureString ('Zvx!9a' + [Guid]::NewGuid().ToString('N')) -AsPlainText -Force
    $account = New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX CI standard-account proof'
    $users = Get-LocalGroup -SID 'S-1-5-32-545'
    if (!(Get-LocalGroupMember -Group $users.Name | Where-Object { $_.SID -eq $account.SID })) {
        Add-LocalGroupMember -Group $users.Name -Member $account
    }
    . (Join-Path $PSScriptRoot 'native_profile_launch.ps1')
    $scriptPath = Join-Path $probeRoot 'product_standard_user_probe.ps1'
    function Invoke-StandardProof([string]$Label, [bool]$Missing, [int]$Timeout, [string[]]$Markers) {
        $stdout = Join-Path $workPath ($Label + '.stdout.log')
        Invoke-NativeProfileProbe -User $name -Password $secret -Sid $account.SID.Value -Probe $scriptPath -Log $stdout -Timeout $Timeout -MissingRuntime:$Missing
        $observed = Get-Content -LiteralPath $stdout -Raw
        foreach ($marker in (@("AS00_STANDARD_TOKEN_PASS SID=$($account.SID.Value)","AS00_PROFILE_PASS SID=$($account.SID.Value) NATIVE_ENVIRONMENT=PASS") + $Markers)) {
            if (!$observed.Contains($marker)) { throw "Missing proof marker: $marker" }
        }
    }
    $hybridSTT = $STTFixtures -and (Test-Path -LiteralPath (Join-Path $STTFixtures 'hybrid-mode.txt') -PathType Leaf)
    $standardTimeout = if ($STTFixtures) { 660000 } else { 360000 }
    Invoke-StandardProof 'standard-user' $false $standardTimeout @('AS00_PRODUCT_CLI_PASS','AS00_PRODUCT_SCAN_PASS','AS00_PRODUCT_WRITE_DENIED','AS00_MAIN_WINDOW_PASS','AS01A_INSTALLED_TEXT_PASS','AS00_CLASSICS_WINDOW_PASS','AS00_WRITE_DENIED','AS00_COMPLETE_WRITE_DENIED','AS00_DIRECTORY_WRITE_DENIED','--- PASS: TestZeusRealRuntimeBridgeLAB','--- PASS: TestZeusRealCompleteRuntimeBridgeLAB','--- PASS: TestZeusCompleteProvisioningLAB','port_rebind=PASS','job_member_shutdown','AS00_CANCEL_REAL_CHILD','AS00_CANCEL_NATIVE_PASS','--- PASS: TestZeusInstalledRuntimeCancelAS00LAB','--- PASS: TestZeusInstalledCompleteRuntimeCancelAS00LAB')
    $installedUI = Get-Content -LiteralPath (Join-Path $workPath 'standard-user.stdout.log') -Raw
    if ($STTFixtures) {
        $sttMarkers = if ($hybridSTT) { @('AS01B_STT_WRITE_DENIED','HYBRID_STANDARD_29_LEASED_PT_EN_ES_POSITIVE_NEGATIVE_CANCEL_PASS','HYBRID_INSTALLED_IDENTITY_AND_STANDARD_PASS','--- PASS: TestZeusProductHybridInstalledLAB') } else { @('AS01B_STT_WRITE_DENIED','AS01B_INSTALLED_STT_PT_EN_ES_POSITIVE_PASS','--- PASS: TestZeusInstalledSTTAS01BLAB') }
        foreach ($marker in $sttMarkers) {
            if (!$installedUI.Contains($marker)) { throw "Missing STT standard-user marker: $marker" }
        }
        if (@(Get-Process -Name ZeusSTT -ErrorAction SilentlyContinue).Count -ne 0) { throw 'STT worker remains' }
        $proof.stt_installed_standard_user = $true
        if ($hybridSTT) { $proof.stt_hybrid_natural_pt_en_synthetic_es = $true }
        else { $proof.stt_synthetic_speech_pt_en_es = $true }
        $proof.physical_microphone_verified = $false
        $proof.release_authorized = $false
    }
    $generated = $installedUI.Contains('AS01A_INSTALLED_GENERATION_PASS')
    $fallback = $installedUI.Contains('AS01A_INSTALLED_RESOURCE_FALLBACK_PASS')
    if ($generated -eq $fallback) { throw 'AS01A expected exactly one actual installed generation or resource-fallback receipt' }
    if (!$generated) { throw 'AS01A actual installed positive generation not proved; resource fallback is not acceptance' }
    $proof.installed_dual_model_native_proof = $true
    $proof.as01a_installed_verified_fact = $true
    $proof.as01a_installed_generation = $generated
    $proof.as01a_installed_resource_fallback = $fallback
    $proof.as01a_resource_observation = @($installedUI -split "`n" | Where-Object { $_.Contains('AS01A_RESOURCE_OBSERVED') })
    $proof.standard_user = $true
    $proof.token_profile_isolated = $true
    $proof.installed_product_ui_smoke = $true
    $proof.cancel_native = $true
    $proof.standard_user_sid = $account.SID.Value
    $proof.owned_runtime_remaining = @(Get-Process -Name llama-server -ErrorAction SilentlyContinue).Count
    if ($proof.owned_runtime_remaining -ne 0) { throw 'Runtime process remains after standard-user test' }
    Save-Proof
    if ($null -ne $manifest.pa1) {
        $proof.pa1_clamav_processes = @(Get-Process -Name clamscan,freshclam,sigtool,clamd -ErrorAction SilentlyContinue).Count
        if ($proof.pa1_clamav_processes -ne 0) { throw 'P-A.1 complement unexpectedly active' }
        & (Join-Path $PSScriptRoot 'prove_pa1_acl.ps1') -Work $workPath
        $proof.pa1_acl = Get-Content -LiteralPath (Join-Path $workPath 'pa1-acl-evidence.json') -Raw | ConvertFrom-Json
        if ($proof.pa1_acl.status -cne 'PASS_PA1_ACL_ISOLATION') { throw 'P-A.1 ACL proof did not pass' }
        Save-Proof
    }
    # Uninstall only the installer-created product directory; no recursive forced deletion.
    $uninstallers = @(Get-ChildItem -LiteralPath $root -Filter 'unins*.exe' -File)
    if ($uninstallers.Count -ne 1) { throw 'Expected one installer-owned uninstaller' }
    Invoke-Setup $uninstallers[0].FullName (Join-Path $workPath 'uninstall.log')
    $deadline = [DateTime]::UtcNow.AddSeconds(20)
    while ((Test-Path -LiteralPath $root) -and [DateTime]::UtcNow -lt $deadline) { Start-Sleep -Milliseconds 250 }
    if ((Test-Path -LiteralPath $root) -or (Test-Path -LiteralPath $shortcut) -or (Test-Path -LiteralPath $reg)) { throw 'Product files, shortcut, or registration survive uninstall' }
    if ($null -ne $manifest.pa1) {
        $proof.pa1_clamav_processes_after_uninstall = @(Get-Process -Name clamscan,freshclam,sigtool,clamd -ErrorAction SilentlyContinue).Count
        if ($proof.pa1_clamav_processes_after_uninstall -ne 0) { throw 'P-A.1 complement process after uninstall' }
    }
    $proof.uninstall = $true
    Save-Proof
    Invoke-StandardProof 'standard-user-after-uninstall' $true 60000 @('AS00_ABSENT_RUNTIME_PASS','--- PASS: TestZeusInstalledRuntimeAbsentAS00LAB')
    if ($STTFixtures) {
        $after = Get-Content -LiteralPath (Join-Path $workPath 'standard-user-after-uninstall.stdout.log') -Raw
        $fallbackMarkers = if ($hybridSTT) { @('HYBRID_ABSENT_FALLBACK_PASS','--- PASS: TestZeusProductHybridAbsentLAB') } else { @('AS01B_ABSENT_STT_FALLBACK_PASS','--- PASS: TestZeusInstalledSTTAbsentAS01BLAB') }
        foreach ($marker in $fallbackMarkers) { if (!$after.Contains($marker)) { throw "STT uninstall fallback marker missing: $marker" } }
        $proof.stt_absent_fallback = $true
        $proof.stt_orphans_after_uninstall = @(Get-Process -Name ZeusSTT -ErrorAction SilentlyContinue).Count
        if ($proof.stt_orphans_after_uninstall -ne 0) { throw 'STT orphan after uninstall' }
    }
    $proof.fallback_after_uninstall = $true
    $proof.owned_runtime_after_uninstall = @(Get-Process -Name llama-server -ErrorAction SilentlyContinue).Count
    if ($proof.owned_runtime_after_uninstall -ne 0) { throw 'Runtime process observed after uninstall fallback' }
    $proof.status = 'PASS_PRODUCT_INSTALL_STANDARD_USER_UI_CANCEL_UNINSTALL_FALLBACK'
    Save-Proof
}
catch {
    $proof.status = 'FAIL'
    $proof.error = $_.Exception.Message
    Save-Proof
    throw
}
finally {
    if ($null -ne $account) { Remove-LocalUser -SID $account.SID }
    # Only this invocation's uniquely named test fixture, never product files.
    if (Test-Path -LiteralPath $probeRoot) { Remove-Item -LiteralPath $probeRoot -Recurse -Force }
}
