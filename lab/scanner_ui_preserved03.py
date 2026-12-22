"""Scanner-only UI corrections retained from Build 48; no game dependencies."""
from pathlib import Path
import json
def one(s,a,b):
    if s.count(a)!=1:raise RuntimeError("Scanner UI anchor "+a[:120])
    return s.replace(a,b,1)
def js_json(v):return json.dumps(v,ensure_ascii=True).replace("<",r"\u003c")
def patch_html(s):
    # Use actual scanner counts, never fabricate a heartbeat or declare completion on request.
    s=one(s,"refresh();setInterval(refresh,2000);","refresh();setInterval(refresh,500);")
    s=one(s,"let last=null,series=[],key='',busy=false,confirmResolve=null;",
          "let last=null,series=[],key='',busy=false,confirmResolve=null,z48CancelAt=0,z48LastScan='';")
    s=one(s,"function volume(n){","function volume(n){if(n===null||n===undefined||n===''||!Number.isFinite(Number(n))||Number(n)<0)return zT('Volume indisponível');n=Number(n);")
    s=one(s,"let running=s.running;zSummary(s);","let running=s.running;if(running&&r.scan_id&&z48LastScan&&r.scan_id!==z48LastScan)z48CancelAt=0;if(r.scan_id)z48LastScan=r.scan_id;zSummary(s);")
    s=one(s,"chart(s.files,running);","chart(s.files,running&&!r.inventory_314?.scanner_done);")
    s=one(s,"measureSpeed(s.bytes,running);","measureSpeed(s.bytes,running&&!r.inventory_314?.scanner_done);")
    s=one(s,"el('activity').textContent=series.length?",
          "el('activity').textContent=!running?zT('Motor parado'):series.length?")
    s=one(s,"el('speed').textContent=zT('Velocidade: varredura parada.')",
          "el('speed').textContent=zT('Motor parado')")
    s=one(s,"el('stateTitle').textContent=running?zT('Varredura em andamento'):s.error?",
          "el('stateTitle').textContent=running?(z48CancelAt?zT('Cancelando varredura'):zT('Varredura em andamento')):r.cancelled&&z48CancelAt?zT('Varredura cancelada por você'):s.error?")
    s=one(s,"el('stateText').textContent=s.error||",
          "el('stateText').textContent=running&&z48CancelAt?(Date.now()-z48CancelAt>2000?zT('Cancelamento solicitado; motor ainda encerrando. Limite de 2 segundos excedido.'):zT('Aguardando confirmação de parada do motor.')):s.error||")
    s=one(s,"el('stop').disabled=!running;","el('stop').disabled=!running||!!z48CancelAt;")
    s=one(s,"if(await window.startQuickScan())resetChart();","if(await window.startQuickScan()){z48CancelAt=0;resetChart();}")
    s=one(s,"if(await window.startScan())resetChart();","if(await window.startScan()){z48CancelAt=0;resetChart();}")
    s=one(s,"await window.stopScan();await refresh()","z48CancelAt=Date.now();try{if(await window.stopScan()!==true)z48CancelAt=0;}catch(e){z48CancelAt=0;throw e}await refresh()")
    s=one(s,"const gib=n=>(Number(n)/1073741824).toLocaleString(lang,{maximumFractionDigits:1})+' '+t[12];",
          "const gib=n=>n===null||n===undefined||n===''||!Number.isFinite(Number(n))||Number(n)<0?zT('Volume indisponível'):(Number(n)/1073741824).toLocaleString(lang,{maximumFractionDigits:1})+' '+t[12];")
    s=one(s,"z('zsCapacity').textContent=local?gib(d.local_total):'—';","z('zsCapacity').textContent=local?gib(d.local_total):zT('Volume indisponível');")
    s=one(s,'<button id="z310Startup">Programas de inicialização</button>',"")
    s=one(s,"'z310MaintTitle','z310MaintInfo','z310Drive','z310Clean','z310Startup'",
          "'z310MaintTitle','z310MaintInfo','z310Drive','z310Clean'")
    s=one(s,"[['z310Drive','drive'],['z310Clean','cleanup'],['z310Startup','startup']]",
          "[['z310Drive','drive'],['z310Clean','cleanup']]")
    s=s.replace("Análise local de arquivos. Esta versão não bloqueia a execução de malware nem substitui o Microsoft Defender.",
                "Scanner complementar. Não substitui o Microsoft Defender.")
    s=s.replace("Arquivos examinados por intervalo de atualização de aproximadamente 2 segundos.",
                "Arquivos realmente examinados pelo scanner próprio; atualização a cada 500 ms.")
    s=s.replace("Verificar procedência</button>","Verificar procedência C2PA</button>")
    s=s.replace("A falta de credenciais é inconclusiva.","A falta de credenciais é inconclusiva. Não detecta todos os vídeos de IA.")
    s=one(s,'<h2 id="zAITitle">Inteligência artificial — atividade real</h2>',
          '<h2 id="zAITitle">Inteligência artificial — atividade real</h2><p class="sub">IA auxiliar, não é proteção principal.</p>')
    s=one(s,'<div id="zAIOverview" class="sub" role="status">IA: inicializando modelo</div>',
          '<div id="zAIOverview" class="sub" role="status">IA: inicializando modelo</div><p class="sub">IA auxiliar, não é proteção principal.</p>')
    # Match generated attribute order, not a reserialized DOM.
    translation={
        "en-US":{"Motor parado":"Scanner stopped","Cancelando varredura":"Canceling scan","Varredura cancelada por você":"Scan canceled by you","Cancelamento solicitado; motor ainda encerrando. Limite de 2 segundos excedido.":"Cancellation requested; scanner still shutting down. Two-second limit exceeded.","Aguardando confirmação de parada do motor.":"Waiting for scanner shutdown confirmation.","IA auxiliar, não é proteção principal.":"Auxiliary AI, not primary protection.","Verificar procedência C2PA":"Verify C2PA provenance"},
        "es-ES":{"Motor parado":"Motor detenido","Cancelando varredura":"Cancelando análisis","Varredura cancelada por você":"Análisis cancelado por usted","Cancelamento solicitado; motor ainda encerrando. Limite de 2 segundos excedido.":"Cancelación solicitada; motor aún cerrándose. Límite de dos segundos superado.","Aguardando confirmação de parada do motor.":"Esperando confirmación de detención del motor.","IA auxiliar, não é proteção principal.":"IA auxiliar, no es protección principal.","Verificar procedência C2PA":"Verificar procedencia C2PA"}}
    for lang,values in translation.items():
        values["Volume indisponível"]="Volume unavailable" if lang=="en-US" else "Volumen no disponible"
        values["Scanner complementar. Não substitui o Microsoft Defender."]="Complementary scanner. Does not replace Microsoft Defender." if lang=="en-US" else "Escáner complementario. No sustituye a Microsoft Defender."
        values["Arquivos realmente examinados pelo scanner próprio; atualização a cada 500 ms."]="Actual files examined by the local scanner; refresh every 500 ms." if lang=="en-US" else "Archivos realmente examinados por el escáner propio; actualización cada 500 ms."
    s=one(s,"zCaptureStatic();zPaintStatic();","for(const [lang,v] of Object.entries("+js_json(translation)+"))Object.assign(zCatalog[lang],v);zCaptureStatic();zPaintStatic();")

    # Preserve the scanner status wherever it exists, independent of the retired arcade.
    if "w[0]+': '+(!s.running?w[3]:" in s:
        s=one(s,"w[0]+': '+(!s.running?w[3]:", "w[0]+': '+(!s.running||s.report?.inventory_314?.scanner_done?zT('Motor parado'):")
    return s

if __name__=="__main__":
    p=Path("desktop.html")
    p.write_text(patch_html(p.read_text(encoding="utf-8")),encoding="utf-8")

