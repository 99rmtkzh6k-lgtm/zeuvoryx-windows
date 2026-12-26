param(
    [Parameter(Mandatory=$false)][string]$Installer,
    [Parameter(Mandatory=$false)][string]$Evidence,
    [switch]$SelfTest
)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -cne 'true' -or $env:RUNNER_OS -cne 'Windows') { throw 'CI-only cancellation proof' }
if (!$SelfTest -and (!$Installer -or !$Evidence)) { throw 'Installer and evidence paths required' }
if (!$SelfTest) {
$root = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
if (Test-Path -LiteralPath $root) { throw 'Cancellation proof requires an absent product root' }
$reg = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\ZEUVORYX.Desktop.AS00.LAB_is1'
$shortcut = Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'ZEUVORYX SHIELD LAB.lnk'
if ((Test-Path -LiteralPath $reg) -or (Test-Path -LiteralPath $shortcut)) { throw 'Cancellation proof requires no preexisting registration or shortcut' }
$proof = [ordered]@{ scope='actual setup UI cancellation before installation'; status='STARTED'; release_authorized=$false }
}
function Save-Proof { $proof | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $Evidence -Encoding utf8 }
if (!$SelfTest) { Save-Proof }
# No other process/window is eligible. Use Win32 as independent observation
# because UI Automation alone failed in run 51944613996.
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class ZvxCancelNative {
  public class Item {
    public long Handle; public long Parent; public int Pid; public int Session;
    public string ClassName; public string Text; public bool Enabled; public bool Visible;
  }
  private delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] private static extern bool EnumWindows(EnumProc f, IntPtr l);
  [DllImport("user32.dll")] private static extern bool EnumChildWindows(IntPtr p, EnumProc f, IntPtr l);
  [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr h, out uint p);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern int GetClassName(IntPtr h, StringBuilder t, int n);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern int GetWindowText(IntPtr h, StringBuilder t, int n);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern IntPtr SendMessageTimeout(IntPtr h, uint m, IntPtr w, StringBuilder l, uint f, uint ms, out UIntPtr r);
  [DllImport("user32.dll", EntryPoint="PostMessageW", SetLastError=true)] private static extern bool PostClick(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll")] private static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] private static extern bool IsWindowEnabled(IntPtr h);
  [DllImport("user32.dll")] private static extern bool IsChild(IntPtr p, IntPtr h);
  [DllImport("kernel32.dll")] private static extern bool ProcessIdToSessionId(uint p, out uint s);
  private static Item Read(IntPtr h, IntPtr parent) {
    uint pid, sid; GetWindowThreadProcessId(h,out pid); ProcessIdToSessionId(pid,out sid);
    var cls=new StringBuilder(256); GetClassName(h,cls,cls.Capacity);
    var txt=new StringBuilder(2048);
    if(parent==IntPtr.Zero) GetWindowText(h,txt,txt.Capacity);
    else { UIntPtr ignored; SendMessageTimeout(h,0x000D,(IntPtr)txt.Capacity,txt,2,150,out ignored); }
    return new Item {Handle=h.ToInt64(),Parent=parent.ToInt64(),Pid=(int)pid,Session=(int)sid,ClassName=cls.ToString(),Text=txt.ToString(),Enabled=IsWindowEnabled(h),Visible=IsWindowVisible(h)};
  }
  public static Item[] Snapshot(int[] pids) {
    var set=new HashSet<int>(pids); var list=new List<Item>();
    EnumWindows((h,l)=> {
      uint p; GetWindowThreadProcessId(h,out p);
      if(!set.Contains((int)p)) return true;
      var top=Read(h,IntPtr.Zero); list.Add(top);
      if(!top.Visible) return true;
      EnumChildWindows(h,(c,unused)=>{
        uint cp; GetWindowThreadProcessId(c,out cp);
        if(set.Contains((int)cp)) list.Add(Read(c,h)); return true;
      },IntPtr.Zero);
      return true;
    },IntPtr.Zero);
    return list.ToArray();
  }
  public static bool Click(Item item, int[] pids) {
    uint pid; var h=new IntPtr(item.Handle); var parent=new IntPtr(item.Parent);
    GetWindowThreadProcessId(h,out pid);
    if(item.Parent==0 || item.Pid!=(int)pid || Array.IndexOf(pids,(int)pid)<0 || !IsChild(parent,h)) return false;
    var current=Read(h,parent);
    if(!current.Enabled || !current.Visible || current.Text!=item.Text ||
       current.ClassName.IndexOf("button",StringComparison.OrdinalIgnoreCase)<0) return false;
    return PostClick(h,0x00F5,IntPtr.Zero,IntPtr.Zero);
  }
}
'@
function Get-LabelKind([string]$Text) {
    $value = $Text.Replace('&','').Trim()
    if ($value -in @('No',('N' + [char]227 + 'o'))) { return 'NO' }
    if ($value -in @('Cancel','Cancelar')) { return 'CANCEL' }
    if ($value -in @('Yes','Sim')) { return 'YES' }
    return 'OTHER'
}
function Test-Confirmation([string]$Text) {
    # Confirmation must explicitly refer to canceling/exiting setup.
    return ($Text -match '(?i)\b(cancel\w*|exit|quit|sair|sa[íi]da|encerrar|abandon\w*)\b')
}
# Self test is a real Win32 fixture, not an installer approval.
if ($SelfTest) {
    foreach ($pair in @(@('No','NO'),@(('N' + [char]227 + 'o'),'NO'),@('&Cancelar','CANCEL'),@('Sim','YES'),@('Install','OTHER'),@('Next','OTHER'),@('Cancelamento','OTHER'))) {
        if ((Get-LabelKind $pair[0]) -cne $pair[1]) { throw 'Cancellation label policy fixture failed' }
    }
    if (!(Test-Confirmation 'Deseja sair da instalacao?') -or (Test-Confirmation 'Install now?')) { throw 'Confirmation policy fixture failed' }
    Add-Type -AssemblyName System.Windows.Forms
    $form = New-Object Windows.Forms.Form
    $form.Text = 'AS00 isolated automation fixture'
    $button = New-Object Windows.Forms.Button
    $button.Text = 'No'
    $button.Add_Click({ $script:fixtureClicked = $true })
    $form.Controls.Add($button)
    $script:fixtureClicked = $false
    try {
        $form.Show()
        [Windows.Forms.Application]::DoEvents()
        $rows = @([ZvxCancelNative]::Snapshot(@($PID)))
        $target = @($rows | Where-Object { $_.Handle -eq $button.Handle.ToInt64() -and $_.Visible -and $_.Enabled -and (Get-LabelKind $_.Text) -eq 'NO' })
        if ($target.Count -ne 1 -or ![ZvxCancelNative]::Click($target[0], @($PID))) { throw 'Native cancel fixture could not invoke actual button' }
        [Windows.Forms.Application]::DoEvents()
        if (!$script:fixtureClicked) { throw 'Native cancel fixture did not deliver click' }
        Write-Host 'AS00_CANCEL_NATIVE_FIXTURE_PASS'
    } finally { $form.Close(); $form.Dispose() }
    exit 0
}
$proof.runner_session = (Get-Process -Id $PID).SessionId
$proof.user_interactive = [Environment]::UserInteractive
$proof.snapshots = @()
$proof.clicks = @()
$proof.setup_log_exists = $false
# Keep the exact installer and command line; never click Next or Install.
$log = Join-Path (Split-Path $Evidence) 'cancel.log'
$p = Start-Process -FilePath $Installer -ArgumentList @('/LANG=brazilianportuguese','/NORESTART',('/LOG="' + $log + '"')) -PassThru
$owned = [System.Collections.Generic.HashSet[int]]::new()
[void]$owned.Add($p.Id)
$cancelRequested = $false
$negativeInvoked = $false
$buttonType = [System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::Button)
try {
    $deadline = [DateTime]::UtcNow.AddSeconds(90)
    $lastSnapshot = ''
    while (!$p.HasExited -and [DateTime]::UtcNow -lt $deadline) {
        $rows = @(Get-CimInstance Win32_Process)
        do {
            $previous = $owned.Count
            foreach ($r in $rows) { if ($owned.Contains([int]$r.ParentProcessId)) { [void]$owned.Add([int]$r.ProcessId) } }
        } while ($owned.Count -ne $previous)
        $ids = [int[]]@($owned)
        $native = @([ZvxCancelNative]::Snapshot($ids))
        $uia = @()
        $windows = [System.Windows.Automation.AutomationElement]::RootElement.FindAll([System.Windows.Automation.TreeScope]::Children,[System.Windows.Automation.Condition]::TrueCondition)
        foreach ($window in $windows) {
            try {
                if (!$owned.Contains($window.Current.ProcessId)) { continue }
                $buttons = $window.FindAll([System.Windows.Automation.TreeScope]::Descendants,$buttonType)
                $names = @($buttons | ForEach-Object { $_.Current.Name })
                $uia += [ordered]@{pid=$window.Current.ProcessId;title=$window.Current.Name;buttons=$names}
            } catch [System.Windows.Automation.ElementNotAvailableException] { continue }
        }
        $snapshot = [ordered]@{processes=@($rows | Where-Object { $owned.Contains([int]$_.ProcessId) } | Select-Object ProcessId,ParentProcessId,Name,SessionId);native=$native;uia=$uia;log_exists=(Test-Path -LiteralPath $log)}
        $fingerprint = $snapshot | ConvertTo-Json -Depth 6 -Compress
        if ($fingerprint -cne $lastSnapshot -and $proof.snapshots.Count -lt 35) {
            $proof.snapshots += $snapshot
            $lastSnapshot = $fingerprint
            Save-Proof
        }
        if (!$negativeInvoked) {
            foreach ($top in @($native | Where-Object { $_.Parent -eq 0 -and $_.Visible })) {
                $children = @($native | Where-Object { $_.Parent -eq $top.Handle -and $_.Visible })
                $context = (($top.Text) + ' ' + (($children | Where-Object { $_.ClassName -notmatch 'button' } | ForEach-Object { $_.Text }) -join ' '))
                $targets = @($children | Where-Object { $_.Enabled -and $_.ClassName -match 'button' -and (Get-LabelKind $_.Text) -eq 'NO' -and !$cancelRequested })
                if ($targets.Count -eq 0 -and !$cancelRequested) {
                    $targets = @($children | Where-Object { $_.Enabled -and $_.ClassName -match 'button' -and (Get-LabelKind $_.Text) -eq 'CANCEL' })
                }
                if ($cancelRequested -and (Test-Confirmation $context)) {
                    $targets = @($children | Where-Object { $_.Enabled -and $_.ClassName -match 'button' -and (Get-LabelKind $_.Text) -eq 'YES' })
                }
                if ($targets.Count -ne 1) { continue }
                $target = $targets[0]
                $kind = Get-LabelKind $target.Text
                if (![ZvxCancelNative]::Click($target,$ids)) { continue }
                $proof.clicks += [ordered]@{method='native';kind=$kind;button=$target.Text;window=$top.Text;pid=$target.Pid}
                if ($kind -eq 'CANCEL') { $cancelRequested = $true }
                else { $negativeInvoked = $true }
                Save-Proof
                break
            }
        }
        # Some controls expose only an accessibility provider, not an HWND.
        # In that case accept only the actual negative button before any cancel.
        if (!$negativeInvoked -and !$cancelRequested) {
            foreach ($window in $windows) {
                try {
                    if (!$owned.Contains($window.Current.ProcessId)) { continue }
                    $buttons = $window.FindAll([System.Windows.Automation.TreeScope]::Descendants,$buttonType)
                    foreach ($button in $buttons) {
                        if ((Get-LabelKind $button.Current.Name) -ne 'NO' -or !$button.Current.IsEnabled) { continue }
                        $name = $button.Current.Name
                        $title = $window.Current.Name
                        $windowPid = $window.Current.ProcessId
                        $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
                        $proof.clicks += [ordered]@{method='UIA';kind='NO';button=$name;window=$title;pid=$windowPid}
                        $negativeInvoked = $true
                        Save-Proof
                        break
                    }
                } catch [System.Windows.Automation.ElementNotAvailableException] { continue }
                if ($negativeInvoked) { break }
            }
        }
        $p.Refresh()
        if (!$p.HasExited) { Start-Sleep -Milliseconds 250 }
    }
    if (!$negativeInvoked -and !$cancelRequested) { throw 'Neither UIA nor Win32 could invoke actual setup cancellation' }
    if (!$p.WaitForExit(20000)) { throw 'Setup did not exit after actual cancellation' }
    $proof.exit_code = $p.ExitCode
    $proof.setup_log_exists = Test-Path -LiteralPath $log
    $proof.residual_root = Test-Path -LiteralPath $root
    $proof.residual_registration = Test-Path -LiteralPath $reg
    $proof.residual_shortcut = Test-Path -LiteralPath $shortcut
    $remaining = @($ids | Where-Object { $_ -ne $p.Id -and (Get-Process -Id $_ -ErrorAction SilentlyContinue) })
    $proof.remaining_child_processes = $remaining
    if ($p.ExitCode -ne 2 -or $proof.residual_root -or $proof.residual_registration -or $proof.residual_shortcut -or $remaining.Count -ne 0) { throw 'Pre-install cancellation exit code or residual state differs' }
    $proof.status = 'PASS_CANCEL_BEFORE_INSTALL'
    Save-Proof
} catch {
    $proof.status = 'FAIL'
    $proof.error = $_.Exception.Message
    $proof.setup_log_exists = Test-Path -LiteralPath $log
    Save-Proof
    throw
} finally {
    # A forced termination is only failure cleanup, never an acceptance result.
    if (!$p.HasExited) { $p.Kill(); $p.WaitForExit() }
    $p.Dispose()
}
