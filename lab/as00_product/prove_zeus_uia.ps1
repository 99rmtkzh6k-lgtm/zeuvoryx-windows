# Isolated Windows CI: UI Automation only, no CDP or debugging flags.
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class ZvxAS01NativeControl {
    [DllImport("user32.dll")]
    public static extern bool IsChild(IntPtr parent, IntPtr child);
}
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
    $scope = [System.Windows.Automation.TreeScope]::Descendants
    $typeCondition = [System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,$Type)
    if ($Id) {
        $condition = [System.Windows.Automation.AndCondition]::new([System.Windows.Automation.Condition[]]@($typeCondition,[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::AutomationIdProperty,$Id)))
        $match = $Root.FindAll($scope,$condition)
        if ($match.Count -eq 1) { return $match[0] }
        if ($match.Count -gt 1) { throw "AS01 duplicate automation id: $Id" }
    }
    foreach ($name in $Names) {
        $condition = [System.Windows.Automation.AndCondition]::new([System.Windows.Automation.Condition[]]@($typeCondition,[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::NameProperty,$name)))
        $match = $Root.FindAll($scope,$condition)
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
function Set-AS01Value($Control,[string]$Value) {
    if (!$Control.Current.IsEnabled) { throw 'AS01 edit disabled' }
    $pattern = $null
    if (!$Control.TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$pattern) -or $pattern.Current.IsReadOnly) { throw 'AS01 ValuePattern unavailable or readonly' }
    $pattern.SetValue($Value)
    if ($pattern.Current.Value -cne $Value) { throw 'AS01 edit value differs' }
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
function Get-AS01FixtureElement([IntPtr]$RootHwnd,[IntPtr]$ChildHwnd,[uint32]$ExpectedPid,[string]$Role) {
    [uint32]$childPid = 0
    $thread = [ZvxWindowObservation]::GetWindowThreadProcessId($ChildHwnd,[ref]$childPid)
    if ($ChildHwnd -eq [IntPtr]::Zero -or $thread -eq 0 -or $childPid -ne $ExpectedPid -or ![ZvxAS01NativeControl]::IsChild($RootHwnd,$ChildHwnd)) {
        throw "AS01 fixture child identity mismatch: role=$Role hwnd=$ChildHwnd pid=$childPid"
    }
    $control = [System.Windows.Automation.AutomationElement]::FromHandle($ChildHwnd)
    if ($null -eq $control) { throw "AS01 UIA provider not found for exact fixture HWND: $Role" }
    Write-AS01ElementDiagnostic $control $Role
    if ($control.Current.ProcessId -ne $ExpectedPid -or [long]$control.Current.NativeWindowHandle -ne $ChildHwnd.ToInt64()) {
        throw "AS01 UIA/native fixture identity mismatch: $Role"
    }
    return $control
}
function Confirm-AS01UiaFixture([IntPtr]$Hwnd,[string]$HandleReceipt) {
    $root = [System.Windows.Automation.AutomationElement]::FromHandle($Hwnd)
    $null = Wait-AS01 { if (Test-Path -LiteralPath $HandleReceipt -PathType Leaf) { $true } } 5 'fixture handle receipt'
    $record = Get-Content -LiteralPath $HandleReceipt -Raw | ConvertFrom-StringData
    [uint32]$pidActual = 0
    $thread = [ZvxWindowObservation]::GetWindowThreadProcessId($Hwnd,[ref]$pidActual)
    if ($record.Count -ne 4 -or $thread -eq 0 -or [long]$record.root -ne $Hwnd.ToInt64() -or [uint32]$record.pid -ne $pidActual) {
        throw 'AS01 fixture root receipt does not match actual window'
    }
    $editHwnd = [IntPtr]([long]$record.edit)
    $buttonHwnd = [IntPtr]([long]$record.button)
    if ($editHwnd -eq $buttonHwnd) { throw 'AS01 duplicate fixture child handles' }
    # The fixture itself reports its known controls. Unlike WinForms Name /
    # AutomationId matching, these identities are verified against live Win32.
    # The product path never uses this receipt or this fixture-only method.
    $edit = Get-AS01FixtureElement $Hwnd $editHwnd $pidActual 'fixture-edit'
    $button = Get-AS01FixtureElement $Hwnd $buttonHwnd $pidActual 'fixture-button'
    Set-AS01Value $edit 'AS01_FIXTURE_VALUE'
    Invoke-AS01Control $button
    $null = Wait-AS01 { if ((Read-AS01Text $root).Contains('AS01_FIXTURE_RENDERED:AS01_FIXTURE_VALUE')) { $true } } 10 'fixture result'
    Write-Host 'AS01A_UIA_FIXTURE_PASS'
}
function Get-AS01Policy($Memory) {
    if ($Memory.Total -ge 15GB -and $Memory.Available -ge 6GB) { return 'complete' }
    if ($Memory.Total -ge 7GB -and $Memory.Available -ge 3GB) { return 'balanced' }
    return 'eco'
}
function Confirm-AS01InstalledConversation([IntPtr]$Hwnd) {
    $root = [System.Windows.Automation.AutomationElement]::FromHandle($Hwnd)
    $buttonType = [System.Windows.Automation.ControlType]::Button
    $editType = [System.Windows.Automation.ControlType]::Edit
    $toggle = Wait-AS01 { Find-AS01Control $root 'zCompanionToggle' @('Conversar','Talk') $buttonType } 25 'actual Zeus toggle'
    # First-opening overlay can exist on a fresh profile. Dismiss its own explicit button only.
    $intro = Find-AS01Control $root '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
    if ($intro) { Invoke-AS01Control $intro }
    Invoke-AS01Control $toggle
    $name = Wait-AS01 { Find-AS01Control $root 'zCompanionName' @('Como devo chamar você?','What should I call you?','¿Cómo debo llamarte?') $editType } 15 'profile name'
    Set-AS01Value $name 'LAB AS01A'
    $use = Wait-AS01 { Find-AS01Control $root 'zCompanionUse' @('Continuar','Continue') $buttonType } 10 'profile continue'
    Invoke-AS01Control $use
    $question = Wait-AS01 { Find-AS01Control $root 'zCompanionQuestion' @('Converse com Zeus','Ask about a feature','Pregunta sobre una función') $editType } 10 'question'
    $ask = Wait-AS01 { Find-AS01Control $root 'zCompanionAsk' @('Perguntar','Ask','Preguntar') $buttonType } 10 'ask button'
    $language = switch ($ask.Current.Name) { 'Ask' {'en'} 'Preguntar' {'es'} 'Perguntar' {'pt'} default { throw "AS01 unexpected locale: $($ask.Current.Name)" } }
    $prompts = (@{
        pt=@('Qual é a capital do Brasil?','Escreva uma saudação curta e amigável em português.','Criação local não verificada','A geração local não está disponível agora')
        en=@('What is the capital of Brazil?','Write a short and friendly greeting in English.','Unverified local creation','Local generation is unavailable now')
        es=@('¿Cuál es la capital de Brasil?','Escribe un saludo breve y amable en español.','Creación local no verificada','La generación local no está disponible ahora')
    })[$language]
    Set-AS01Value $question $prompts[0]
    Invoke-AS01Control $ask
    $fact = Wait-AS01 {
        $text = Read-AS01Text $root
        if ($text -match '(?i)Bras[ií]lia' -and $text.Contains('https://www.ibge.gov.br/biblioteca/visualizacao/livros/liv64824_transparencia_mapa_limite_uf.pdf')) { $text }
    } 15 'verified fact and exact source'
    Write-Host "AS01A_INSTALLED_TEXT_PASS language=$language fact=Brasilia source=IBGE"
    $before = [ZvxAS01Memory]::Read()
    Set-AS01Value $question $prompts[1]
    Invoke-AS01Control $ask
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
        Write-Host ('AS01A_INSTALLED_GENERATION_PASS response_accessibility=' + $excerpt)
    } elseif ($creation.Contains($prompts[3]) -and $firstPolicy -ne 'balanced' -and $lastPolicy -ne 'balanced') {
        # Complete is not silently downgraded; ECO/Complete cannot use the installed 0.5B model.
        Write-Host "AS01A_INSTALLED_RESOURCE_FALLBACK_PASS profiles=$firstPolicy,$lastPolicy positive_installed_generation=NOT_PROVEN"
    } else { throw 'AS01 eligible or changing resources but generation not demonstrated; inspect actual runner' }
}
