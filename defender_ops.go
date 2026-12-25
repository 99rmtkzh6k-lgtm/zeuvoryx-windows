package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Fixed operations only; no user-controlled command or argument is executed.
type defenderOperation struct {
	script  string
	timeout time.Duration
}

var defenderOperations = map[string]defenderOperation{
    "network-audit": {`$before=(Get-MpPreference -ErrorAction Stop).EnableNetworkProtection; if ($null -eq $before -or [int]$before -notin 0,2) { throw 'Modo indisponível ou configuração existente preservada' }; if ([int]$before -eq 0) { Set-MpPreference -EnableNetworkProtection AuditMode -ErrorAction Stop }; $after=(Get-MpPreference -ErrorAction Stop).EnableNetworkProtection; if ($null -eq $after -or [int]$after -ne 2) { throw 'Modo de auditoria não confirmado' }; [ordered]@{message='Modo de auditoria confirmado pela configuração';before=[int]$before;after=[int]$after}`, 2 * time.Minute},
    "folder-audit": {`$before=(Get-MpPreference -ErrorAction Stop).EnableControlledFolderAccess; if ($null -eq $before -or [int]$before -notin 0,2) { throw 'Modo indisponível ou configuração existente preservada' }; if ([int]$before -eq 0) { Set-MpPreference -EnableControlledFolderAccess AuditMode -ErrorAction Stop }; $after=(Get-MpPreference -ErrorAction Stop).EnableControlledFolderAccess; if ($null -eq $after -or [int]$after -ne 2) { throw 'Modo de auditoria não confirmado' }; [ordered]@{message='Modo de auditoria confirmado pela configuração';before=[int]$before;after=[int]$after}`, 2 * time.Minute},
    "realtime-on": {`$before=Get-MpComputerStatus -ErrorAction Stop; if ($before.AntivirusEnabled -ne $true -or $before.AMRunningMode -ne 'Normal') { throw 'Defender indisponível como antivírus primário' }; if ($before.RealTimeProtectionEnabled -ne $true) { Set-MpPreference -DisableRealtimeMonitoring $false -ErrorAction Stop }; $after=Get-MpComputerStatus -ErrorAction Stop; if ($after.RealTimeProtectionEnabled -ne $true -or $after.AMRunningMode -ne 'Normal') { throw 'Ativação não confirmada; consulte as políticas do Windows' }; [ordered]@{message='Proteção em tempo real confirmada pelo Defender';before=$before.RealTimeProtectionEnabled;after=$after.RealTimeProtectionEnabled}`, 2 * time.Minute},
    "asr-audit": {`$id='d4f940ab-401b-4efc-aadc-ad5f3c50688a'; $pref=Get-MpPreference -ErrorAction Stop; $ids=@($pref.AttackSurfaceReductionRules_Ids | Where-Object {$_}); $actions=@($pref.AttackSurfaceReductionRules_Actions | Where-Object {$null -ne $_}); if ($ids.Count -ne $actions.Count) { throw 'Preferências ASR inconsistentes' }; $index=[Array]::IndexOf($ids,$id); if ($index -ge 0 -and [int]$actions[$index] -ne 2) { throw 'Regra já configurada; preserve a política existente' }; if ($index -lt 0) { Add-MpPreference -AttackSurfaceReductionRules_Ids $id -AttackSurfaceReductionRules_Actions AuditMode -ErrorAction Stop }; $after=Get-MpPreference -ErrorAction Stop; $observed=@($after.AttackSurfaceReductionRules_Actions); $index=[Array]::IndexOf(@($after.AttackSurfaceReductionRules_Ids),$id); if ($index -lt 0 -or $index -ge $observed.Count -or [int]$observed[$index] -ne 2) { throw 'Auditoria ASR não confirmada' }; [ordered]@{message='Auditoria ASR de processos filhos do Office confirmada pela configuração';rule=$id;after=2}`, 2 * time.Minute},
    "network-block": {`$status=Get-MpComputerStatus -ErrorAction Stop; if (-not $status.AntivirusEnabled -or -not $status.RealTimeProtectionEnabled) { throw 'Defender em tempo real indisponivel' }; $before=(Get-MpPreference -ErrorAction Stop).EnableNetworkProtection; if ($null -eq $before) { throw 'Preferencia indisponivel' }; Set-MpPreference -EnableNetworkProtection Enabled -ErrorAction Stop; $after=(Get-MpPreference -ErrorAction Stop).EnableNetworkProtection; if ($null -eq $after -or [int]$after -ne 1) { throw 'Configuracao nao confirmada; consulte as politicas do Windows' }; [ordered]@{message='Proteção de rede em modo de bloqueio configurada; eficácia depende do Windows';before=[int]$before;after=[int]$after}`, 2 * time.Minute},
    "folder-block": {`$status=Get-MpComputerStatus -ErrorAction Stop; if (-not $status.AntivirusEnabled -or -not $status.RealTimeProtectionEnabled) { throw 'Defender em tempo real indisponivel' }; $before=(Get-MpPreference -ErrorAction Stop).EnableControlledFolderAccess; if ($null -eq $before) { throw 'Preferencia indisponivel' }; Set-MpPreference -EnableControlledFolderAccess Enabled -ErrorAction Stop; $after=(Get-MpPreference -ErrorAction Stop).EnableControlledFolderAccess; if ($null -eq $after -or [int]$after -ne 1) { throw 'Configuracao nao confirmada; consulte as politicas do Windows' }; [ordered]@{message='Proteção de pastas em modo de bloqueio configurada; eficácia depende do Windows';before=[int]$before;after=[int]$after}`, 2 * time.Minute},
    "remediate": {`$status=Get-MpComputerStatus -ErrorAction Stop; if (-not $status.AntivirusEnabled) { throw 'Defender indisponivel ou desativado' }; $before=@(Get-MpThreat -ErrorAction Stop | Where-Object { $_.IsActive -eq $true }).Count; if ($before -gt 0) { Remove-MpThreat -ErrorAction Stop | Out-Null }; $after=@(Get-MpThreat -ErrorAction Stop | Where-Object { $_.IsActive -eq $true }).Count; [ordered]@{message='Tratamento consultado; verifique ameaças remanescentes e execute nova varredura';activeBefore=$before;activeAfter=$after}`, 20 * time.Minute},
	"quick":   {`$requested=Get-Date; Start-MpScan -ScanType QuickScan -ErrorAction Stop | Out-Null; $result=[ordered]@{message='Comando aceito pelo Defender; conclusão da solicitação não confirmada.';requestState='accepted';scanState='unconfirmed';requestedUtc=$requested.ToUniversalTime().ToString('o');scanMode='quick';eventQueryState='unavailable';events=@();threatCount=$null}; try {$rows=@(Get-WinEvent -FilterHashtable @{LogName='Microsoft-Windows-Windows Defender/Operational';Id=1000,1001,1002;StartTime=$requested} -MaxEvents 257 -ErrorAction Stop); if($rows.Count -gt 256){$result.eventQueryState='truncated'}else{$result.eventQueryState='observed'}; $result.events=@($rows | Select-Object -First 256 | Sort-Object RecordId | ForEach-Object {$xml=[xml]$_.ToXml();$scanId='';foreach($field in $xml.Event.EventData.Data){if($field.Name -match '^(Scan[ _-]?ID)$'){$scanId=[string]$field.'#text'}}; [ordered]@{eventId=$_.Id;recordId=$_.RecordId;timeUtc=$_.TimeCreated.ToUniversalTime().ToString('o');scanId=$scanId}}); if($result.eventQueryState -eq 'observed'){$starts=@($result.events | Where-Object {$_.eventId -eq 1000 -and $_.scanId}); if($starts.Count -eq 1){$sid=$starts[0].scanId;$ends=@($result.events | Where-Object {$_.scanId -eq $sid -and $_.recordId -gt $starts[0].recordId -and $_.eventId -in 1001,1002}); $result.observedScanId=$sid; $result.scanState='observed_started'; if($ends.Count -eq 1){if($ends[0].eventId -eq 1001){$result.scanState='observed_completed'}else{$result.scanState='observed_cancelled'}}elseif($ends.Count -gt 1){$result.scanState='ambiguous'}; $result.message='Eventos Defender observados; vínculo exclusivo com esta solicitação não comprovado.'}elseif($starts.Count -gt 1){$result.scanState='ambiguous';$result.message='Múltiplas varreduras Defender observadas; vínculo indeterminado.'}}}catch{if($_.FullyQualifiedErrorId -like 'NoMatchingEventsFound*'){$result.eventQueryState='no_events'}else{$result.eventQueryState='unavailable'}}; $result`, 6 * time.Hour},
	"full":    {`$requested=Get-Date; Start-MpScan -ScanType FullScan -ErrorAction Stop | Out-Null; $result=[ordered]@{message='Comando aceito pelo Defender; conclusão da solicitação não confirmada.';requestState='accepted';scanState='unconfirmed';requestedUtc=$requested.ToUniversalTime().ToString('o');scanMode='full';eventQueryState='unavailable';events=@();threatCount=$null}; try {$rows=@(Get-WinEvent -FilterHashtable @{LogName='Microsoft-Windows-Windows Defender/Operational';Id=1000,1001,1002;StartTime=$requested} -MaxEvents 257 -ErrorAction Stop); if($rows.Count -gt 256){$result.eventQueryState='truncated'}else{$result.eventQueryState='observed'}; $result.events=@($rows | Select-Object -First 256 | Sort-Object RecordId | ForEach-Object {$xml=[xml]$_.ToXml();$scanId='';foreach($field in $xml.Event.EventData.Data){if($field.Name -match '^(Scan[ _-]?ID)$'){$scanId=[string]$field.'#text'}}; [ordered]@{eventId=$_.Id;recordId=$_.RecordId;timeUtc=$_.TimeCreated.ToUniversalTime().ToString('o');scanId=$scanId}}); if($result.eventQueryState -eq 'observed'){$starts=@($result.events | Where-Object {$_.eventId -eq 1000 -and $_.scanId}); if($starts.Count -eq 1){$sid=$starts[0].scanId;$ends=@($result.events | Where-Object {$_.scanId -eq $sid -and $_.recordId -gt $starts[0].recordId -and $_.eventId -in 1001,1002}); $result.observedScanId=$sid; $result.scanState='observed_started'; if($ends.Count -eq 1){if($ends[0].eventId -eq 1001){$result.scanState='observed_completed'}else{$result.scanState='observed_cancelled'}}elseif($ends.Count -gt 1){$result.scanState='ambiguous'}; $result.message='Eventos Defender observados; vínculo exclusivo com esta solicitação não comprovado.'}elseif($starts.Count -gt 1){$result.scanState='ambiguous';$result.message='Múltiplas varreduras Defender observadas; vínculo indeterminado.'}}}catch{if($_.FullyQualifiedErrorId -like 'NoMatchingEventsFound*'){$result.eventQueryState='no_events'}else{$result.eventQueryState='unavailable'}}; $result`, 24 * time.Hour},
	"update":  {`Update-MpSignature -ErrorAction Stop; $d=Get-MpComputerStatus -ErrorAction Stop; [ordered]@{message='Consulta de atualização concluída';version=$d.AntivirusSignatureVersion;age=$d.AntivirusSignatureAge}`, 15 * time.Minute},
	"history": {`$rows=@(Get-MpThreatDetection -ErrorAction Stop | Sort-Object InitialDetectionTime -Descending | Select-Object -First 100 | ForEach-Object {[ordered]@{id=[string]$_.ThreatID;when=[string]$_.InitialDetectionTime;actionSuccess=$_.ActionSuccess;resources=@($_.Resources | Select-Object -First 8)}}); [ordered]@{message='Histórico do Microsoft Defender';detections=$rows}`, 60 * time.Second},
	"updates": {`$session=New-Object -ComObject Microsoft.Update.Session; $search=$session.CreateUpdateSearcher(); $result=$search.Search('IsInstalled=0 and IsHidden=0 and Type=''Software'''); $rows=@($result.Updates | Select-Object -First 100 | ForEach-Object {[ordered]@{title=$_.Title;kb=@($_.KBArticleIDs)}}); [ordered]@{message='Consulta ao Windows Update concluída; nenhuma instalação iniciada';resultCode=[int]$result.ResultCode;count=$result.Updates.Count;updates=$rows}`, 10 * time.Minute},
}

type defenderState struct {
	Running   bool           `json:"running"`
	Operation string         `json:"operation"`
	Error     string         `json:"error"`
	Result    map[string]any `json:"result"`
}
type defenderController struct {
	mu    sync.Mutex
	state defenderState
	run   func(context.Context, string) (map[string]any, error)
	ctx   context.Context
}

func (d *defenderController) status() defenderState { d.mu.Lock(); defer d.mu.Unlock(); return d.state }
func (d *defenderController) start(name string) error {
	op, ok := defenderOperations[name]
	if !ok {
		return fmt.Errorf("Operação não permitida")
	}
	d.mu.Lock()
	if d.state.Running {
		d.mu.Unlock()
		return fmt.Errorf("Outra operação do Windows está em andamento")
	}
	if d.ctx.Err() != nil {
		d.mu.Unlock()
		return d.ctx.Err()
	}
	d.state = defenderState{Running: true, Operation: name}
	d.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(d.ctx, op.timeout)
		defer cancel()
        script := op.script
    switch name {
    case "network-block", "folder-block", "network-audit", "folder-audit", "asr-audit", "realtime-on", "remediate", "update":
        script = `$principal=[Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent()); if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Abra o ZEUVORYX como administrador e confirme novamente a operação' }; ` + script
    }
    result, err := d.run(ctx, script)
		d.mu.Lock()
		defer d.mu.Unlock()
		d.state = defenderState{Operation: name, Result: result}
		if err != nil {
			d.state.Error = err.Error()
		}
	}()
	return nil
}