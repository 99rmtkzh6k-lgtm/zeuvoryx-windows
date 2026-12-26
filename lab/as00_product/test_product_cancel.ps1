param(
    [Parameter(Mandatory=$true)][string]$Installer,
    [Parameter(Mandatory=$true)][string]$Evidence
)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'CI-only cancellation proof' }
$root = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
if (Test-Path -LiteralPath $root) { throw 'Cancellation proof requires an absent product root' }
$reg = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$shortcut = Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'ZEUVORYX SHIELD LAB.lnk'
if ((Test-Path -LiteralPath $reg) -or (Test-Path -LiteralPath $shortcut)) { throw 'Cancellation proof requires no preexisting registration or shortcut' }
$proof = [ordered]@{ scope='actual setup UI cancellation before installation'; status='STARTED'; release_authorized=$false }
function Save-Proof { $proof | ConvertTo-Json | Set-Content -LiteralPath $Evidence -Encoding utf8 }
Save-Proof
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
# Inno startup prompt asks for consent. Invoke only the negative button of
# a window owned by this exact setup process or one of its descendants.
$p = Start-Process -FilePath $Installer -ArgumentList @('/LANG=brazilianportuguese','/NORESTART',('/LOG="' + (Join-Path (Split-Path $Evidence) 'cancel.log') + '"')) -PassThru
$owned = [System.Collections.Generic.HashSet[int]]::new()
[void]$owned.Add($p.Id)
try {
    $deadline = [DateTime]::UtcNow.AddSeconds(45)
    $clicked = $false
    $no = 'N' + [char]227 + 'o'
    $buttonType = [System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::Button)
    while (!$p.HasExited -and [DateTime]::UtcNow -lt $deadline -and !$clicked) {
        $rows = @(Get-CimInstance Win32_Process)
        do {
            $previous = $owned.Count
            foreach ($r in $rows) { if ($owned.Contains([int]$r.ParentProcessId)) { [void]$owned.Add([int]$r.ProcessId) } }
        } while ($owned.Count -ne $previous)
        $windows = [System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,[System.Windows.Automation.Condition]::TrueCondition)
        foreach ($window in $windows) {
            try {
                if (!$owned.Contains($window.Current.ProcessId)) { continue }
                $buttons = $window.FindAll([System.Windows.Automation.TreeScope]::Descendants,$buttonType)
                foreach ($button in $buttons) {
                    $name = $button.Current.Name.Replace('&','').Trim()
                    if (($name -cne $no -and $name -cne 'No') -or !$button.Current.IsEnabled) { continue }
                    $invoke = $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
                    $proof.prompt_window = $window.Current.Name
                    $proof.negative_button = $name
                    $invoke.Invoke()
                    $clicked = $true
                    break
                }
            } catch [System.Windows.Automation.ElementNotAvailableException] { continue }
            if ($clicked) { break }
        }
        if (!$clicked) { Start-Sleep -Milliseconds 200 }
        $p.Refresh()
    }
    if (!$clicked) { throw 'Could not observe and invoke the actual setup negative-consent button' }
    if (!$p.WaitForExit(20000)) { throw 'Setup did not exit after negative consent' }
    $proof.exit_code = $p.ExitCode
    # Official Inno exit code 2: declined startup prompt or canceled before installation.
    if ($p.ExitCode -ne 2 -or (Test-Path -LiteralPath $root) -or (Test-Path -LiteralPath $reg) -or (Test-Path -LiteralPath $shortcut)) { throw 'Pre-install cancellation exit code or residual state differs' }
    $proof.status = 'PASS_CANCEL_BEFORE_INSTALL'
    Save-Proof
} catch {
    $proof.status = 'FAIL'
    $proof.error = $_.Exception.Message
    Save-Proof
    throw
} finally {
    if (!$p.HasExited) { $p.Kill(); $p.WaitForExit() }
    $p.Dispose()
}
