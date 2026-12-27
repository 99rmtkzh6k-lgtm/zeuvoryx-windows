param([Parameter(Mandatory=$true)][string]$Work)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'Ephemeral Windows CI only' }
. (Join-Path $PSScriptRoot 'native_profile_launch.ps1')
$proof = [ordered]@{scope='P-A.1 installed ACL and real isolated standard accounts, not motor activation';status='STARTED';release_authorized=$false}
$evidence=Join-Path $Work 'pa1-acl-evidence.json'
function Save { $proof | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $evidence -Encoding utf8 }
$fixture=Join-Path ([Environment]::GetFolderPath('CommonApplicationData')) ('ZEUVORYX-PA1-'+[Guid]::NewGuid().ToString('N'))
$accounts=@();$secrets=@();$paths=@()
try {
    Save
    New-Item -ItemType Directory -Path $fixture | Out-Null
    & icacls.exe $fixture /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX'
    if ($LASTEXITCODE -ne 0) { throw 'Fixture ACL failed' }
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'pa1_acl_probe.ps1') -Destination $fixture
    $probe=Join-Path $fixture 'pa1_acl_probe.ps1'
    function Run([int]$i,[string]$label,[bool]$peer) {
        $a=$accounts[$i];$log=Join-Path $Work "$label.log"
        Invoke-NativeProfileProbe -User $a.Name -Password $secrets[$i] -Sid $a.SID.Value -Probe $probe -Log $log -Timeout 120000
        $text=Get-Content -LiteralPath $log -Raw
        if (!$text.Contains("PA1_ACL_PASS SID=$($a.SID.Value)") -or ($peer -and !$text.Contains("PA1_PEER_ISOLATION_PASS SID=$($a.SID.Value)"))) { throw "Missing proof markers: $label" }
    }
    for ($i=0;$i -lt 2;$i++) {
        $name='ZvxPA'+[Guid]::NewGuid().ToString('N').Substring(0,10)
        $secret=ConvertTo-SecureString ('Za!9'+[Guid]::NewGuid().ToString('N')) -AsPlainText -Force
        $a=New-LocalUser -Name $name -Password $secret -Description 'Ephemeral P-A.1 ACL proof'
        $accounts+=@($a);$secrets+=@($secret)
        $users=Get-LocalGroup -SID 'S-1-5-32-545'
        if (!(Get-LocalGroupMember -Group $users.Name | Where-Object {$_.SID -eq $a.SID})) { Add-LocalGroupMember -Group $users.Name -Member $a }
        if ($i -eq 1) { @{sid=$accounts[0].SID.Value;path=$paths[0]} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $fixture 'peer.json') -Encoding utf8 }
        Run $i "pa1-standard-$i" ($i -eq 1)
        $p=(Get-ItemProperty -LiteralPath ('HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\'+$a.SID.Value) -Name ProfileImagePath).ProfileImagePath
        $data=Join-Path ([Environment]::ExpandEnvironmentVariables($p)) 'AppData\Local\ZEUVORYX\ClamAV'
        foreach ($leaf in @('database','logs','temp')) {
            if ([IO.File]::ReadAllText((Join-Path (Join-Path $data $leaf) 'pa1-acl-proof.txt')) -cne $a.SID.Value) { throw 'Peer proof marker absent or unexpected' }
        }
        $paths+=@($data)
    }
    @{sid=$accounts[1].SID.Value;path=$paths[1]} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $fixture 'peer.json') -Encoding utf8
    Run 0 'pa1-standard-0-reverse' $true
    $proof.standard_sids=@($accounts | ForEach-Object {$_.SID.Value})
    $proof.mutual_isolation=$true
    $proof.status='PASS_PA1_ACL_ISOLATION'
    Save
} catch { $proof.status='FAIL';$proof.error=$_.Exception.Message;Save;throw }
finally {
    foreach ($a in $accounts) { Remove-LocalUser -SID $a.SID }
    if (Test-Path -LiteralPath $fixture) { Remove-Item -LiteralPath $fixture -Recurse -Force }
}
