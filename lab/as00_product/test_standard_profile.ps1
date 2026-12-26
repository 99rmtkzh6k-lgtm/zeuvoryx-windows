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
    $scriptPath = Join-Path $dir 'probe.ps1'
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'product_standard_user_probe.ps1') -Destination $scriptPath
    $secret = ConvertTo-SecureString ('Zvx!9a' + [Guid]::NewGuid().ToString('N')) -AsPlainText -Force
    $account = New-LocalUser -Name $name -Password $secret -Description 'Ephemeral ZEUVORYX CI profile fixture'
    $users = Get-LocalGroup -SID 'S-1-5-32-545'
    if (!(Get-LocalGroupMember -Group $users.Name | Where-Object { $_.SID -eq $account.SID })) {
        Add-LocalGroupMember -Group $users.Name -Member $account
    }
    $credential = [PSCredential]::new((".\" + $name),$secret)
    $legacyPS = Join-Path ([Environment]::GetFolderPath('System')) 'WindowsPowerShell\v1.0\powershell.exe'
    $out = Join-Path $env:RUNNER_TEMP ('as00-profile-' + [Guid]::NewGuid().ToString('N') + '.stdout.log')
    $err = $out + '.stderr.log'
    # Deliberately retain the parent environment, just as in the failed run.
    $args = @('-NoProfile','-NonInteractive','-File',('"' + $scriptPath + '"'),'-ExpectedSid',$account.SID.Value,'-ProfileOnly')
    $p = Start-Process -FilePath $legacyPS -ArgumentList $args -Credential $credential -LoadUserProfile -WorkingDirectory $dir -RedirectStandardOutput $out -RedirectStandardError $err -PassThru
    try {
        if (!$p.WaitForExit(60000)) { throw 'Isolated standard profile fixture timed out' }
        $p.WaitForExit()
        $p.Refresh()
        Get-Content -LiteralPath $out | Write-Host
        Get-Content -LiteralPath $err | Write-Host
        if ($p.ExitCode -ne 0) { throw "Profile fixture failed: $($p.ExitCode)" }
        $observed = Get-Content -LiteralPath $out -Raw
        foreach ($marker in @("AS00_STANDARD_TOKEN_PASS SID=$($account.SID.Value)","AS00_PROFILE_PASS SID=$($account.SID.Value)")) {
            if (!$observed.Contains($marker)) { throw "Missing token-bound profile marker: $marker" }
        }
        Write-Host 'AS00_STANDARD_PROFILE_FIXTURE_PASS'
    } finally {
        if (!$p.HasExited) { $p.Kill(); $p.WaitForExit() }
        $p.Dispose()
    }
} finally {
    if ($null -ne $account) { Remove-LocalUser -SID $account.SID }
    if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force }
}
