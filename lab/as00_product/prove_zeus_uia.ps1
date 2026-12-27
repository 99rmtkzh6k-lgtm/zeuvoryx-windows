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
