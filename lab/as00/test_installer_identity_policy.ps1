$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'installer_identity_policy.ps1')
$expected = 'Leonardo A Botelho'
$version = '3.0.27.0'
$observed = Get-Content -LiteralPath (Join-Path $PSScriptRoot '..\..\docs\LAB327-AS00-installer-identity-observation.json') -Raw | ConvertFrom-Json
$cases = @(
    @{name='real direct .NET observation'; v=$observed.identity.direct_dotnet.binary_file_version; c=$observed.identity.direct_dotnet.company; ok=$true},
    @{name='real PowerShell observation'; v=$observed.identity.powershell_adapter.binary_file_version; c=$observed.identity.powershell_adapter.company; ok=$true},
    @{name='exact name'; v=$version; c=$expected; ok=$true},
    @{name='one ASCII trailing space'; v=$version; c=($expected + ' '); ok=$true},
    @{name='different ASCII padding length'; v=$version; c=($expected + (' ' * 5)); ok=$true},
    @{name='wrong version'; v='3.0.26.0'; c=$expected; ok=$false},
    @{name='text version padding not accepted'; v=($version + ' '); c=$expected; ok=$false},
    @{name='wrong company'; v=$version; c='Another publisher'; ok=$false},
    @{name='case mismatch'; v=$version; c='leonardo A Botelho'; ok=$false},
    @{name='leading space'; v=$version; c=(' ' + $expected); ok=$false},
    @{name='extra internal space'; v=$version; c='Leonardo  A Botelho'; ok=$false},
    @{name='suffix name'; v=$version; c=($expected + ' Inc '); ok=$false},
    @{name='tab'; v=$version; c=($expected + [char]9); ok=$false},
    @{name='line feed'; v=$version; c=($expected + [char]10); ok=$false},
    @{name='nonbreaking space'; v=$version; c=($expected + [char]0x00A0); ok=$false},
    @{name='zero width space'; v=$version; c=($expected + [char]0x200B); ok=$false},
    @{name='embedded null'; v=$version; c=($expected + [char]0 + ' '); ok=$false},
    @{name='missing company'; v=$version; c=$null; ok=$false},
    @{name='only spaces'; v=$version; c='   '; ok=$false}
)
foreach ($case in $cases) {
    $actual = Test-AS00InstallerIdentity -BinaryVersion $case.v -Company $case.c
    if ($actual -isnot [bool] -or $actual -ne $case.ok) { throw "Identity fixture '$($case.name)' expected $($case.ok) but got $actual" }
    Write-Host "PASS: $($case.name)"
}
Write-Host "AS00_IDENTITY_POLICY_PASS $($cases.Count)/$($cases.Count)"
