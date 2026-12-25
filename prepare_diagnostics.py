from pathlib import Path
import re
p=Path('desktop_windows.go'); s=p.read_text(encoding='utf-8')
def once(s,a,b):
    if s.count(a)!=1: raise ValueError(f'expected one match: {a[:100]!r} ({s.count(a)})')
    return s.replace(a,b,1)
needle='\tif !bind("getScanState", func() map[string]any {'
bindings='''    // Diagnostics is opt-in; recording stays in memory and never uses a network connection.
    var diag diagRecorder
    collectDiag := func() diagSample {
        s.mu.Lock()
        v:=diagSample{At:time.Now().UTC(),ScanRunning:s.running,Files:s.files,Bytes:s.bytes,ScanFinished:!s.report.Finished.IsZero(),ScanCancelled:s.report.Cancelled,Skipped:s.report.Skipped,Findings:len(s.report.Findings),ScanError:s.err!="",MonitorEnabled:monitorEnabled.Load(),Indicators:len(s.scanner.IOC)}
        s.mu.Unlock()
        var mem runtime.MemStats;runtime.ReadMemStats(&mem);v.GoHeapBytes=mem.HeapAlloc
        n:=native.status();v.DefenderRunning=n.Running;v.DefenderOperation=diagOp(n.Operation);v.DefenderError=n.Error!=""
        if n.Operation=="remediate" && !n.Running && n.Error=="" {v.ActiveBefore=diagCount(n.Result["activeBefore"]);v.ActiveAfter=diagCount(n.Result["activeAfter"])}
        return v
    }
    diagCtx, stopDiag:=context.WithCancel(context.Background());defer stopDiag()
    go func(){ticker:=time.NewTicker(2*time.Second);defer ticker.Stop();for{select{case <-diagCtx.Done():return;case <-ticker.C:diag.capture(collectDiag)}}}()
    if !bind("diagStart",func()bool{return diag.begin(time.Now(),collectDiag)}){return}
    if !bind("diagStop",func()bool{return diag.stop(time.Now(),collectDiag)}){return}
    if !bind("diagReport",diag.report){return}
    if !bind("diagExport",func()(string,error){return exportDiag(diag.report())}){return}
'''
s=once(s,needle,bindings+needle);p.write_text(s,encoding='utf-8')
p=Path('desktop.html');s=p.read_text(encoding='utf-8')
s=once(s,'<button data-page="intel">Inteligência de ameaças</button>','<button data-page="intel">Inteligência de ameaças</button><button data-page="diagnostics">Diagnóstico de testes</button>')
s=once(s,"'links','defender','intel'].forEach", "'links','defender','intel','diagnostics'].forEach")
section='''<section id="diagnostics" class="hidden card"><h2>Diagnóstico de testes</h2><p class="sub">Gravação voluntária, local, a cada 2 segundos. Não envia dados à internet. Compartilhe o relatório manualmente no ChatGPT.</p><p class="sub">Até 1.800 amostras recentes (aproximadamente 1 hora). Exportar antes de fechar: a sessão fica apenas na memória. Não inclui nomes de arquivos, caminhos, IPs, mensagens, chaves, senhas nem detalhes brutos dos alertas.</p><div class="actions" style="margin:16px 0"><button class="primary" id="diagBegin">Iniciar gravação</button><button id="diagEnd" disabled>Encerrar gravação</button><button id="diagSave" disabled>Exportar JSON</button></div><p id="diagState" class="sub" role="status">Gravação desligada.</p><pre id="diagView" class="media-report" aria-label="Métricas técnicas"></pre><p id="diagPath" class="sub" style="overflow-wrap:anywhere"></p></section>'''
s=once(s,'<section id="engine"',section+'<section id="engine"')
js='''
let diagBusy=false;
async function diagRefresh(){if(diagBusy)return;diagBusy=true;try{const r=await window.diagReport(),rows=r.samples||[],x=rows.at(-1),p=rows.at(-2);el('diagBegin').disabled=r.recording;el('diagEnd').disabled=!r.recording;el('diagSave').disabled=!rows.length;el('diagState').textContent=(r.recording?'Gravando localmente':'Gravação desligada')+' | Amostras: '+fmt(rows.length)+' | Amostras antigas descartadas: '+fmt(r.old_samples_discarded);if(!x){el('diagView').textContent='Nenhuma amostra.';return}const dt=p?(Date.parse(x.at_utc)-Date.parse(p.at_utc))/1000:0;const rate=p&&x.scan_running&&p.scan_running&&x.bytes>=p.bytes&&dt>0?volume((x.bytes-p.bytes)/dt)+'/s':'Não medido neste intervalo';el('diagView').textContent='Varredura: '+(x.scan_running?'Em andamento':x.scan_finished?'Encerrada':'Inativa')+'\\nArquivos: '+fmt(x.files)+'\\nVolume: '+volume(x.bytes)+'\\nVelocidade: '+rate+'\\nAlertas no último relatório: '+fmt(x.findings)+'\\nIgnorados no último relatório: '+fmt(x.skipped)+'\\nCancelada: '+(x.scan_cancelled?'Sim':'Não')+'\\nErro de varredura: '+(x.scan_error?'Sim':'Não')+'\\nMemória heap Go (não é RAM total): '+volume(x.go_heap_bytes)+'\\nMonitor periódico: '+(x.monitor_enabled?'Ativo':'Inativo')+'\\nIndicadores SHA-256: '+fmt(x.sha256_indicators)+'\\nDefender operação: '+(x.defender_operation||'Nenhuma')+'\\nDefender comando em andamento: '+(x.defender_running?'Sim':'Não')+'\\nErro do comando: '+(x.defender_error?'Sim':'Não')+'\\nAmeaças ativas antes/depois do tratamento: '+(x.defender_active_before??'Não consultado')+' / '+(x.defender_active_after??'Não consultado');}catch(e){el('diagState').textContent='Falha ao consultar diagnóstico.'}finally{diagBusy=false}}
el('diagBegin').onclick=()=>action(async()=>{if(!await ask('Iniciar gravação local? Uma nova sessão substitui a anterior ainda não exportada.'))return;await window.diagStart();el('diagPath').textContent='';await diagRefresh()});
el('diagEnd').onclick=()=>action(async()=>{await window.diagStop();await diagRefresh()});
el('diagSave').onclick=()=>action(async()=>{const path=await window.diagExport();el('diagPath').textContent='Relatório salvo em: '+path+' | Abra essa pasta e envie somente o JSON ao ChatGPT.'});
setInterval(()=>{if(!el('diagnostics').classList.contains('hidden'))diagRefresh()},2000);
'''
s=once(s,'</script></body></html>',js+'</script></body></html>');p.write_text(s,encoding='utf-8')