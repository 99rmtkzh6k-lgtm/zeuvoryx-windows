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
    # Capture the original guard result before any diagnostic enumeration. Never wait/retry or invoke a disabled target.
    if (!$Control.Current.IsEnabled) {
        if($script:AS01QDiagnosticActive){try{Write-AS01QFailure $Control 'AS01 target disabled' $false}catch{Write-Host "PA25_Q_DIAG_CAPTURE_ERROR $($_.Exception.GetType().FullName)"}}
        throw 'AS01 target disabled'
    }
    $pattern = $null
    if (!$Control.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pattern)) {
        if($script:AS01QDiagnosticActive){try{Write-AS01QFailure $Control 'AS01 InvokePattern unavailable' $true}catch{Write-Host "PA25_Q_DIAG_CAPTURE_ERROR $($_.Exception.GetType().FullName)"}}
        throw 'AS01 InvokePattern unavailable'
    }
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


# Native consent only. The WebView2 helpers above retain their original selectors.
function Initialize-AS01NativeConsent {
    if ('ZvxNativeConsent' -as [type]) { return }
    Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class ZvxNativeConsent {
    public class Window {
        public long Handle, Owner, Parent; public uint Pid, Thread;
        public string ClassName, Title; public int Id;
        public bool Visible, Enabled, Readable;
    }
    delegate bool EnumProc(IntPtr h, IntPtr l);
    [DllImport("user32.dll",SetLastError=true)] static extern bool EnumWindows(EnumProc f, IntPtr l);
    [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr h, EnumProc f, IntPtr l);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h,out uint pid);
    [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h,StringBuilder s,int n);
    [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h,StringBuilder s,int n);
    [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern IntPtr SendMessageTimeout(IntPtr h,uint m,IntPtr w,StringBuilder s,uint flags,uint timeout,out UIntPtr result);
    [DllImport("user32.dll")] static extern IntPtr GetWindow(IntPtr h,uint cmd);
    [DllImport("user32.dll")] static extern IntPtr GetParent(IntPtr h);
    [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
    [DllImport("user32.dll")] static extern bool IsWindowEnabled(IntPtr h);
    [DllImport("user32.dll")] static extern int GetDlgCtrlID(IntPtr h);
    [DllImport("user32.dll")] static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] static extern bool IsChild(IntPtr parent,IntPtr child);
    [StructLayout(LayoutKind.Sequential)] struct Rect { public int left,top,right,bottom; }
    [StructLayout(LayoutKind.Sequential)] struct GuiInfo {
        public uint size, flags; public IntPtr active, focus, capture, menuOwner, moveSize, caret; public Rect rect;
    }
    [DllImport("user32.dll",SetLastError=true)] static extern bool GetGUIThreadInfo(uint thread,ref GuiInfo info);
    public static long Foreground() { return GetForegroundWindow().ToInt64(); }
    static GuiInfo Gui(uint thread) {
        var i=new GuiInfo(); i.size=(uint)Marshal.SizeOf(typeof(GuiInfo));
        if(!GetGUIThreadInfo(thread,ref i)) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
        return i;
    }
    public static long Focus(uint thread) { return Gui(thread).focus.ToInt64(); }
    public static long Active(uint thread) { return Gui(thread).active.ToInt64(); }
    public static bool FocusInside(long owner,uint thread) {
        var i=Gui(thread); var h=(IntPtr)owner;
        return i.active==h && (i.focus==h || IsChild(h,i.focus));
    }
    static Window Read(IntPtr h,uint expected,bool top) {
        uint p; uint t=GetWindowThreadProcessId(h,out p);
        if(t==0 || p!=expected) return null;
        var cls=new StringBuilder(256); var title=new StringBuilder(512);
        GetClassName(h,cls,cls.Capacity);
        bool readable=true;
        if(top) GetWindowText(h,title,title.Capacity);
        else if(cls.ToString()=="Button") {
            UIntPtr result; readable=SendMessageTimeout(h,0x000D,(IntPtr)title.Capacity,title,2,150,out result)!=IntPtr.Zero;
        }
        return new Window {Handle=h.ToInt64(),Owner=GetWindow(h,4).ToInt64(),Parent=top?0:GetParent(h).ToInt64(),Pid=p,Thread=t,
            ClassName=cls.ToString(),Title=title.ToString(),Id=GetDlgCtrlID(h),Visible=IsWindowVisible(h),Enabled=IsWindowEnabled(h),Readable=readable};
    }
    public static Window[] Snapshot(uint expected) {
        var list=new List<Window>();
        if(!EnumWindows((h,l)=>{var w=Read(h,expected,true);if(w!=null)list.Add(w);return true;},IntPtr.Zero))
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
        return list.ToArray();
    }
    public static Window[] Children(long root,uint expected) {
        var list=new List<Window>();
        EnumChildWindows((IntPtr)root,(h,l)=>{var w=Read(h,expected,false);if(w!=null)list.Add(w);return true;},IntPtr.Zero);
        return list.ToArray();
    }
    [StructLayout(LayoutKind.Sequential)] struct Key { public ushort vk,scan; public uint flags,time; public UIntPtr extra; }
    [StructLayout(LayoutKind.Sequential)] struct Mouse { public int x,y; public uint data,flags,time; public UIntPtr extra; }
    [StructLayout(LayoutKind.Explicit)] struct Payload { [FieldOffset(0)] public Key key; [FieldOffset(0)] public Mouse mouse; }
    [StructLayout(LayoutKind.Sequential)] struct Input { public uint type; public Payload payload; }
    [DllImport("user32.dll",SetLastError=true)] static extern uint SendInput(uint n,Input[] input,int size);
    public static void Press(long dialog,long focus,uint thread,ushort key) {
        if(key!=9 && key!=32) throw new InvalidOperationException("Only Tab or Space permitted");
        var info=Gui(thread);
        if(GetForegroundWindow().ToInt64()!=dialog || info.active.ToInt64()!=dialog || info.focus.ToInt64()!=focus)
            throw new InvalidOperationException("Foreground or keyboard focus changed");
        var pair=new Input[2];
        pair[0].type=1; pair[0].payload.key.vk=key;
        pair[1].type=1; pair[1].payload.key.vk=key; pair[1].payload.key.flags=2;
        if(SendInput(2,pair,Marshal.SizeOf(typeof(Input)))!=2)
            throw new InvalidOperationException("Keyboard input incomplete; no retry");
    }
}
'@
}
function Write-AS01NativeConsentDump([uint32]$ProductPid) {
    try {
        Write-Host "PA25_CONSENT_DUMP_FOREGROUND=$([ZvxNativeConsent]::Foreground())"
        foreach($win in [ZvxNativeConsent]::Snapshot($ProductPid)){
            # Emit only selectors/identity, not document or application content.
            Write-Host ('PA25_CONSENT_WIN32 '+($win|Select-Object Handle,Owner,Parent,Pid,Thread,ClassName,Id,Visible,Enabled|ConvertTo-Json -Compress))
            if($win.ClassName -cne '#32770'){continue}
            Write-Host "PA25_CONSENT_DUMP_MODAL title_matches=$($win.Title -ceq 'ZEUVORYX — Confirmar limpeza') active=$([ZvxNativeConsent]::Active($win.Thread)) focus=$([ZvxNativeConsent]::Focus($win.Thread))"
            foreach($child in [ZvxNativeConsent]::Children($win.Handle,$ProductPid)){
                Write-Host ('PA25_CONSENT_WIN32_CHILD '+($child|Select-Object Handle,Owner,Parent,Pid,Thread,ClassName,Id,Visible,Enabled,Readable|ConvertTo-Json -Compress))
            }
            $root=[System.Windows.Automation.AutomationElement]::FromHandle([IntPtr]$win.Handle)
            $walker=[System.Windows.Automation.TreeWalker]::RawViewWalker
            $queue=[Collections.Generic.Queue[object]]::new();$queue.Enqueue($root)
            $count=0
            while($queue.Count -and $count -lt 100){
                $node=$queue.Dequeue();$c=$node.Current
                $p=$null;$invoke=$node.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$p)
                Write-Host ('PA25_CONSENT_UIA '+([ordered]@{pid=$c.ProcessId;hwnd=$c.NativeWindowHandle;id=$c.AutomationId;class=$c.ClassName;type=$c.ControlType.ProgrammaticName;name=if($c.Name -cin @('No','Yes','Não','Sim','ZEUVORYX — Confirmar limpeza')){$c.Name}else{'[not emitted]'};enabled=$c.IsEnabled;offscreen=$c.IsOffscreen;focus=$c.HasKeyboardFocus;invoke=$invoke}|ConvertTo-Json -Compress))
                $child=$walker.GetFirstChild($node)
                while($child -and $queue.Count -lt 100){$queue.Enqueue($child);$child=$walker.GetNextSibling($child)}
                $count++
            }
        }
    } catch { Write-Host "PA25_CONSENT_DUMP_ERROR $($_.Exception.GetType().FullName)" }
}
function Invoke-AS01NativeConsent($Process,[long]$OwnerHandle,[ValidateSet('no','yes')][string]$Answer) {
    Initialize-AS01NativeConsent
    $productPid=[uint32]$Process.Id
    $title='ZEUVORYX — Confirmar limpeza'
    try {
        $dialog=Wait-AS01 {
            if($Process.HasExited){throw 'Product exited before consent'}
            $windows=@([ZvxNativeConsent]::Snapshot($productPid))
            $owners=@($windows|Where-Object {$_.Handle -eq $OwnerHandle -and $_.Title -ceq 'ZEUVORYX | 3.0.27 LAB' -and $_.Visible})
            if($owners.Count -ne 1){throw 'Native consent owner identity changed'}
            $found=@($windows|Where-Object {$_.ClassName -ceq '#32770' -and $_.Title -ceq $title})
            if($found.Count -gt 1){throw 'Ambiguous native consent modal'}
            if($found.Count -eq 1){
                if($found[0].Owner -ne $OwnerHandle -or !$found[0].Visible -or !$found[0].Enabled -or $owners[0].Enabled){throw 'Native consent modal/owner state mismatch'}
                $found[0]
            }
        } 15 'Win32 consent modal belonging to actual product'
        function Read-ConsentButtons {
            $current=@([ZvxNativeConsent]::Snapshot($productPid)|Where-Object {$_.Handle -eq $dialog.Handle -and $_.Owner -eq $OwnerHandle -and $_.ClassName -ceq '#32770' -and $_.Title -ceq $title -and $_.Visible -and $_.Enabled})
            if($current.Count -ne 1){throw 'Consent modal changed'}
            $root=[System.Windows.Automation.AutomationElement]::FromHandle([IntPtr]$dialog.Handle)
            $rc=$root.Current
            if($rc.ProcessId -ne $productPid -or $rc.NativeWindowHandle -ne $dialog.Handle -or $rc.ClassName -cne '#32770' -or $rc.Name -cne $title -or !$rc.IsEnabled -or $rc.IsOffscreen){throw 'UIA modal identity mismatch'}
            $windowPattern=$null
            if(!$root.TryGetCurrentPattern([System.Windows.Automation.WindowPattern]::Pattern,[ref]$windowPattern) -or !$windowPattern.Current.IsModal){throw 'UIA modal state absent'}
            $native=@([ZvxNativeConsent]::Children($dialog.Handle,$productPid)|Where-Object {$_.Parent -eq $dialog.Handle -and $_.ClassName -ceq 'Button'})
            if($native.Count -ne 2){throw 'Expected exactly two native buttons'}
            $walker=[System.Windows.Automation.TreeWalker]::RawViewWalker
            $nodes=@();$node=$walker.GetFirstChild($root)
            while($node){$nodes+=,$node;$node=$walker.GetNextSibling($node)}
            $buttons=@{}
            foreach($choice in @('no','yes')){
                $id=if($choice -eq 'no'){7}else{6}
                $names=if($choice -eq 'no'){@('No','Não')}else{@('Yes','Sim')}
                $n=@($native|Where-Object {$_.Id -eq $id -and $_.Visible -and $_.Enabled -and $_.Readable -and ($_.Title.Replace('&','') -cin $names)})
                if($n.Count -ne 1){throw "Native consent button mismatch: $choice"}
                $matches=@($nodes|Where-Object {
                    $c=$_.Current
                    $c.ProcessId -eq $productPid -and $c.NativeWindowHandle -eq $n[0].Handle -and $c.AutomationId -ceq [string]$id -and $c.ClassName -ceq 'Button' -and $c.Name.Replace('&','') -cin $names -and $c.IsEnabled -and !$c.IsOffscreen -and
                    ($c.ControlType -eq [System.Windows.Automation.ControlType]::Pane -or $c.ControlType -eq [System.Windows.Automation.ControlType]::Button)
                })
                if($matches.Count -ne 1){throw "UIA consent button mismatch: $choice"}
                $buttons[$choice]=@{native=$n[0];uia=$matches[0]}
            }
            return $buttons
        }
        $buttons=Read-ConsentButtons
        if([ZvxNativeConsent]::Foreground() -ne $dialog.Handle -or [ZvxNativeConsent]::Active($dialog.Thread) -ne $dialog.Handle){throw 'Consent window is not foreground/active'}
        $focus=[ZvxNativeConsent]::Focus($dialog.Thread)
        if($focus -ne $buttons['no'].native.Handle -or !$buttons['no'].uia.Current.HasKeyboardFocus){throw 'Expected real default No keyboard focus'}
        Write-Host "PA25_CONSENT_FOCUS_BEFORE pid=$productPid modal=$($dialog.Handle) focus=$focus default=no"
        if($Answer -eq 'yes'){
            [ZvxNativeConsent]::Press($dialog.Handle,$focus,$dialog.Thread,9)
            $null=Wait-AS01 {
                if([ZvxNativeConsent]::Foreground() -ne $dialog.Handle){throw 'Foreground changed after Tab'}
                if([ZvxNativeConsent]::Focus($dialog.Thread) -eq $buttons['yes'].native.Handle){$true}
            } 3 'keyboard Tab focus on Yes'
        }
        $buttons=Read-ConsentButtons
        $selected=$buttons[$Answer]
        $focus=[ZvxNativeConsent]::Focus($dialog.Thread)
        if($focus -ne $selected.native.Handle -or !$selected.uia.Current.HasKeyboardFocus){throw 'Selected decision does not have real keyboard focus'}
        Write-Host "PA25_CONSENT_BEFORE_SPACE pid=$productPid modal=$($dialog.Handle) focus=$focus choice=$Answer"
        [ZvxNativeConsent]::Press($dialog.Handle,$focus,$dialog.Thread,32)
        $null=Wait-AS01 {
            $windows=@([ZvxNativeConsent]::Snapshot($productPid))
            if(@($windows|Where-Object {$_.ClassName -ceq '#32770' -and $_.Title -ceq $title}).Count -eq 0){
                $owner=@($windows|Where-Object {$_.Handle -eq $OwnerHandle -and $_.Title -ceq 'ZEUVORYX | 3.0.27 LAB' -and $_.Enabled -and $_.Visible})
                if($owner.Count -eq 1 -and [ZvxNativeConsent]::Foreground() -eq $OwnerHandle -and [ZvxNativeConsent]::FocusInside($OwnerHandle,$owner[0].Thread)){$true}
            }
        } 10 'consent dismissed and owner active/focused after keyboard'
        Write-Host "PA25_CONSENT_KEYBOARD_RETURN pid=$productPid owner=$OwnerHandle foreground=$([ZvxNativeConsent]::Foreground()) focus=$([ZvxNativeConsent]::Focus($dialog.Thread)) choice=$Answer"
    } catch {
        Write-AS01NativeConsentDump $productPid
        throw
    }
}


# PA25 quarantine-only diagnostic. No change to an ordinary probe's selector or product behavior.
function Write-AS01QRecord([string]$Kind,$Value) {
    Write-Host ($Kind+' '+($Value|ConvertTo-Json -Compress -Depth 12))
}
function Get-AS01QNode($Node) {
    if(!$Node){return $null}
    try {
        $c=$Node.Current;$pat=$null;$inv=$Node.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pat)
        $name=if($c.IsPassword){'[PASSWORD_CONTROL]'}else{$c.Name}
        # The account and all file fixtures are ephemeral. Never emit ValuePattern, tokens, or audit keys.
        if($name -match '(?i)(token|authorization|password|secret|api[-_ ]?key)\s*[:=]'){$name='[REDACTED]'}
        $rectangle=$null
        try{
            $r=$Node.Current.BoundingRectangle
            $rectangle=if($r.IsEmpty){'Empty'}else{[ordered]@{x=$r.X;y=$r.Y;width=$r.Width;height=$r.Height}}
        }catch{$rectangle=[ordered]@{unavailable=$_.Exception.GetType().FullName}}
        return [ordered]@{name=$name;automation_id=$c.AutomationId;class=$c.ClassName;control_type=$c.ControlType.ProgrammaticName;pid=$c.ProcessId;hwnd=$c.NativeWindowHandle;runtime_id=@($Node.GetRuntimeId());enabled=$c.IsEnabled;offscreen=$c.IsOffscreen;bounding_rectangle=$rectangle;focus=$c.HasKeyboardFocus;invoke_available=$inv}
    }catch{return [ordered]@{unavailable=$_.Exception.GetType().FullName}}
}
function Get-AS01QAcl([string]$Path,[bool]$Directory) {
    try{
        $acl=if($Directory){[IO.Directory]::GetAccessControl($Path)}else{[IO.File]::GetAccessControl($Path)}
        $rules=@($acl.GetAccessRules($true,$true,[Security.Principal.SecurityIdentifier])|ForEach-Object {
            [ordered]@{sid=$_.IdentityReference.Value;type=$_.AccessControlType.ToString();rights=$_.FileSystemRights.ToString();inherited=$_.IsInherited}
        })
        return [ordered]@{owner=$acl.GetOwner([Security.Principal.SecurityIdentifier]).Value;rules=$rules}
    }catch{return [ordered]@{error=$_.Exception.GetType().FullName}}
}
function Write-AS01QFileState {
    $ctx=$script:AS01QContext
    if(!$ctx.target){return}
    $file=[ordered]@{target=$ctx.target;expected_sha256=$ctx.targetHash;exists=(Test-Path -LiteralPath $ctx.target -PathType Leaf);quarantine_dir=$ctx.qdir;quarantine_dir_exists=(Test-Path -LiteralPath $ctx.qdir -PathType Container)}
    if($file.exists){
        try{$file['actual_sha256']=(Get-FileHash -LiteralPath $ctx.target).Hash.ToLowerInvariant()}catch{$file['read_error']=$_.Exception.GetType().FullName}
        $file['target_acl']=Get-AS01QAcl $ctx.target $false
    }
    if(Test-Path -LiteralPath (Split-Path -Parent $ctx.target) -PathType Container){$file['target_parent_acl']=Get-AS01QAcl (Split-Path -Parent $ctx.target) $true}
    if($file.quarantine_dir_exists){
        $file['quarantine_acl']=Get-AS01QAcl $ctx.qdir $true
        try{
            $metadata=@(Get-ChildItem -LiteralPath $ctx.qdir -Filter '*.json' -File)
            $matching=@($metadata|ForEach-Object {Get-Content -LiteralPath $_.FullName -Raw|ConvertFrom-Json}|Where-Object {$_.original -ieq $ctx.target})
            $file['metadata_count']=$metadata.Count;$file['target_metadata_count']=$matching.Count
            $file['target_items']=@(foreach($m in $matching){
                $blob=Join-Path $ctx.qdir ($m.id+'.bin')
                $item=[ordered]@{id=$m.id;original=$m.original;metadata_sha256=$m.sha256;blob_exists=(Test-Path -LiteralPath $blob -PathType Leaf)}
                if($item.blob_exists){try{$item['blob_sha256']=(Get-FileHash -LiteralPath $blob).Hash.ToLowerInvariant()}catch{$item['read_error']=$_.Exception.GetType().FullName}}
                $item
            })
        }catch{$file['quarantine_read_error']=$_.Exception.GetType().FullName}
    }
    Write-AS01QRecord 'PA25_Q_FILE_STATE' $file
}
function Write-AS01QSession {
    $ctx=$script:AS01QContext;$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
    $principal=[Security.Principal.WindowsPrincipal]::new($identity)
    $record=[ordered]@{sid=$identity.User.Value;expected_sid=$ctx.expectedSid;administrator=$principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator);authentication_type=$identity.AuthenticationType;groups=@($identity.Groups|ForEach-Object {$_.Value});observer_session=[Diagnostics.Process]::GetCurrentProcess().SessionId;product_pid=$ctx.pid}
    if($ctx.pid){
        try{$q=Get-Process -Id $ctx.pid -ErrorAction Stop;$record['product_session']=$q.SessionId
            $proc=Get-CimInstance Win32_Process -Filter "ProcessId=$($ctx.pid)"
            $owner=Invoke-CimMethod -InputObject $proc -MethodName GetOwnerSid
            $record['product_owner_sid']=$owner.Sid;$record['owner_query_return']=$owner.ReturnValue
        }catch{$record['product_query_error']=$_.Exception.GetType().FullName}
    }
    Write-AS01QRecord 'PA25_Q_SESSION' $record
}
function Write-AS01QRelevantUI($Root,$Selected,[string]$Phase) {
    $ctx=$script:AS01QContext
    Write-AS01QRecord 'PA25_Q_UI_STATE' ([ordered]@{phase=$Phase;utc=[DateTime]::UtcNow.ToString('o');stage=$ctx.stage;since_finish_ms=if($ctx.finishClock){$ctx.finishClock.ElapsedMilliseconds}else{$null};root=(Get-AS01QNode $Root);selected=(Get-AS01QNode $Selected)})
    if(!$Root){return}
    try{
        $nodes=$Root.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
        $n=0
        foreach($node in $nodes){
            $c=$node.Current
            if($c.AutomationId -in @('start','quick','stop','badge','stateTitle','msg','yes','no','findings','qitems') -or
               ($ctx.target -and $c.Name -ceq $ctx.target) -or
               $c.Name -match '^(Isolar arquivo|Isolate file|Aislar archivo|Restaurar|Restore|Alertas|Alerts|Quarentena|Quarantine|Analisando|Pronto|Varredura em andamento|Varredura concluída|Varredura rápida|Quick scan|Cancelar|Cancel|Análisis rápido|Scan in progress|Scanning|Scan completed|Análise encerrada|Nenhum arquivo isolado|No quarantined files)$'){
                Write-AS01QRecord 'PA25_Q_UI_RELEVANT_NODE' (Get-AS01QNode $node)
                $n++;if($n -ge 100){break}
            }
        }
        Write-Host "PA25_Q_UI_RELEVANT_COUNT=$n"
    }catch{Write-Host "PA25_Q_UI_TREE_ERROR $($_.Exception.GetType().FullName)"}
    if($Selected){
        try{
            $walker=[System.Windows.Automation.TreeWalker]::ControlViewWalker;$anc=$Selected
            for($i=0;$i -lt 6 -and $anc;$i++){
                Write-AS01QRecord 'PA25_Q_SELECTED_ANCESTOR' ([ordered]@{depth=$i;node=(Get-AS01QNode $anc)})
                if($i -gt 0){
                    $children=$anc.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
                    $expected=@($children|Where-Object {$_.Current.Name -ceq $ctx.target})
                    $actions=@($children|Where-Object {$_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Button -and $_.Current.Name -in @('Isolar arquivo','Isolate file','Aislar archivo','Restaurar','Restore')})
                    Write-AS01QRecord 'PA25_Q_ANCESTOR_ROW_MATCH' ([ordered]@{depth=$i;expected_label_count=$expected.Count;action_count=$actions.Count;actions=@($actions|Select-Object -First 12|ForEach-Object {Get-AS01QNode $_})})
                    if($expected.Count -eq 1 -and $children.Count -le 65){
                        foreach($c in $children){Write-AS01QRecord 'PA25_Q_ROW_NODE' (Get-AS01QNode $c)}
                    }
                }
                $anc=$walker.GetParent($anc)
            }
        }catch{Write-Host "PA25_Q_ROW_TREE_ERROR $($_.Exception.GetType().FullName)"}
    }
}
function Write-AS01QFailure($Control,[string]$Reason,[bool]$EnabledAtGuard) {
    $ctx=$script:AS01QContext
    $ctx['failureCaptured']=$true
    $ctx['failureReason']=$Reason
    $ctx['failureStage']=$ctx.stage
    # The disabled state below is the original guard value; subsequent reads are observational only.
    $at=[DateTime]::UtcNow.ToString('o')
    Write-AS01QRecord 'PA25_Q_GUARD_FAILURE' ([ordered]@{utc=$at;reason=$Reason;stage=$ctx.stage;enabled_at_guard=$EnabledAtGuard;elapsed_since_finish_ms=if($ctx.finishClock){$ctx.finishClock.ElapsedMilliseconds}else{$null};selected=(Get-AS01QNode $Control);row_selection=$ctx.rowSelection;selected_row=(Get-AS01QNode $ctx.selectedRow);selected_label=(Get-AS01QNode $ctx.selectedLabel);expected_target=$ctx.target;recovery_receipt=$ctx.recoveryReceipt})
    Write-AS01QRelevantUI $ctx.root $Control 'guard_failure'
    # Passive sampling only, no button re-invocation, focus changes or product mutations.
    if($ctx.root -and $ctx.target -and $ctx.rowNames){
        $clock=[Diagnostics.Stopwatch]::StartNew()
        foreach($delay in @(250,1000,2500,5000)){
            $left=$delay-$clock.ElapsedMilliseconds;if($left -gt 0){Start-Sleep -Milliseconds $left}
            try{
                $fresh=Find-AS01QRowAction $ctx.root $ctx.target $ctx.rowNames -ObserveOnly
                Write-AS01QRecord 'PA25_Q_PASSIVE_SAMPLE' ([ordered]@{elapsed_after_initial_dump_ms=$clock.ElapsedMilliseconds;utc=[DateTime]::UtcNow.ToString('o');fresh=(Get-AS01QNode $fresh);old=(Get-AS01QNode $Control);row=$ctx.lastObservation;fresh_row=(Get-AS01QNode $ctx.observedRow);fresh_label=(Get-AS01QNode $ctx.observedLabel)})
            }catch{Write-AS01QRecord 'PA25_Q_PASSIVE_SAMPLE_ERROR' ([ordered]@{elapsed=$clock.ElapsedMilliseconds;error=$_.Exception.Message})}
        }
        Write-AS01QRelevantUI $ctx.root $null 'after_passive_observation'
    }
    Write-AS01QSession
    Write-AS01QFileState
}
function Find-AS01QRowAction($window,[string]$path,[string[]]$names,[switch]$ObserveOnly){
    # Reacquire the exact path and nearest unique matching action; never keep a prior button.
    $ctx=$script:AS01QContext
    if($ObserveOnly){$ctx['observedRow']=$null;$ctx['observedLabel']=$null}else{$ctx['selectedRow']=$null;$ctx['selectedLabel']=$null}
    $selection=[ordered]@{label_count=0;expected_path=$path;names=$names;depth=$null;row_label_count=0;action_count=0}
    if($ObserveOnly){$ctx['lastObservation']=$selection}else{$ctx['rowSelection']=$selection}
    $nodes=$window.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
    $labels=@($nodes|Where-Object {$_.Current.Name -ceq $path})
    $selection['label_count']=$labels.Count
    if($labels.Count -ne 1){return $null}
    $walker=[System.Windows.Automation.TreeWalker]::ControlViewWalker
    $parent=$labels[0]
    for($i=0;$i -lt 5;$i++){
        $parent=$walker.GetParent($parent)
        if(!$parent){return $null}
        $children=$parent.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)
        $rowLabels=@($children|Where-Object {$_.Current.Name -ceq $path})
        $buttons=@($children|Where-Object {$_.Current.ControlType -eq [System.Windows.Automation.ControlType]::Button -and $names -ccontains $_.Current.Name})
        $selection['depth']=$i+1
        $selection['row_label_count']=$rowLabels.Count
        $selection['action_count']=$buttons.Count
        if($rowLabels.Count -ne 1 -or $buttons.Count -gt 1){return $null}
        if($buttons.Count -eq 1){
            if($ObserveOnly){$ctx['observedRow']=$parent;$ctx['observedLabel']=$rowLabels[0]}
            else{$ctx['selectedRow']=$parent;$ctx['selectedLabel']=$rowLabels[0]}
            return $buttons[0]
        }
    }
}
function Get-AS01QReadyCondition($Node,$Selection,$Label,[string]$Path) {
    if(!$Selection -or $Selection.label_count -ne 1){return 'path_label_not_unique'}
    if($Selection.row_label_count -ne 1){return 'row_label_not_unique'}
    if($Selection.action_count -ne 1){return 'row_action_not_unique'}
    if(!$Node -or !$Label -or $Node.unavailable){return 'element_unavailable'}
    if($Label.Current.Name -cne $Path){return 'row_label_changed'}
    if($Node.control_type -cne 'ControlType.Button' -or $Selection.names -cnotcontains $Node.name){return 'action_identity_changed'}
    if($Node.enabled -ne $true){return 'control_not_enabled'}
    if($Node.offscreen -ne $false){return 'control_offscreen_or_unknown'}
    $r=$Node.bounding_rectangle
    if($r -isnot [System.Collections.IDictionary]){return 'rectangle_empty_or_unknown'}
    foreach($k in @('x','y','width','height')){
        if(!$r.Contains($k) -or $null -eq $r[$k] -or [double]::IsNaN([double]$r[$k]) -or [double]::IsInfinity([double]$r[$k])){return 'rectangle_invalid'}
    }
    if($r.width -le 0 -or $r.height -le 0){return 'rectangle_nonpositive'}
    if($Node.invoke_available -ne $true){return 'invoke_pattern_unavailable'}
    return 'ready'
}
function Invoke-AS01QReadyRowAction($window,[string]$path,[string[]]$names,[string]$stage) {
    $ctx=$script:AS01QContext
    $timeoutMs=20000;$pollMs=250
    $clock=[Diagnostics.Stopwatch]::StartNew()
    $lastCondition='no_query_completed'
    Write-AS01QRecord 'PA25_Q_READY_WAIT_BEGIN' ([ordered]@{stage=$stage;timeout_ms=$timeoutMs;poll_ms=$pollMs;expected_path=$path})
    while($clock.ElapsedMilliseconds -lt $timeoutMs){
        $button=$null;$snapshot=$null;$pattern=$null;$condition='element_unavailable'
        try{
            $button=Find-AS01QRowAction $window $path $names
            $snapshot=Get-AS01QNode $button
            $condition=Get-AS01QReadyCondition $snapshot $ctx.rowSelection $ctx.selectedLabel $path
        }catch [System.Windows.Automation.ElementNotAvailableException]{$condition='element_replaced'}
        $lastCondition=$condition
        Write-AS01QRecord 'PA25_Q_READY_SAMPLE' ([ordered]@{stage=$stage;utc=[DateTime]::UtcNow.ToString('o');elapsed_ms=$clock.ElapsedMilliseconds;since_finish_ms=if($ctx.finishClock){$ctx.finishClock.ElapsedMilliseconds}else{$null};condition=$condition;selection=$ctx.rowSelection;control=$snapshot})
        if($condition -eq 'ready' -and $clock.ElapsedMilliseconds -lt $timeoutMs){
            # Reacquire immediately before the sole invocation, not from the sampled reference.
            $button=$null;$snapshot=$null
            try{
                $button=Find-AS01QRowAction $window $path $names
                $snapshot=Get-AS01QNode $button
                $condition=Get-AS01QReadyCondition $snapshot $ctx.rowSelection $ctx.selectedLabel $path
                if($condition -eq 'ready' -and !$button.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$pattern)){$condition='invoke_pattern_unavailable'}
            }catch [System.Windows.Automation.ElementNotAvailableException]{$condition='element_replaced'}
            $lastCondition=$condition
            Write-AS01QRecord 'PA25_Q_READY_FINAL' ([ordered]@{stage=$stage;elapsed_ms=$clock.ElapsedMilliseconds;condition=$condition;selection=$ctx.rowSelection;control=$snapshot})
            if($condition -eq 'ready' -and $clock.ElapsedMilliseconds -lt $timeoutMs){
                # Final current-state read; an exception from Invoke() is never caught/retried here.
                $current=$null
                try{
                    $current=Get-AS01QNode $button
                    $condition=Get-AS01QReadyCondition $current $ctx.rowSelection $ctx.selectedLabel $path
                }catch [System.Windows.Automation.ElementNotAvailableException]{$condition='element_replaced'}
                $lastCondition=$condition
                if($condition -eq 'ready' -and $clock.ElapsedMilliseconds -lt $timeoutMs){
                    $ctx['stage']=$stage
                    $pattern.Invoke()
                    Write-AS01QRecord 'PA25_Q_READY_INVOKED' ([ordered]@{stage=$stage;elapsed_ms=$clock.ElapsedMilliseconds;invoke_count=1;control=$current;selection=$ctx.rowSelection})
                    return
                }
                Write-AS01QRecord 'PA25_Q_READY_GUARD_REJECTED' ([ordered]@{stage=$stage;elapsed_ms=$clock.ElapsedMilliseconds;condition=$condition;control=$current})
            }
        }
        $remaining=$timeoutMs-$clock.ElapsedMilliseconds
        if($remaining -gt 0){Start-Sleep -Milliseconds ([int][Math]::Min($pollMs,$remaining))}
    }
    if($lastCondition -eq 'ready'){$lastCondition='deadline_elapsed_before_invoke'}
    Write-AS01QRecord 'PA25_Q_READY_TIMEOUT' ([ordered]@{stage=$stage;timeout_ms=$timeoutMs;elapsed_ms=$clock.ElapsedMilliseconds;condition=$lastCondition;selection=$ctx.rowSelection;invoke_count=0})
    throw "PA25 quarantine UI timeout: $stage; condition=$lastCondition; no invocation"
}
function Invoke-AS01QuarantineDiagnostic([string]$ExpectedSid) {
    # Isolated reproduction of the original installed user's quarantine subsequence only.
    # Source: installed_ui_probe.ps1 at 100012d; no CLI, cleanup, second scan, Zeus or lifecycle matrix.
    $script:AS01QDiagnosticActive=$true
    $script:AS01QContext=@{expectedSid=$ExpectedSid;stage='setup';failureCaptured=$false;root=$null;target=$null;rowNames=$null;rowSelection=$null;pid=$null;finishClock=$null}
    $ctx=$script:AS01QContext
$ErrorActionPreference='Stop'
if($PSVersionTable.PSEdition -ne 'Desktop' -or ![Environment]::Is64BitProcess){throw 'Expected Windows PowerShell x64 native profile'}
# The parent CI launcher supplies a fresh native profile, not the runner environment.
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if($identity.User.Value -cne $ExpectedSid -or ([Security.Principal.WindowsPrincipal]::new($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Not the expected standard token'}
$root=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'ZEUVORYX'
$app=Join-Path $root 'ZEUVORYX-3.0.27-LAB.exe'
$receipt=Get-Content -LiteralPath (Join-Path $root 'product-composition.json') -Raw|ConvertFrom-Json
$installedSha=(Get-FileHash -LiteralPath $app).Hash.ToLowerInvariant()
if($installedSha -cne $receipt.identity_exe_sha256){throw 'Installed application SHA differs'}
Write-Host 'PA25_PRODUCT_INSTALLED_EXE_SHA256'
Write-Host $installedSha
$profile=[Environment]::GetFolderPath('UserProfile')
$local=[Environment]::GetFolderPath('LocalApplicationData')
$roaming=[Environment]::GetFolderPath('ApplicationData')
$documents=[Environment]::GetFolderPath('MyDocuments')
$temp=Join-Path $local 'Temp'
$auditDir=Join-Path $roaming 'ZEUVORYX\lab305-audit'
$logDir=Join-Path $local 'ZEUVORYX\CleanupAudit'
$qdir=Join-Path $roaming 'ZEUVORYX\quarantine'
if((Test-Path -LiteralPath $auditDir) -or (Test-Path -LiteralPath $logDir)){throw 'Require fresh user profile'}
foreach($dir in @($temp,$documents,$qdir,(Join-Path $local 'ZEUVORYX'))){[IO.Directory]::CreateDirectory($dir)|Out-Null}
$tag='pa25-'+[Guid]::NewGuid().ToString('N')
$owned=@{};$samples=[Collections.Generic.List[object]]::new()
function Sample-Own {
 $rows=@(Get-CimInstance Win32_Process)
 do{$n=$owned.Count;foreach($r in $rows){
  $parentId=[int]$r.ParentProcessId;$id=[int]$r.ProcessId
  if($owned.ContainsKey($parentId) -and $r.CreationDate -ge $owned[$parentId].created -and !$owned.ContainsKey($id)){
   $owned[$id]=@{created=$r.CreationDate;name=$r.Name;path=$r.ExecutablePath}
  }
 }}while($owned.Count -ne $n)
 $out=@(foreach($r in $rows){$id=[int]$r.ProcessId;if($owned.ContainsKey($id) -and $r.CreationDate -eq $owned[$id].created){
  $p=Get-Process -Id $id -ErrorAction SilentlyContinue
  if($p){[pscustomobject]@{pid=$id;parent=$r.ParentProcessId;name=$r.Name;path=$r.ExecutablePath;created=$r.CreationDate;handles=$p.HandleCount;working_set=$p.WorkingSet64;private_bytes=$p.PrivateMemorySize64;cpu_seconds=$p.CPU}}
 }})
 foreach($v in $out){$samples.Add($v)}
 return $out
}
function Get-ProductWindow {
 $process.Refresh()
 if($process.HasExited){throw 'Product exited before proof'}
 if($process.MainWindowHandle -ne 0 -and $process.MainWindowTitle.StartsWith('ZEUVORYX | 3.0.27 LAB')){[System.Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)}
}
function Invoke-Button($w,[string]$id,[string[]]$names){Invoke-AS01Target $w $id $names}
function Read-Authenticated($name) {
 # Match the raw Go JSON data exactly; never emit the key or contents to CI.
 $raw=[IO.File]::ReadAllText($name)
 if($raw -cnotmatch '^\{"Data":(.*),"MAC":"([0-9a-f]{64})"\}$'){throw 'Unexpected audit envelope'}
 $data=$Matches[1];$mac=$Matches[2]
 $key=[IO.File]::ReadAllBytes((Join-Path $auditDir 'key.bin'))
 $h=[Security.Cryptography.HMACSHA256]::new($key)
 try{$actual=[BitConverter]::ToString($h.ComputeHash([Text.Encoding]::UTF8.GetBytes($data))).Replace('-','').ToLowerInvariant()}finally{$h.Dispose();[Array]::Clear($key,0,$key.Length)}
 if($actual -cne $mac){throw 'Audit MAC mismatch'}
 return ($data|ConvertFrom-Json)
}
function Read-Events {
 if(Test-Path -LiteralPath $auditDir){@(Get-ChildItem -LiteralPath $auditDir -Filter 'event-*.json' -File|ForEach-Object {Read-Authenticated $_.FullName})}
}
$process=Start-Process -FilePath $app -WorkingDirectory $root -PassThru
try{
 $pr=Get-CimInstance Win32_Process -Filter "ProcessId=$($process.Id)"
 if(!$pr -or $pr.ExecutablePath -ine $app){throw 'Unexpected application process'}
 $owned[$process.Id]=@{created=$pr.CreationDate;name=$pr.Name;path=$app}
 $ctx['pid']=$process.Id
 $w=Wait-AS01 {Get-ProductWindow} 45 'installed product window'
 $ctx['root']=$w
 $consentOwner=[long]$w.Current.NativeWindowHandle
 if($consentOwner -eq 0){throw 'Installed main window has no HWND'}
 $buttonType=[System.Windows.Automation.ControlType]::Button
 $intro=Find-AS01Control $w '' @('ENTENDI, PODE ABRIR','I UNDERSTAND, OPEN','ENTENDIDO, ABRIR') $buttonType
 if($intro){Invoke-AS01Control $intro}
 $null=Sample-Own
 # Exercise actual quick scan; controlled files in its real Downloads scope.
 $downloads=Join-Path $profile 'Downloads'
 $scanRoot=Join-Path $downloads $tag;[IO.Directory]::CreateDirectory($scanRoot)|Out-Null
 $bytes=New-Object byte[] (1MB)
 for($i=0;$i -lt 1024;$i++){[IO.File]::WriteAllBytes((Join-Path $scanRoot ('{0:D5}.bin' -f $i)),$bytes)}
 $quarantineTarget=Join-Path $scanRoot ($tag+'-benign-ioc.txt')
 [IO.File]::WriteAllText($quarantineTarget,'ZEUVORYX benign UI quarantine '+$tag)
 $targetHash=(Get-FileHash -LiteralPath $quarantineTarget -Algorithm SHA256).Hash.ToLowerInvariant()
 $ctx['target']=$quarantineTarget;$ctx['targetHash']=$targetHash;$ctx['qdir']=$qdir
 Write-AS01QRecord 'PA25_Q_HASH_BEFORE' ([ordered]@{path=$quarantineTarget;sha256=$targetHash})
 $ctx['stage']='seed_and_scan'
 Write-AS01QSession
 Invoke-Button $w '' @('Inteligência de ameaças','Threat intelligence','Inteligencia de amenazas')
 Set-AS01Value $w 'intelList' @() ($targetHash+' PA25 benign quarantine fixture')
 Invoke-Button $w 'intelImport' @()
 $null=Wait-AS01 {if((Read-AS01Text $w) -match 'Indicadores novos: 1'){$true}} 15 'actual local IOC import'
 Invoke-Button $w '' @('Visão geral','Overview','Vista general')
 $baseline=@(Read-Events)
 Invoke-Button $w 'quick' @('Varredura rápida','Quick scan','Análisis rápido')
 $started=Wait-AS01 {
  $matches=@(Read-Events|Where-Object {$_.Kind -eq 'scan_started' -and $_.ID -notin $baseline.ID})
  if($matches.Count -eq 1){$matches[0]}
 } 15 'new scan start receipt'
 if(@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID -and $_.Kind -eq 'scan_finished'}).Count){throw 'Scan already finished before fault'}
 $snapshot=@(Sample-Own)
 $browser=@($snapshot|Where-Object {$_.name -ieq 'msedgewebview2.exe' -and $_.parent -eq $process.Id})
 if($browser.Count -ne 1){throw 'No unique own WebView2 browser'}
 $row=Get-CimInstance Win32_Process -Filter "ProcessId=$($browser[0].pid)"
 if(!$row -or $row.CreationDate -ne $browser[0].created -or $row.ParentProcessId -ne $process.Id -or !$row.CommandLine -or $row.CommandLine -match '(?i)--type='){throw 'Browser identity changed or ambiguous'}
 $bp=Get-Process -Id $row.ProcessId
 $bp.Kill();if(!$bp.WaitForExit(5000)){throw 'Owned browser did not exit'}
 $recovered=Wait-AS01 {
  $n=Get-ProductWindow
  $new=@(Sample-Own|Where-Object {$_.name -ieq 'msedgewebview2.exe' -and $_.parent -eq $process.Id -and $_.pid -ne $row.ProcessId})
  if($n -and $new.Count -eq 1 -and (Find-AS01Control $n 'quick' @() $buttonType)){$n}
 } 30 'actual replacement browser and UI'
 $w=$recovered
 $ctx['root']=$w
 $finished=Wait-AS01 {
   $events=@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID -and $_.Kind -eq 'scan_finished'})
   if($events.Count -eq 1){$events[0]}elseif($events.Count -gt 1){throw 'Duplicate finish receipt'}
 } 180 'same scan completion receipt'
 $ctx['finishClock']=[Diagnostics.Stopwatch]::StartNew()
 $relevant=@(Read-Events|Where-Object {$_.ScanID -eq $started.ScanID})
 $saved=Read-Authenticated (Join-Path $auditDir ("report-"+$started.ScanID+".json"))
 if(@($relevant|Where-Object {$_.Kind -eq 'scan_started'}).Count -ne 1 -or $relevant.Count -ne 2 -or $finished.Cancelled -or $saved.scan_id -cne $started.ScanID -or $finished.Files -lt 1024){throw 'Scan receipt continuity not established'}
 Write-Host "PA25_Q_PRECONDITION_RECOVERED_RECEIPT id=$($started.ScanID) files=$($finished.Files) bytes=$($finished.Bytes)"
 $ctx['recoveryReceipt']=[ordered]@{scan_id=$started.ScanID;finished_files=$finished.Files;finished_bytes=$finished.Bytes;cancelled=$finished.Cancelled;at_utc=[DateTime]::UtcNow.ToString('o');old_browser_pid=$row.ProcessId}
 # The actual alert and quarantine UI must operate on precisely the unique benign file.
 if(@($saved.findings|Where-Object {$_.path -ieq $quarantineTarget -and $_.evidence -eq 'ioc_match' -and $_.quarantine_eligible}).Count -ne 1){throw 'Expected benign IOC finding absent'}
 $ctx['stage']='open_alerts'
 Invoke-Button $w '' @('Alertas','Alerts','Alertas')
 $ctx['stage']='select_isolate';$ctx['rowNames']=@('Isolar arquivo','Isolate file','Aislar archivo')
 Invoke-AS01QReadyRowAction $w $quarantineTarget $ctx.rowNames 'invoke_isolate'
 $ctx['stage']='confirm_isolate';$ctx['rowNames']=$null
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 $ctx['stage']='verify_isolate'
 $null=Wait-AS01 {if(!(Test-Path -LiteralPath $quarantineTarget)){$true}} 20 'actual quarantine move'
 $meta=@(Get-ChildItem -LiteralPath $qdir -File -Filter '*.json'|ForEach-Object {Get-Content -LiteralPath $_.FullName -Raw|ConvertFrom-Json}|Where-Object {$_.original -ieq $quarantineTarget})
 if($meta.Count -ne 1 -or $meta[0].sha256 -cne $targetHash){throw 'Quarantine metadata identity mismatch'}
 $binary=Join-Path $qdir ($meta[0].id+'.bin')
 $metadataPath=Join-Path $qdir ($meta[0].id+'.json')
 $quarantineHash=(Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
 $originalResidual=Test-Path -LiteralPath $quarantineTarget -PathType Leaf
 Write-AS01QRecord 'PA25_Q_HASH_DURING' ([ordered]@{original=$quarantineTarget;original_exists=$originalResidual;item_id=$meta[0].id;metadata_sha256=$meta[0].sha256;blob_sha256=$quarantineHash})
 if($quarantineHash -cne $targetHash -or $originalResidual){throw 'Quarantine bytes or original absence differ'}
 Write-Host 'PA25_Q_ISOLATION_BYTES_CONFIRMED'
 $ctx['stage']='open_quarantine'
 Invoke-Button $w '' @('Quarentena','Quarantine','Cuarentena')
 $ctx['stage']='select_restore';$ctx['rowNames']=@('Restaurar','Restore')
 Invoke-AS01QReadyRowAction $w $quarantineTarget $ctx.rowNames 'invoke_restore'
 $ctx['stage']='confirm_restore';$ctx['rowNames']=$null
 Invoke-Button $w 'yes' @('Confirmar','Confirm')
 $ctx['stage']='verify_restore'
 $null=Wait-AS01 {if((Test-Path -LiteralPath $quarantineTarget -PathType Leaf) -and !(Test-Path -LiteralPath $binary) -and !(Test-Path -LiteralPath $metadataPath)){$true}} 20 'actual quarantine restore and removal of blob and metadata'
 $restoredHash=(Get-FileHash -LiteralPath $quarantineTarget -Algorithm SHA256).Hash.ToLowerInvariant()
 $blobResidual=Test-Path -LiteralPath $binary
 $metadataResidual=Test-Path -LiteralPath $metadataPath
 Write-AS01QRecord 'PA25_Q_HASH_AFTER' ([ordered]@{path=$quarantineTarget;sha256=$restoredHash;blob_exists=$blobResidual;metadata_exists=$metadataResidual})
 if($restoredHash -cne $targetHash -or $blobResidual -or $metadataResidual){throw 'Restored bytes or residual quarantine state differ'}
 $ctx['stage']='roundtrip_completed'
 Write-AS01QRecord 'PA25_Q_RECOVERY_RECEIPT' $ctx.recoveryReceipt
 Write-AS01QFileState
 Write-Host 'PA25_Q_DIAG_ROUNDTRIP_OBSERVED_NO_MATRIX'

 }catch{
    if(!$ctx.failureCaptured){
        Write-AS01QRecord 'PA25_Q_SEQUENCE_EXCEPTION' ([ordered]@{stage=$ctx.stage;message=$_.Exception.Message;utc=[DateTime]::UtcNow.ToString('o');row_selection=$ctx.rowSelection})
        try{Write-AS01QRelevantUI $ctx.root $null 'sequence_exception';Write-AS01QSession;Write-AS01QFileState}catch{Write-Host "PA25_Q_DIAG_CAPTURE_ERROR $($_.Exception.GetType().FullName)"}
    }
    # The original exception still terminates the only diagnostic attempt.
    throw
 }finally{
    $process.Dispose()
    $script:AS01QDiagnosticActive=$false
 }
}
