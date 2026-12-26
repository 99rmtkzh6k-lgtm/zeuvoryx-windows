param(
    [Parameter(Mandatory=$true)][string]$Work,
    [Parameter(Mandatory=$true)][string]$ProbeExe,
    [Parameter(Mandatory=$true)][string]$Evidence
)
$ErrorActionPreference = 'Stop'
$workPath = (Resolve-Path -LiteralPath $Work).Path
$installer = Join-Path $workPath 'out\ZEUVORYX-327-ZeusRuntime-AS00-LAB.exe'
$root = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$runtime = Join-Path $root 'ZeusRuntime\b13689'
$manifest = Get-Content -LiteralPath (Join-Path $workPath 'payload\package-manifest.json') -Raw | ConvertFrom-Json
$proof = [ordered]@{scope='isolated Windows CI runtime-only installer'; status='STARTED'; package_sha256=(Get-FileHash -LiteralPath $installer).Hash.ToLowerInvariant(); package_bytes=(Get-Item -LiteralPath $installer).Length; standard_user=$false; cancel_native=$false; uninstall=$false; fallback_after_uninstall=$false}
function Save-Proof { $proof | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $Evidence -Encoding utf8 }
function Invoke-Setup([string]$Exe, [string]$Log) {
    $p = Start-Process -FilePath $Exe -ArgumentList @('/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART',('/LOG="' + $Log + '"')) -Wait -PassThru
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
    & (Join-Path $PSScriptRoot 'verify_installer_identity.ps1') -Installer $installer -Evidence $identityEvidence
    $proof.runtime_installer_identity = Get-Content -LiteralPath $identityEvidence -Raw | ConvertFrom-Json
    $preflightIdentity = Get-Content -LiteralPath (Join-Path $workPath 'installer-identity-preflight.json') -Raw | ConvertFrom-Json
    if ($preflightIdentity.result -ne 'PASS' -or $proof.runtime_installer_identity.sha256 -ne $proof.package_sha256 -or $proof.runtime_installer_identity.sha256 -ne $preflightIdentity.sha256) { throw 'Installer bytes or identity changed since preflight' }
    Save-Proof
    # The installer is an offline payload. No runtime download or execution happens in setup.
    Invoke-Setup $installer (Join-Path $workPath 'install.log')
    $proof.installed = $true

    $installedManifest = Join-Path $runtime 'package-manifest.json'
    if ((Get-FileHash -LiteralPath $installedManifest).Hash -ne (Get-FileHash -LiteralPath (Join-Path $workPath 'payload\package-manifest.json')).Hash) { throw 'Installed receipt mismatch' }
    $expectedPaths = @('package-manifest.json')
    foreach ($record in $manifest.files.PSObject.Properties) {
        $path = Join-Path $runtime ($record.Name.Replace('/','\'))
        if (!(Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing installed payload: $($record.Name)" }
        if ((Get-FileHash -LiteralPath $path).Hash.ToLowerInvariant() -ne $record.Value.sha256 -or (Get-Item -LiteralPath $path).Length -ne $record.Value.bytes) { throw "Installed payload mismatch: $($record.Name)" }
        $expectedPaths += $record.Name
    }
    $actualPaths = @(Get-ChildItem -LiteralPath $runtime -File -Recurse -Force | ForEach-Object { $_.FullName.Substring($runtime.Length + 1).Replace('\','/') })
    if (Compare-Object ($expectedPaths | Sort-Object) ($actualPaths | Sort-Object)) { throw 'Installed runtime inventory differs' }
    $proof.installed_inventory_count = $actualPaths.Count
    Save-Proof
    # Use a newly created non-administrator solely in the ephemeral runner.
    New-Item -ItemType Directory -Path $probeRoot | Out-Null
    & icacls.exe $probeRoot /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX'
    if ($LASTEXITCODE -ne 0) { throw 'Probe directory ACL failed' }
    Copy-Item -LiteralPath $ProbeExe -Destination (Join-Path $probeRoot 'bridge.test.exe')
    New-Item -ItemType Directory -Path (Join-Path $probeRoot 'zeuscore') | Out-Null
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot '..\..\zeuscore\lab-runtime-manifest.json') -Destination (Join-Path $probeRoot 'zeuscore\lab-runtime-manifest.json')
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'standard_user_probe.ps1') -Destination (Join-Path $probeRoot 'standard_user_probe.ps1')
    $secret = ConvertTo-SecureString ('Zvx!9a' + [Guid]::NewGuid().ToString('N')) -AsPlainText -Force
    $account = New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX CI standard-account proof'
    $users = Get-LocalGroup -SID 'S-1-5-32-545'
    if (!(Get-LocalGroupMember -Group $users.Name | Where-Object { $_.SID -eq $account.SID })) {
        Add-LocalGroupMember -Group $users.Name -Member $account
    }
    $credential = [PSCredential]::new((".\" + $name),$secret)
    $pwsh = Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
    $scriptPath = Join-Path $probeRoot 'standard_user_probe.ps1'
    function Invoke-StandardProof([string]$Label, [bool]$Missing, [int]$Timeout, [string[]]$Markers) {
        $stdout = Join-Path $workPath ($Label + '.stdout.log')
        $stderr = Join-Path $workPath ($Label + '.stderr.log')
        $arguments = @('-NoProfile','-NonInteractive','-File',('"' + $scriptPath + '"'))
        if ($Missing) { $arguments += '-MissingRuntime' }
        $p = Start-Process -FilePath $pwsh -ArgumentList $arguments -Credential $credential -LoadUserProfile -WorkingDirectory $probeRoot -RedirectStandardOutput $stdout -RedirectStandardError $stderr -PassThru
        if (!$p.WaitForExit($Timeout)) { throw "Standard user probe timed out: $Label" }
        $p.WaitForExit()
        $p.Refresh()
        Get-Content -LiteralPath $stdout | Write-Host
        Get-Content -LiteralPath $stderr | Write-Host
        if ($p.ExitCode -ne 0) { throw "Standard user probe failed: $Label, $($p.ExitCode)" }
        $observed = Get-Content -LiteralPath $stdout -Raw
        foreach ($marker in (@("AS00_STANDARD_TOKEN_PASS SID=$($account.SID.Value)") + $Markers)) {
            if (!$observed.Contains($marker)) { throw "Missing proof marker: $marker" }
        }
    }
    Invoke-StandardProof 'standard-user' $false 160000 @('AS00_WRITE_DENIED','AS00_DIRECTORY_WRITE_DENIED','--- PASS: TestZeusRealRuntimeBridgeLAB','port_rebind=PASS','job_member_shutdown','AS00_CANCEL_REAL_CHILD','AS00_CANCEL_NATIVE_PASS','--- PASS: TestZeusInstalledRuntimeCancelAS00LAB')
    $proof.standard_user = $true
    $proof.cancel_native = $true
    $proof.standard_user_sid = $account.SID.Value
    $proof.owned_runtime_remaining = @(Get-Process -Name llama-server -ErrorAction SilentlyContinue).Count
    if ($proof.owned_runtime_remaining -ne 0) { throw 'Runtime process remains after standard-user test' }
    Save-Proof
    # Uninstall only the installer-created product directory; no recursive forced deletion.
    $uninstallers = @(Get-ChildItem -LiteralPath $root -Filter 'unins*.exe' -File)
    if ($uninstallers.Count -ne 1) { throw 'Expected one installer-owned uninstaller' }
    Invoke-Setup $uninstallers[0].FullName (Join-Path $workPath 'uninstall.log')
    if (Test-Path -LiteralPath $runtime) { throw 'Runtime directory survives uninstall' }
    $proof.uninstall = $true
    Save-Proof
    Invoke-StandardProof 'standard-user-after-uninstall' $true 60000 @('AS00_ABSENT_RUNTIME_PASS','--- PASS: TestZeusInstalledRuntimeAbsentAS00LAB')
    $proof.fallback_after_uninstall = $true
    $proof.owned_runtime_after_uninstall = @(Get-Process -Name llama-server -ErrorAction SilentlyContinue).Count
    if ($proof.owned_runtime_after_uninstall -ne 0) { throw 'Runtime process observed after uninstall fallback' }
    $proof.status = 'PASS_RUNTIME_ONLY_INSTALL_STANDARD_USER_CANCEL_UNINSTALL_FALLBACK'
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
