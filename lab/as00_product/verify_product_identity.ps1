param(
    [Parameter(Mandatory=$true)][string]$Installer,
    [Parameter(Mandatory=$true)][string]$Evidence
)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\as00\installer_identity_policy.ps1')
$path = (Resolve-Path -LiteralPath $Installer).Path
# Query the Microsoft API explicitly, not formatted Explorer/PowerShell output.
function Get-Identity($v) {
    $binary = '{0}.{1}.{2}.{3}' -f $v.FileMajorPart,$v.FileMinorPart,$v.FileBuildPart,$v.FilePrivatePart
    [ordered]@{
        binary_file_version = $binary
        text_file_version = $v.FileVersion
        company = $v.CompanyName
        product_version = $v.ProductVersion
        product_name = $v.ProductName
        company_chars = if ($null -eq $v.CompanyName) { @() } else { @($v.CompanyName.ToCharArray() | ForEach-Object { [int]$_ }) }
    }
}
$direct = Get-Identity ([System.Diagnostics.FileVersionInfo]::GetVersionInfo($path))
$adapter = Get-Identity ((Get-Item -LiteralPath $path).VersionInfo)
$directAccepted = Test-AS00InstallerIdentity -BinaryVersion $direct.binary_file_version -Company $direct.company
$adapterAccepted = Test-AS00InstallerIdentity -BinaryVersion $adapter.binary_file_version -Company $adapter.company
$accepted = $directAccepted -and $adapterAccepted
$record = [ordered]@{
    scope = 'full product LAB compiled installer, before execution'
    expected = [ordered]@{binary_file_version='3.0.27.0'; company='Leonardo A Botelho'}
    sha256 = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
    bytes = (Get-Item -LiteralPath $path).Length
    direct_dotnet = $direct
    powershell_adapter = $adapter
    comparison = 'ordinal exact binary version and company after ASCII U+0020 right padding only'
    direct_accepted = $directAccepted
    adapter_accepted = $adapterAccepted
    result = if ($accepted) { 'PASS' } else { 'FAIL' }
}
# Always retain actual values, even if the strict identity gate fails.
$json = $record | ConvertTo-Json -Depth 8
$json | Set-Content -LiteralPath $Evidence -Encoding utf8
Write-Host $json
if (!$accepted) { throw "AS00 installer identity mismatch: binary='$($direct.binary_file_version)' company='$($direct.company)'" }
Write-Host 'AS00_INSTALLER_IDENTITY_PASS'
