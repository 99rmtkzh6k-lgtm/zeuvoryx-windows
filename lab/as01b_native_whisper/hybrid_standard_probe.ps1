param([Parameter(Mandatory=$true)][string]$ExpectedSid)
$ErrorActionPreference = 'Stop'
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if ($identity.User.Value -cne $ExpectedSid -or $identity.IsSystem -or $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Not the expected standard token' }
Write-Host "HYBRID_STANDARD_TOKEN_PASS SID=$ExpectedSid"
$env:ZEUS_HYBRID_FIXTURES = Join-Path $PSScriptRoot 'fixtures'
Set-Location -LiteralPath $PSScriptRoot
& (Join-Path $PSScriptRoot 'hybrid.test.exe') '-test.v' '-test.run=^TestZeusHybridStandardLAB$' '-test.timeout=240s'
exit $LASTEXITCODE
