# Isolated Windows CI: UI Automation only, no CDP or debugging flags.
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class ZvxAS01Memory {
    [StructLayout(LayoutKind.Sequential)]
    public struct Status {
        public uint Length, Load;
        public ulong Total, Available, TotalPage, AvailablePage, TotalVirtual, AvailableVirtual, AvailableExtendedVirtual;
    }
    [DllImport("kernel32.dll", SetLastError=true)]
    static extern bool GlobalMemoryStatusEx(ref Status status);
    public static Status Read() {
        Status status = new Status();
        status.Length = (uint)Marshal.SizeOf(typeof(Status));
        if (!GlobalMemoryStatusEx(ref status)) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
        return status;
    }
}
'@
function Find-AS01Control($Root,[string]$Id,[string[]]$Names,$Type) {
    # Use a fresh full descendant query as proved by run 51980456004.
    $nodes = $Root.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
    if ($Id) {
        $match = @($nodes | Where-Object { $_.Current.AutomationId -ceq $Id -and $_.Current.ControlType -eq $Type })
        if ($match.Count -eq 1) { return $match[0] }
        if ($match.Count -gt 1) { throw "AS01 duplicate automation id: $Id" }
    }
    foreach ($name in $Names) {
        $match = @($nodes | Where-Object { $_.Current.Name -ceq $name -and $_.Current.ControlType -eq $Type })
        if ($match.Count -eq 1) { return $match[0] }
        if ($match.Count -gt 1) { throw "AS01 ambiguous accessible name: $name" }
    }
    return $null
}
function Wait-AS01([scriptblock]$Read,[int]$Seconds,[string]$Label) {
    $end = [DateTime]::UtcNow.AddSeconds($Seconds)
    do {
        try {
            $value = & $Read
            if ($value) { return $value }
        } catch [System.Windows.Automation.ElementNotAvailableException] {}
        Start-Sleep -Milliseconds 250
    } while ([DateTime]::UtcNow -lt $end)
    throw "AS01 UI Automation timeout: $Label"
}
function Invoke-AS01Control($Control) {
    if (!$Control.Current.IsEnabled) { throw 'AS01 target disabled' }
    $pattern = $null
    if (!$Control.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pattern)) { throw 'AS01 InvokePattern unavailable' }
    $pattern.Invoke()
}
function Set-AS01Value($Root,[string]$Id,[string[]]$Names,[string]$Value) {
    $target = Wait-AS01 {
        $control = Find-AS01Control $Root $Id $Names ([System.Windows.Automation.ControlType]::Edit)
        if ($control -and $control.Current.IsEnabled) {
            $p = $null
            if ($control.TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$p) -and !$p.Current.IsReadOnly) { @{ pattern=$p } }
        }
    } 15 "writable edit $Id"
    $target.pattern.SetValue($Value)
    $watch = [Diagnostics.Stopwatch]::StartNew()
    $null = Wait-AS01 {
        $fresh = Find-AS01Control $Root $Id $Names ([System.Windows.Automation.ControlType]::Edit)
        $p = $null
        if ($fresh -and $fresh.TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$p) -and $p.Current.Value -ceq $Value) { $true }
    } 5 "fresh readback $Id (one write, no retry)"
    Write-Host "AS01_UIA_VALUE_CONFIRMED id=$Id elapsed_ms=$($watch.ElapsedMilliseconds)"
}
function Invoke-AS01Target($Root,[string]$Id,[string[]]$Names) {
    $target = Wait-AS01 {
        $control = Find-AS01Control $Root $Id $Names ([System.Windows.Automation.ControlType]::Button)
        if ($control -and $control.Current.IsEnabled) {
            $p = $null
            if ($control.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$p)) { $control }
        }
    } 15 "enabled button $Id"
    Invoke-AS01Control $target
}
function Expand-AS01Target($Root,[string]$Id) {
    # A disclosure button with aria-expanded exposes ExpandCollapse, not Invoke.
    # The installed control's exact ID and pattern are confirmed by run 51982499800.
    $target = Wait-AS01 {
        $control = Find-AS01Control $Root $Id @() ([System.Windows.Automation.ControlType]::Button)
        $p = $null
        if ($control -and $control.Current.IsEnabled -and $control.TryGetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern,[ref]$p)) { @{ pattern=$p } }
    } 15 "expandable button $Id"
    $state = $target.pattern.Current.ExpandCollapseState
    if ($state -ne [System.Windows.Automation.ExpandCollapseState]::Collapsed) { throw "AS01 unexpected initial expansion state for $Id : $state" }
    $target.pattern.Expand()
    $null = Wait-AS01 {
        $fresh = Find-AS01Control $Root $Id @() ([System.Windows.Automation.ControlType]::Button)
        $p = $null
        if ($fresh -and $fresh.TryGetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern,[ref]$p) -and $p.Current.ExpandCollapseState -eq [System.Windows.Automation.ExpandCollapseState]::Expanded) { $true }
    } 5 "fresh expanded-state readback $Id"
    Write-Host "AS01_UIA_EXPANDED id=$Id method=ExpandCollapse"
}
function Read-AS01Text($Root) {
    $nodes = $Root.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
    $values = [Collections.Generic.List[string]]::new()
    foreach ($node in $nodes) {
        if ($node.Current.Name) { $values.Add($node.Current.Name) }
        if ($node.Current.ControlType -eq [System.Windows.Automation.ControlType]::Document) {
            $p = $null
            if ($node.TryGetCurrentPattern([System.Windows.Automation.TextPattern]::Pattern,[ref]$p)) { $values.Add($p.DocumentRange.GetText(32000)) }
        }
    }
    return ($values -join [Environment]::NewLine)
}
function Write-AS01ElementDiagnostic($Control,[string]$Label) {
    try {
        $c = $Control.Current
        $patterns = @($Control.GetSupportedPatterns() | ForEach-Object { $_.ProgrammaticName })
        $record = [ordered]@{ label=$Label; hwnd=$c.NativeWindowHandle; pid=$c.ProcessId; name=$c.Name; automation_id=$c.AutomationId; class=$c.ClassName; type=$c.ControlType.ProgrammaticName; enabled=$c.IsEnabled; patterns=$patterns }
        Write-Host ('AS01_UIA_ELEMENT ' + ($record | ConvertTo-Json -Compress -Depth 4))
    } catch { Write-Host "AS01_UIA_ELEMENT_UNAVAILABLE label=$Label error=$($_.Exception.Message)" }
}
function Write-AS01TreeDiagnostic($Root) {
    try {
        $nodes = $Root.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
        Write-Host "AS01_UIA_TREE_COUNT=$($nodes.Count)"
        for ($i=0; $i -lt [Math]::Min(40,$nodes.Count); $i++) { Write-AS01ElementDiagnostic $nodes[$i] "descendant-$i" }
    } catch { Write-Host "AS01_UIA_TREE_UNAVAILABLE error=$($_.Exception.Message)" }
}
function Confirm-AS01UiaFixture([IntPtr]$Hwnd,[string]$HandleReceipt) {
    $root = [System.Windows.Automation.AutomationElement]::FromHandle($Hwnd)
    $record = Wait-AS01 {
        if (Test-Path -LiteralPath $HandleReceipt -PathType Leaf) {
            try {
                $r = Get-Content -LiteralPath $HandleReceipt -Raw | ConvertFrom-StringData
                if ($r.Count -eq 2 -and $r.ContainsKey('pid') -and $r.ContainsKey('root')) { $r }
            } catch {}
        }
    } 35 'WebView2 fixture ready receipt'
    [uint32]$pidActual = 0
    $thread = [ZvxWindowObservation]::GetWindowThreadProcessId($Hwnd,[ref]$pidActual)
    if ($thread -eq 0 -or [long]$record.root -ne $Hwnd.ToInt64() -or [uint32]$record.pid -ne $pidActual) { throw 'AS01 WebView2 fixture root receipt mismatch' }
    $eventPath = $HandleReceipt + '.event'
    if (Test-Path -LiteralPath $eventPath) { throw 'Unexpected event before fixture interaction' }
    $value = 'ZVX_ACTION_' + [Guid]::NewGuid().ToString('N')
    if (Find-AS01Control $root 'diagEdit' @() ([System.Windows.Automation.ControlType]::Edit)) { throw 'Fixture edit visible before expansion' }
    Expand-AS01Target $root 'diagToggle'
    Set-AS01Value $root 'diagEdit' @() $value
    if (Test-Path -LiteralPath $eventPath) { throw 'Unexpected event before fixture invocation' }
    Invoke-AS01Target $root 'diagButton' @()
    $event = Wait-AS01 {
        if (Test-Path -LiteralPath $eventPath -PathType Leaf) {
            try { Get-Content -LiteralPath $eventPath -Raw | ConvertFrom-Json } catch {}
        }
    } 10 'WebView2 fixture DOM event receipt'
    if ($event.value -cne $value -or $event.result -cne ('ZVX_UIA_WEBVIEW_RESULT:' + $value) -or $event.pid -ne $pidActual) { throw 'AS01 fixture actual DOM/Go receipt mismatch' }
    Write-Host "AS01A_UIA_FIXTURE_PASS method=UIA value=$($event.value) result=$($event.result) pid=$pidActual"
}
function Get-AS01Policy($Memory) {
    if ($Memory.Total -ge 15GB -and $Memory.Available -ge 6GB) { return 'complete' }
    if ($Memory.Total -ge 7GB -and $Memory.Available -ge 3GB) { return 'balanced' }
    return 'eco'
}
function Confirm-AS01InstalledConversation([IntPtr]$Hwnd) {
    $root = [System.Windows.Automation.AutomationElement]::FromHandle($Hwnd)
    $buttonType = [System.Windows.Automation.ControlType]::Button
    $null = Wait-AS01 { Find-AS01Control $root 'zCompanionToggle' @('Conversar','Talk') $buttonType } 25 'actual Zeus toggle'
    # First-opening overlay can exist on a fresh profile. Dismiss its own explicit button only.
    $intro = Find-AS01Control $root '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
    if ($intro) { Invoke-AS01Control $intro }
    Expand-AS01Target $root 'zCompanionToggle'
    Set-AS01Value $root 'zCompanionName' @('Como devo chamar você?','What should I call you?','¿Cómo debo llamarte?') 'LAB AS01A'
    Invoke-AS01Target $root 'zCompanionUse' @('Continuar','Continue')
    $questionNames = @('Converse com Zeus','Ask about a feature','Pregunta sobre una función')
    $ask = Wait-AS01 { Find-AS01Control $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar') $buttonType } 10 'ask button'
    $language = switch ($ask.Current.Name) { 'Ask' {'en'} 'Preguntar' {'es'} 'Perguntar' {'pt'} default { throw "AS01 unexpected locale: $($ask.Current.Name)" } }
    $prompts = (@{
        pt=@('Qual é a capital do Brasil?','Escreva uma saudação curta e amigável em português.','Criação local não verificada','A geração local não está disponível agora')
        en=@('What is the capital of Brazil?','Write a short and friendly greeting in English.','Unverified local creation','Local generation is unavailable now')
        es=@('¿Cuál es la capital de Brasil?','Escribe un saludo breve y amable en español.','Creación local no verificada','La generación local no está disponible ahora')
    })[$language]
    Set-AS01Value $root 'zCompanionQuestion' $questionNames $prompts[0]
    Invoke-AS01Target $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar')
    $fact = Wait-AS01 {
        $text = Read-AS01Text $root
        if ($text.Contains($prompts[0]) -and $text -match '(?i)Bras[ií]lia' -and $text.Contains('https://www.ibge.gov.br/biblioteca/visualizacao/livros/liv64824_transparencia_mapa_limite_uf.pdf')) { $text }
    } 15 'verified fact and exact source'
    Write-Host "AS01A_INSTALLED_TEXT_PASS language=$language fact=Brasilia source=IBGE"
    $before = [ZvxAS01Memory]::Read()
    Set-AS01Value $root 'zCompanionQuestion' $questionNames $prompts[1]
    Invoke-AS01Target $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar')
    $creation = Wait-AS01 {
        $text = Read-AS01Text $root
        if (($text.Contains($prompts[2]) -and $text.Contains('unverified-local-generation')) -or $text.Contains($prompts[3])) { $text }
    } 45 'real generation or explicit resource fallback'
    $after = [ZvxAS01Memory]::Read()
    $firstPolicy = Get-AS01Policy $before
    $lastPolicy = Get-AS01Policy $after
    Write-Host "AS01A_RESOURCE_OBSERVED total=$($before.Total) available_before=$($before.Available) available_after=$($after.Available) profiles=$firstPolicy,$lastPolicy"
    if ($creation.Contains($prompts[2]) -and $creation.Contains('unverified-local-generation')) {
        # Actual production UIA only: require the question and a nonempty answer after the label.
        if (!$creation.Contains($prompts[1]) -or $creation -notmatch ('(?s)' + [regex]::Escape($prompts[2]) + '[^\r\n]{0,140}\.\s+\S+')) { throw 'AS01 generated response not observed in accessibility text' }
        $excerpt = [regex]::Match($creation,('(?s)' + [regex]::Escape($prompts[2]) + '[^\r\n]{0,700}')).Value
        Write-Host ("AS01A_INSTALLED_GENERATION_PASS profiles=$firstPolicy,$lastPolicy response_accessibility=" + $excerpt)
    } elseif ($creation.Contains($prompts[3]) -and $firstPolicy -eq 'eco' -and $lastPolicy -eq 'eco') {
        # Both eligible models must be in this installer; ECO still fails closed.
        Write-Host "AS01A_INSTALLED_RESOURCE_FALLBACK_PASS profiles=$firstPolicy,$lastPolicy positive_installed_generation=NOT_PROVEN"
    } else { throw 'AS01 eligible or changing resources but generation not demonstrated; inspect actual runner' }
}
