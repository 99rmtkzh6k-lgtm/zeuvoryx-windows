package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// Read-only audit. Errors remain visible; unknown is never reported as protected.
func windowsSecurityAudit() (map[string]any, error) {
 return windowsSecurityAuditContext(context.Background())
}
func windowsSecurityAuditContext(parent context.Context) (map[string]any, error) {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return nil, fmt.Errorf("SystemRoot indisponível")
	}
	ps := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	script := `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
 $r=[ordered]@{defender=$null;firewall=$null;updates=$null;policies=$null;asr=$null;systemHardening=$null;errors=@()}
 try {$d=Get-MpComputerStatus -ErrorAction Stop;$r.defender=[ordered]@{antivirus=$d.AntivirusEnabled;realTime=$d.RealTimeProtectionEnabled;behavior=$d.BehaviorMonitorEnabled;signatureAge=$d.AntivirusSignatureAge;signatureVersion=$d.AntivirusSignatureVersion;runningMode=$d.AMRunningMode;tamper=$d.IsTamperProtected;ioav=$d.IoavProtectionEnabled;nis=$d.NISEnabled}} catch {$r.errors+= 'Defender indisponível ou acesso negado'}
 try {$p=Get-MpPreference -ErrorAction Stop;$r.policies=[ordered]@{controlledFolders=$(if($null -ne $p.EnableControlledFolderAccess){[int]$p.EnableControlledFolderAccess});networkProtection=$(if($null -ne $p.EnableNetworkProtection){[int]$p.EnableNetworkProtection})}} catch {$r.errors+='Políticas de ransomware e rede indisponíveis ou acesso negado'}
 try {$r.firewall=@(Get-NetFirewallProfile -PolicyStore ActiveStore -ErrorAction Stop | ForEach-Object {[ordered]@{name=$_.Name;enabled=($_.Enabled.ToString() -eq 'True')}})} catch {$r.errors+='Firewall indisponível ou acesso negado'}
 try {$o=Get-CimInstance Win32_OperatingSystem -ErrorAction Stop;$r.updates=[ordered]@{os=$o.Caption;version=$o.Version;build=$o.BuildNumber;lastBoot=$o.LastBootUpTime.ToString('o')}} catch {$r.errors+='Versão do sistema indisponível'}
 try {$p=Get-MpPreference -ErrorAction Stop;$ids=@($p.AttackSurfaceReductionRules_Ids);$actions=@($p.AttackSurfaceReductionRules_Actions);$rows=@();for($i=0;$i -lt [Math]::Min($ids.Count,$actions.Count);$i++){if($ids[$i]){$rows+= [ordered]@{id=[string]$ids[$i];action=[int]$actions[$i]}}};$r.asr=[ordered]@{rules=$rows;cloudReporting=$(if($null -ne $p.MAPSReporting){[int]$p.MAPSReporting});pua=$(if($null -ne $p.PUAProtection){[int]$p.PUAProtection})}} catch {$r.errors+='Regras ASR indisponíveis ou acesso negado'}
 $hard=[ordered]@{secureBoot=$null;diskProtection=$null;rdpAllowed=$null}
 try {$hard.secureBoot=Confirm-SecureBootUEFI -ErrorAction Stop} catch {$r.errors+='Secure Boot não verificado'}
 try {$b=Get-BitLockerVolume -MountPoint $env:SystemDrive -ErrorAction Stop;$hard.diskProtection=[string]$b.ProtectionStatus} catch {$r.errors+='BitLocker não verificado'}
 try {$v=Get-ItemProperty -LiteralPath 'HKLM:\SYSTEM\CurrentControlSet\Control\Terminal Server' -Name fDenyTSConnections -ErrorAction Stop;$hard.rdpAllowed=($v.fDenyTSConnections -eq 0)} catch {$r.errors+='Configuração RDP não verificada'}
 $r.systemHardening=$hard
 $r.posture=[ordered]@{elevated=$null;services=@();providers=$null;smartScreen=$null;edgeSmartScreen=$null}
 try {$principal=[Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent());$r.posture.elevated=$principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)} catch {$r.errors+='Elevação não verificada'}
 try {$r.posture.services=@(Get-Service -Name WinDefend,WdNisSvc,MpsSvc,BFE,SecurityHealthService,wscsvc -ErrorAction SilentlyContinue | ForEach-Object {[ordered]@{name=$_.Name;state=[string]$_.Status;start=[string]$_.StartType}})} catch {$r.errors+='Serviços de segurança não verificados'}
 try {$r.posture.providers=@(Get-CimInstance -Namespace root/SecurityCenter2 -ClassName AntiVirusProduct -ErrorAction Stop | Select-Object -ExpandProperty displayName -Unique)} catch {$r.errors+='Registro de antivírus indisponível nesta edição ou sessão'}
 try {$policy=Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' -Name EnableSmartScreen -ErrorAction Stop;if($policy.EnableSmartScreen -in 0,1){$r.posture.smartScreen=if($policy.EnableSmartScreen -eq 1){'Gerenciado: habilitado pela política'}else{'Gerenciado: desabilitado pela política'}}} catch {}
 try {$policy=Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' -Name SmartScreenEnabled -ErrorAction Stop;if($policy.SmartScreenEnabled -in 0,1){$r.posture.edgeSmartScreen=if($policy.SmartScreenEnabled -eq 1){'Gerenciado: habilitado pela política'}else{'Gerenciado: desabilitado pela política'}}} catch {}
 $r.defenderHistory=[ordered]@{source='Microsoft Defender';state='unavailable';windowDays=7;limit=100;entries=@();activeThreats=$null;truncated=$null}
 try {
   $cutoff=(Get-Date).AddDays(-7)
   $recent=@(Get-MpThreatDetection -ErrorAction Stop | Where-Object {$_.InitialDetectionTime -and $_.InitialDetectionTime -ge $cutoff} | Sort-Object InitialDetectionTime -Descending | Select-Object -First 101)
   $r.defenderHistory.truncated=($recent.Count -gt 100)
   $r.defenderHistory.entries=@($recent | Select-Object -First 100 | ForEach-Object {[ordered]@{id=[string]$_.ThreatID;detectionId=[string]$_.DetectionID;when=$_.InitialDetectionTime.ToString('o');actionSuccess=$_.ActionSuccess}})
   $r.defenderHistory.state='available'
 } catch {$r.errors+='Histórico Defender não verificado'}
 try {$r.defenderHistory.activeThreats=@(Get-MpThreat -ErrorAction Stop | Where-Object {$_.IsActive -eq $true}).Count} catch {$r.errors+='Ameaças ativas Defender não verificadas'}
 $r.defenderEvents=[ordered]@{source='Microsoft-Windows-Windows Defender/Operational';state='unavailable';windowDays=7;limit=100;truncated=$null;entries=@()}
 try {
   $log=Get-WinEvent -ListLog 'Microsoft-Windows-Windows Defender/Operational' -ErrorAction Stop
   if(!$log.IsEnabled){throw 'Defender log disabled'}
   $events=@()
   try {$events=@(Get-WinEvent -FilterHashtable @{LogName='Microsoft-Windows-Windows Defender/Operational';Id=@(1116,1117,1118,1119);StartTime=(Get-Date).AddDays(-7)} -MaxEvents 101 -ErrorAction Stop)}
   catch {if($_.FullyQualifiedErrorId -notlike 'NoMatchingEventsFound,*'){throw}}
   $r.defenderEvents.truncated=($events.Count -gt 100)
   $r.defenderEvents.entries=@($events|Select-Object -First 100|ForEach-Object{[ordered]@{eventId=$_.Id;recordId=[string]$_.RecordId;when=$_.TimeCreated.ToUniversalTime().ToString('o')}})
   $r.defenderEvents.state='available'
 } catch {$r.errors+='Eventos de detecção e ação Defender não verificados'}
 $r|ConvertTo-Json -Depth 6 -Compress`
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-Command", script)
 cmd.WaitDelay = 5 * time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	data, e := cmd.Output()
	if e != nil {
		return nil, fmt.Errorf("Não foi possível consultar segurança do Windows: %w", e)
	}
	var r map[string]any
	if e = json.Unmarshal(data, &r); e != nil {
		return nil, fmt.Errorf("Resposta inválida do Windows: %w", e)
	}
	return r, nil
}
