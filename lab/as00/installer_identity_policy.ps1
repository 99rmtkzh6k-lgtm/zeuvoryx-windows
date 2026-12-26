# AS-00 identity comparison: only observed ASCII padding at the end of
# the CompanyName resource is insignificant. Never trim binary versions,
# leading/internal spaces, Unicode whitespace or embedded characters.
function Test-AS00InstallerIdentity {
    param([string]$BinaryVersion, [AllowNull()][AllowEmptyString()][string]$Company)
    if ([string]::IsNullOrEmpty($Company)) { return $false }
    $canonical = $Company.TrimEnd([char[]]@([char]32))
    return ([string]::Equals($BinaryVersion, '3.0.27.0', [System.StringComparison]::Ordinal) -and
            [string]::Equals($canonical, 'Leonardo A Botelho', [System.StringComparison]::Ordinal))
}
