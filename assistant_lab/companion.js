/* REQ-044: consented profile, verified scan events, local help and optional local speech. */
(function(root){
'use strict';
function scanSnapshot(state,now){
 if(!state||typeof state!=='object'||!(now instanceof Date)||!Number.isFinite(now.getTime())||typeof state.running!=='boolean')return null;
 const r=state.report;
 if(!r||typeof r.scan_id!=='string'||!/^[a-zA-Z0-9_-]{1,128}$/.test(r.scan_id))return null;
 const finished=typeof r.finished==='string'&&Date.parse(r.finished)>946684800000&&Date.parse(r.finished)<=now.getTime()?r.finished:null;
 const status=state.running?'running':r.cancelled===true?'cancelled':(typeof state.error==='string'&&state.error.length>0)||(typeof r.scan_error==='string'&&r.scan_error.length>0)?'failed':state.done===true&&finished?'completed':null;
 if(!status)return null;
 const integer=n=>Number.isSafeInteger(n)&&n>=0?n:null;
 const scan={id:r.scan_id,state:status,checkedAt:now.toISOString(),mode:['full','quick','custom'].includes(r.scan_mode)?r.scan_mode:'unknown'};
 if(finished)scan.finishedAt=finished;
 if(typeof r.partial==='boolean')scan.partial=r.partial;
 const h=integer(r.heuristic_alerts);if(h!==null)scan.advisoryCount=h;
 // Reported signature records, not files or unique infections.
 // No count if a summary is absent, incomplete or contains inconsistent values.
 if(Array.isArray(r.signature_reports)&&r.signature_reports.length>0&&r.signature_reports.length<=256){
  const counts=r.signature_reports.map(x=>x?.evidence_315?.summary_usable===true?integer(x.evidence_315.signature_records):null);
  if(counts.every(n=>n!==null)){const n=counts.reduce((a,b)=>a+b,0);if(integer(n)!==null)scan.clamDetectionCount=n;}
 }
 return {scan};
}
// Distinguish a reported security detection from an explicit reputation notice.
// Neither the user's message nor the download origin proves a file is safe.
function windowsWarning(q,language){
 const threat=/\b(?:trojan|ransomware|malware|virus|ameaca|threat|amenaza)\s*:/i.test(q)||
  /\b(?:defender|antivirus|seguranca do windows|windows security|seguridad de windows)\b.{0,90}\b(?:detectou|detectado|identificou|encontrou|bloqueou|quarentena|detected|found|blocked|quarantined|detecto|detectado|encontro|bloqueo|cuarentena)\b/.test(q)||
  /\b(?:windows|defender)\b.{0,90}\b(?:bloqueou|blocked|bloqueo)\b.{0,90}\b(?:ameaca|threat|amenaza|virus|malware|trojan)\b/.test(q);
 const reputation=/\b(?:o windows protegeu o seu pc|windows protected your pc|windows protegio su pc|windows protegio tu pc|smartscreen)\b/.test(q);
 const ambiguous=/\b(?:windows bloqueou|windows blocked|windows bloqueo|aplicativo desconhecido|unknown app|aplicacion desconocida)\b/.test(q);
 const kind=threat?'threat':reputation?'reputation':ambiguous?'ambiguous':null;
 if(!kind)return null;
 const messages={
  pt:{
   threat:'Você relatou uma possível detecção de ameaça. Não abra o arquivo nem o restaure da quarentena. Confira o Histórico de proteção na Segurança do Windows e mantenha o Defender ativo; não crie exclusões. Não posso confirmar se é falso positivo.',
   reputation:'A mensagem informada pode ser um aviso de reputação do SmartScreen, distinto de uma detecção de ameaça. Confira a procedência no GitHub oficial do ZEUVORYX e a Segurança do Windows. Se houver ameaça ou dúvida, não abra.',
   ambiguous:'Não consigo confirmar o motivo do bloqueio. Pode ser reputação, ameaça ou outra restrição. Confira a mensagem exata e o Histórico de proteção na Segurança do Windows; não abra o arquivo enquanto houver dúvida.'
  },
  en:{
   threat:'You reported a possible threat detection. Do not open or restore the file from quarantine. Check Protection history in Windows Security; keep Defender enabled and do not add exclusions. I cannot confirm a false positive.',
   reputation:'The reported message may be a SmartScreen reputation warning, not a malware detection. Check the official ZEUVORYX GitHub source and Windows Security. Do not open the file if a threat or uncertainty remains.',
   ambiguous:'I cannot confirm the reason for the block. Check the exact message and Protection history in Windows Security. Do not open the file while uncertain.'
  },
  es:{
   threat:'Has informado una posible detección de amenaza. No abras ni restaures el archivo de cuarentena. Revisa el Historial de protección de Seguridad de Windows; mantén Defender activo y no agregues exclusiones. No puedo confirmar que sea un falso positivo.',
   reputation:'El mensaje indicado puede ser un aviso de reputación de SmartScreen, distinto de una detección de malware. Comprueba el GitHub oficial de ZEUVORYX y Seguridad de Windows. Si existe una amenaza o duda, no abras el archivo.',
   ambiguous:'No puedo confirmar el motivo del bloqueo. Comprueba el mensaje exacto y el Historial de protección en Seguridad de Windows. No abras el archivo mientras haya dudas.'
  }
 };
 return (messages[language]||messages.pt)[kind];
}
function audioIntent(question,language){
 const q=String(question||'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
 const terms={pt:/\b(?:microfones?|alto[ -]?falantes?|audio|som|fones?|headset|me ouvir|me ouve|me escut(?:a|ar|ando)|caixa de som)\b/,en:/\b(?:microphone|microphones|mic|speaker|speakers|sound|audio|headphones|headset)\b/,es:/\b(?:microfono|microfonos|altavoz|altavoces|parlantes?|sonido|audio|auriculares|audifonos)\b/};
 return (terms[language]||terms.pt).test(q);
}
function supportRouteSingle(question,language,core,items){
 const q=String(question||'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
 const warning=windowsWarning(q,language);
 if(warning&&language!=='pt')return {text:warning,guide:null};
 if(language==='en'&&audioIntent(q,language))return {text:'Check the selected output, volume and sound test in Windows Settings > System > Sound.',guide:null};
 if(language==='es'&&audioIntent(q,language))return {text:'Comprueba la salida elegida, el volumen y la prueba de sonido en Configuración de Windows > Sistema > Sonido.',guide:null};
 if(language==='pt'){
  const intents=warning?[warning]:[];
  if(/\b(que dia|qual (?:e a )?data|data de hoje|que horas|hora atual)\b/.test(q))intents.push(new Intl.DateTimeFormat('pt-BR',{dateStyle:'full',timeStyle:'short'}).format(new Date())+' (relógio local do Windows).');
  if(audioIntent(q,language))intents.push('Para verificar o áudio, abra Configurações do Windows > Sistema > Som, confira o dispositivo de saída, volume e teste de som. Ainda não tenho leitura confirmada dos dispositivos ou serviços de áudio.');
  if(/pc.*lento|computador.*lento|lentidao/.test(q))intents.push('Para investigar lentidão, confira CPU, memória e disco no Gerenciador de Tarefas. Ainda não tenho medições confirmadas desses recursos.');
  if(/\b(exclui|excluir|apaga|apagar|deleta|deletar)\b/.test(q))intents.push('Não vou apagar arquivos automaticamente.');
  // A Windows security warning takes precedence over all visual guidance.
  if(warning)return {text:intents.join(' '),guide:null};
  // Keep single-topic review and performance guides below. Never route
  // a mixed request or a preservation constraint to the deletion review.
  if(intents.length>1)return {text:intents.join(' '),guide:null};
  if(intents.length && /\b(sem|nao)\b.*\b(exclui|excluir|apaga|apagar|deleta|deletar)\b/.test(q))return {text:intents[0],guide:null};
  if(/\b(exclui|excluir|apaga|apagar|deleta|deletar)\b/.test(q))return {text:'Não vou apagar arquivos automaticamente. Revise os alertas antes de decidir.',guide:'alertas'};
  if(/pc.*lento|computador.*lento|lentidao/.test(q))return {text:'Ainda não tenho uma leitura confirmada da memória e do disco. Feche programas que não está usando, confira o espaço livre e aguarde a varredura terminar antes de abrir outros programas pesados.',guide:'ferramentas'};
  if(intents.length)return {text:intents[0],guide:null};
  if(/tela azul|reiniciar|stop code/.test(q))return {text:'Uma tela azul não comprova vírus. Apareceu O Windows protegeu o seu PC ou um erro pedindo para reiniciar? Se for erro grave, aguarde a reinicialização, desligue normalmente se possível e procure ajuda se persistir.',guide:null};
  if(/sonic|video.*\b(jogo|classics)\b|\b(jogo|classics)\b.*video/.test(q))return {text:'Não consegui confirmar por que o vídeo falhou. Posso mostrar a sala Classics. Não achei um bom, deixo sem vídeo por enquanto?',guide:'sala de jogos'};
  if(/\bzeuvoryx\b/.test(q)&&/\b(confiavel|segur[oa]|confianca|confiar|confio)\b/.test(q))return {text:'O ZEUVORYX é um scanner complementar em edição LAB. Mantenha o Microsoft Defender ativo. A cobertura depende dos motores disponíveis e dos arquivos acessíveis; o produto ainda exige validação no Windows. Procedência e integridade devem ser conferidas; não há garantia de proteção completa.',guide:null,source:'ZEUVORYX LAB'};
  if(/varredura|scan/.test(q)&&/sem internet|offline/.test(q))return {text:'A análise de arquivos locais pode funcionar sem internet. Consultas e atualizações online podem ficar indisponíveis.',guide:/\bdefender\b/.test(q)?'Motor Defender':/\bcompleta\b/.test(q)?'varredura completa':'varredura rápida'};
  if(/\b(varredura|scan|verificacao|analise)\b/.test(q)&&/\b(onde|localizar|mostrar|como faco|como iniciar|como abrir)\b/.test(q)){
   const full=/\b(completa|completo|full)\b/.test(q),quick=/\b(rapida|rapido|quick)\b/.test(q),defender=/\bdefender\b/.test(q);
   if(full&&quick)return {text:'A varredura rápida e a completa são opções distintas. Qual delas você quer localizar?',guide:null};
   const target=defender?(full?'verificação completa Defender':quick?'verificação rápida Defender':'Motor Defender'):(full?'varredura completa':'varredura rápida');
   return {text:'Para localizar '+target+', confira o controle indicado; a análise só começa se você escolher iniciar.',guide:target,explicitGuide:true};
  }
 }
 return {...core.answer(question,language,items),guide:null};
}
// Explicitly delimited independent questions can be answered separately; do not
// split arbitrary conjunctions, or route more than one visual target at once.
function supportRoute(question,language,core,items){
 const raw=String(question||'');
 const q=raw.normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
 if(language!=='pt'||windowsWarning(q,language))return supportRouteSingle(raw,language,core,items);
 const parts=raw.split(/[?;]\s*|,\s*(?=(?:por que|porque|como|onde|qual|que horas|meu|minha)\b)|\s+e\s+(?=(?:por que|porque|como|onde|qual|que horas|meu|minha)\b)/iu).map(p=>p.trim()).filter(Boolean);
 if(parts.length<=1)return supportRouteSingle(raw,language,core,items);
 if(parts.length>6)return {text:'Há muitas perguntas juntas. Envie até seis perguntas por vez para que eu possa responder sem omitir informações.',guide:null};
 const results=parts.map(part=>supportRouteSingle(part,language,core,items));
 const guides=[...new Set(results.filter(r=>r.explicitGuide).map(r=>r.guide).filter(Boolean))];
 const sources=[...new Set(results.map(r=>r.source).filter(Boolean))];
 const text=[...new Set(results.map(r=>r.text))].join(' ')+(guides.length>1?' Escolha uma ferramenta por vez para eu destacar.':'');
 return {text,guide:guides.length===1?guides[0]:null,source:sources.join(' · ')||null};
}
// The native core owns the facts and source labels. This adapter never
// invents facts, consults the model, or runs a guide for a verified answer.
async function queryVerifiedFact(win,question,language){
 if(typeof win.zeusCoreVerifiedFact!=='function')return null;
 let timer;
 try{
  const x=await Promise.race([
   Promise.resolve(win.zeusCoreVerifiedFact(question,language)),
   new Promise(resolve=>{timer=setTimeout(()=>resolve(null),1000)})
  ]);
  if(x?.handled!==true||typeof x.text!=='string'||!x.text.trim()||x.text.length>32768||
     typeof x.source!=='string'||!(x.source==='offline-knowledge-unavailable'||x.source.startsWith('https://')))return null;
  return {text:x.text,source:x.source,guide:null};
 }catch{return null}finally{clearTimeout(timer)}
}
// AS-00: restricted first creative conversation slice, never a fallback for
// unclassified technical, factual or security-sensitive requests. The native
// bridge independently enforces model integrity, resources and scan exclusion.
function creativeRequest(question,language){
 const q=String(question||'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase().trim().replace(/[.!]$/,'');
 const patterns={
  pt:/^(?:escreva|crie) (?:uma saudacao curta(?: e amigavel)?|um poema curto sobre (?:natureza|amizade|familia)|uma historia curta sobre (?:natureza|amizade|familia))(?: em portugues)?$/,
  en:/^(?:write|create) (?:a short(?: and friendly)? greeting|a short poem about (?:nature|friendship|family)|a short story about (?:nature|friendship|family))(?: in english)?$/,
  es:/^(?:escribe|crea) (?:un saludo breve(?: y amable)?|un poema breve sobre (?:naturaleza|amistad|familia)|una historia breve sobre (?:naturaleza|amistad|familia))(?: en espanol)?$/
 };
 return Boolean(patterns[language]?.test(q));
}
const CREATIVE_COPY={
 pt:{hint:'Experimente: Escreva uma saudação curta e amigável em português.',wait:'Zeus está criando uma resposta local…',stop:'Cancelar resposta',unavailable:'A geração local não está disponível agora. A ajuda e os fatos verificados continuam disponíveis.',cancelled:'Resposta cancelada.',label:'Criação local não verificada; não é diagnóstico nem instrução de segurança.'},
 en:{hint:'Try: Write a short and friendly greeting.',wait:'Zeus is generating a local reply…',stop:'Cancel reply',unavailable:'Local generation is unavailable now. Help and verified facts remain available.',cancelled:'Reply cancelled.',label:'Unverified local creation; not a diagnosis or security instruction.'},
 es:{hint:'Prueba: Escribe un saludo breve y amable.',wait:'Zeus está generando una respuesta local…',stop:'Cancelar respuesta',unavailable:'La generación local no está disponible ahora. La ayuda y los hechos verificados siguen disponibles.',cancelled:'Respuesta cancelada.',label:'Creación local no verificada; no es diagnóstico ni instrucción de seguridad.'}
};
function boundedNative(work,ms){
 let timer;
 return Promise.race([Promise.resolve().then(work),new Promise((_,reject)=>{timer=setTimeout(()=>reject(Error('native timeout')),ms)})]).finally(()=>clearTimeout(timer));
}
function creativeControl(win){
 const c={stopped:false,id:null,cancelSent:false};
 c.cancel=()=>{
  c.stopped=true;
  if(c.id&&!c.cancelSent){c.cancelSent=true;Promise.resolve().then(()=>win.zeusCoreCancel(c.id)).catch(()=>{})}
 };
 return c;
}
async function queryLocalCreation(win,question,language,c,limits={}){
 const rpc=limits.rpc??1500,deadline=Date.now()+(limits.total??34000),interval=limits.interval??200;
 if(!creativeRequest(question,language)||!['zeusCoreStatus','zeusCoreSubmit','zeusCorePoll','zeusCoreCancel'].every(k=>typeof win[k]==='function'))return null;
 let done=false;
 try{
  const status=await boundedNative(()=>win.zeusCoreStatus(),rpc);
  if(c.stopped||status?.runtime_available!==true||status.resources_known!==true||status.security_active!==false||status.closed!==false||status.async?.busy!==false||status.async?.closed!==false)return null;
  // A late native submit still belongs to this control and must be cancelled
  // if its UI request timed out or its user changed identity.
  const submission=Promise.resolve().then(()=>win.zeusCoreSubmit({Kind:'conversation',Language:language,Question:question})).then(id=>{
   if(typeof id!=='string'||!/^[0-9a-f]{32}$/.test(id))throw Error('invalid request id');
   c.id=id;if(c.stopped)c.cancel();return id;
  });
  await boundedNative(()=>submission,rpc);
  while(!c.stopped&&Date.now()<deadline){
   const result=await boundedNative(()=>win.zeusCorePoll(c.id),Math.min(rpc,Math.max(1,deadline-Date.now())));
   if(c.stopped)return null;
   if(result?.id!==c.id)return null;
   if(result.state==='completed'){
    if(result.source!=='unverified-local-generation'||typeof result.text!=='string'||!result.text.trim()||result.text.length>32768)return null;
    done=true;return {text:CREATIVE_COPY[language].label+' '+result.text,source:result.source,guide:null};
   }
   if(result.state!=='pending')return null;
   await new Promise(resolve=>setTimeout(resolve,interval));
  }
  return null;
 }catch{return null}finally{if(!done)c.cancel()}
}
function answerWithGuide(question,language,core,items,request,live=false){
 const a=supportRoute(question,language,core,items);
 // The form appends the successful native observation or a qualified error.
 // Do not pre-announce unavailability before that read completes.
 if(live&&language==='pt')a.text=a.text.replace(/ Ainda não tenho leitura confirmada dos dispositivos ou serviços de áudio\.| Ainda não tenho medições confirmadas desses recursos\./g,'').replace('Ainda não tenho uma leitura confirmada da memória e do disco. ','');
 if(a.guide&&typeof request==='function'){try{const result=request(a.guide);return {...a,text:a.text+' '+(typeof result==='string'&&result?result:(language==='pt'?'Confira a orientação visual.':'Check the visual guide.'))};}catch{}}
 return {...a,text:a.text+(a.guide&&language==='pt'?' Não consegui localizar, me fala o que você vê na tela?':'')};
}
const COPY={
 pt:{title:'ZEUS · Seu assistente inteligente',toggle:'Conversar',close:'Minimizar',name:'Como devo chamar você?',remember:'Lembrar meu nome neste Windows',use:'Continuar',yes:'Sou eu',change:'Trocar nome',forget:'Esquecer meu perfil',voice:'Voz local (quando disponível)',save:'Salvar preferências',q:'Converse com Zeus',ask:'Perguntar',guide:'Mostrar onde fica',privacy:'Só nome e preferências são salvos quando você autoriza.',bad:'Informe um nome válido.',saved:'Perfil salvo neste usuário Windows.',unsaved:'Não consegui salvar o perfil. O assistente continua nesta sessão.',forgot:'Perfil removido.',forgotSession:'Perfil desta sessão removido. O perfil anterior lembrado neste Windows foi preservado.',forgetFailed:'Não consegui remover o perfil salvo. A conversa desta sessão foi apagada.',unknown:'Estado da varredura indisponível.',idle:'Nenhuma varredura confirmada nesta sessão.',voicefail:'Voz local indisponível; continue pelo texto.',source:'Fonte',noanswer:'Use a ajuda visual para localizar a ferramenta.',status:'Eventos do scanner'},
 en:{title:'ZEUVORYX Assistant',toggle:'Talk',close:'Minimize',name:'What should I call you?',remember:'Remember my name on this Windows account',use:'Continue',yes:'That is me',change:'Change name',forget:'Forget my profile',voice:'Local voice (when available)',save:'Save preferences',q:'Ask about a feature',ask:'Ask',guide:'Show me where',privacy:'Only name and preferences are saved with your consent.',bad:'Enter a valid name.',saved:'Profile saved for this Windows user.',unsaved:'Could not save the profile. Continuing for this session.',forgot:'Profile removed.',forgotSession:'Session profile removed. The previously remembered Windows profile was retained.',forgetFailed:'Could not remove the saved profile. This session conversation was cleared.',unknown:'Scan status unavailable.',idle:'No verified scan in this session.',voicefail:'Local voice unavailable; continue in text.',source:'Source',noanswer:'Use visual guidance to locate the feature.',status:'Scanner events'},
 es:{title:'Asistente ZEUVORYX',toggle:'Conversar',close:'Minimizar',name:'¿Cómo debo llamarte?',remember:'Recordar mi nombre en esta cuenta de Windows',use:'Continuar',yes:'Soy yo',change:'Cambiar nombre',forget:'Olvidar mi perfil',voice:'Voz local (cuando esté disponible)',save:'Guardar preferencias',q:'Pregunta sobre una función',ask:'Preguntar',guide:'Mostrar ubicación',privacy:'Solo se guardan el nombre y las preferencias con tu permiso.',bad:'Introduce un nombre válido.',saved:'Perfil guardado para este usuario de Windows.',unsaved:'No se pudo guardar el perfil. Continuamos en esta sesión.',forgot:'Perfil eliminado.',forgotSession:'Perfil de esta sesión eliminado. Se conservó el perfil anterior recordado en Windows.',forgetFailed:'No se pudo eliminar el perfil guardado. Se borró la conversación de esta sesión.',unknown:'Estado del análisis no disponible.',idle:'No hay análisis confirmado en esta sesión.',voicefail:'Voz local no disponible; continúa por texto.',source:'Fuente',noanswer:'Usa la guía visual para encontrar la función.',status:'Eventos del escáner'}
};
const AUDIO_COPY={
 pt:{missing:'Inventário de áudio indisponível.',error:'Consulta de áudio indisponível.',timeout:'Consulta de áudio ainda sem resposta; resultado não confirmado.',unknownName:'Sem nome',unknownStatus:'estado desconhecido',none:'nenhum dispositivo identificado',intro:'Áudio segundo o Windows. Entrada de áudio (microfone ou outra fonte) — ',output:'. Saída de áudio (alto-falante ou fone) — ',other:' Sem classificação — ',limit:' A lista não confirma funcionamento nem qual dispositivo é o padrão.'},
 en:{missing:'Audio inventory unavailable.',error:'Audio query unavailable.',timeout:'Audio query has not responded; result not confirmed.',unknownName:'Unnamed',unknownStatus:'unknown status',none:'no device identified',intro:'Audio inventory from Windows. Audio input (microphone or other source) — ',output:'. Audio output (speaker or headphones) — ',other:' Unclassified — ',limit:' The list does not verify functionality or the default device.'},
 es:{missing:'Inventario de audio no disponible.',error:'Consulta de audio no disponible.',timeout:'La consulta de audio aún no respondió; resultado no confirmado.',unknownName:'Sin nombre',unknownStatus:'estado desconocido',none:'ningún dispositivo identificado',intro:'Inventario de audio de Windows. Entrada de audio (micrófono u otra fuente) — ',output:'. Salida de audio (altavoz o auriculares) — ',other:' Sin clasificación — ',limit:' La lista no confirma el funcionamiento ni cuál es el dispositivo predeterminado.'}
};
function describeAudio(d,language='pt'){
 const t=AUDIO_COPY[language]||AUDIO_COPY.pt;
 if(!d||d.status!=='observed'||!Array.isArray(d.endpoints))return t.missing;
 const inputs=[],outputs=[],other=[];
 for(const ep of d.endpoints){
  if(!ep||typeof ep!=='object')continue;
  const name=String(ep.FriendlyName||t.unknownName).replace(/\s+/g,' ').trim().slice(0,120);
  const id=String(ep.InstanceId||ep.DeviceID||ep.PNPDeviceID||'');
  const direction=/^SWD\\MMDEVAPI\\\{0\.0\.([01])\./i.exec(id);
  // A friendly name is mutable/localized; do not infer physical direction from it.
  const group=direction?(direction[1]==='1'?inputs:outputs):other;
  group.push(name+' ('+String(ep.Status||t.unknownStatus).slice(0,40)+')');
 }
 const list=a=>a.length?a.join(', '):t.none;
 return t.intro+list(inputs)+t.output+list(outputs)+'.'+(other.length?t.other+list(other)+'.':'')+t.limit;
}
// The Windows bridge allows up to eight seconds. Join an existing request
// until it actually settles, even if one presentation deadline expired.
const audioReads=new WeakMap();
async function queryAudio(win,timeoutMs=9000,language='pt'){
 const t=AUDIO_COPY[language]||AUDIO_COPY.pt;
 let timer;
 try{
  let read=audioReads.get(win);
  if(!read){
   const pending=Promise.resolve().then(()=>win.zvxAssistantAudioInventory());
   read=pending.finally(()=>{if(audioReads.get(win)===read)audioReads.delete(win)});
   audioReads.set(win,read);
  }
  const timedOut=Symbol('audio-timeout');
  const limit=new Promise(resolve=>{timer=setTimeout(()=>resolve(timedOut),timeoutMs)});
  const result=await Promise.race([read,limit]);
  return result===timedOut?t.timeout:describeAudio(result,language);
 }catch{return t.error}
 finally{clearTimeout(timer)}
}

const STT_COPY={
 pt:{start:'Usar microfone (até 6 s)',stop:'Cancelar microfone',wait:'Microfone solicitado. Aguarde a captura e o reconhecimento local.',ready:'Texto reconhecido. Revise antes de perguntar.',silence:'Nenhuma fala identificada. Tente novamente ou digite.',unavailable:'Microfone ou reconhecimento local indisponível. Continue pelo texto.',cancelled:'Microfone cancelado.',confirm:'Confirme seu perfil antes de usar o microfone.'},
 en:{start:'Use microphone (up to 6 s)',stop:'Cancel microphone',wait:'Microphone requested. Wait for local capture and recognition.',ready:'Speech recognized. Review before submitting.',silence:'No speech recognized. Try again or type.',unavailable:'Microphone or local recognition unavailable. Continue by typing.',cancelled:'Microphone cancelled.',confirm:'Confirm your profile before using the microphone.'},
 es:{start:'Usar micrófono (hasta 6 s)',stop:'Cancelar micrófono',wait:'Micrófono solicitado. Espera la captura y el reconocimiento local.',ready:'Texto reconocido. Revísalo antes de preguntar.',silence:'No se reconoció voz. Intenta otra vez o escribe.',unavailable:'Micrófono o reconocimiento local no disponible. Continúa por texto.',cancelled:'Micrófono cancelado.',confirm:'Confirma tu perfil antes de usar el micrófono.'}
};
function install(doc,win,core,articles){
 if(!core||doc.getElementById('zCompanion'))return null;
 const header=doc.querySelector('main header');if(!header)return null;
 const lang=()=>String(doc.documentElement.lang||'pt').split('-')[0].toLowerCase();
 const tr=()=>COPY[lang()]||COPY.pt;
 const E=(tag,id,txt)=>{const n=doc.createElement(tag);if(id)n.id=id;if(txt)n.textContent=txt;return n};
 const B=(id)=>{const n=E('button',id);n.type='button';return n};
 const card=E('div','zCompanion');card.className='card';
 const style=E('style','zCompanionCSS');style.textContent='#zCompanion{margin:10px 0;padding:10px;overflow-wrap:anywhere}#zCompanionTop{display:flex;align-items:center;gap:10px;flex-wrap:wrap}#zCompanionTop h2{margin:0;flex:1;font-size:1rem}#zCompanionFace{width:92px;height:124px;display:grid;place-items:center;position:relative;flex:none}#zCompanionPortrait{width:100%;height:100%;object-fit:contain;transform-origin:50% 96%;filter:drop-shadow(0 2px 3px #0005)}#zCompanionFace.speaking #zCompanionPortrait{animation:zCompanionSpeak .8s ease-in-out infinite alternate}@keyframes zCompanionSpeak{to{transform:rotate(2deg) translateY(-2px)}}@media(prefers-reduced-motion:reduce){#zCompanionFace.speaking #zCompanionPortrait{animation:none}}#zCompanionDetails[hidden],#zCompanionIdentity[hidden],#zCompanionConfirm[hidden]{display:none!important}#zCompanionDetails input[type=text],#zCompanionDetails input[type=search]{max-width:100%;min-width:140px}#zCompanionDetails .zCompanionRow{display:flex;gap:8px;align-items:center;flex-wrap:wrap;margin:6px 0}#zCompanionEvents{max-height:110px;overflow:auto;margin:4px 0;padding-left:1.25rem}#zCompanionDetails label{margin:5px 0;display:block}';
 doc.head.append(style);
 const top=E('div','zCompanionTop'),face=E('div','zCompanionFace');face.setAttribute('aria-hidden','true');const portrait=E('img','zCompanionPortrait');portrait.alt='';if(typeof win.ZvxCompanionRobot==='string'&&win.ZvxCompanionRobot.startsWith('data:image/webp;base64,')){portrait.src=win.ZvxCompanionRobot;face.append(portrait)}else face.hidden=true;
 let robot3D=null;try{robot3D=win.ZvxRobot3D?.mount(doc)||null}catch{}
 // Same geometry, independent instance; the second reflects only verified scan activity.
 let scanRobot3D=null;try{scanRobot3D=win.ZvxRobot3D?.mount(doc,'zCompanionRobot3DSecond')||null}catch{}
 const title=E('h2','zCompanionTitle'),toggle=B('zCompanionToggle');toggle.setAttribute('aria-controls','zCompanionDetails');
 const greeting=E('p','zCompanionGreeting');greeting.setAttribute('role','status');
 const scanStatus=E('p','zCompanionStatus');scanStatus.setAttribute('role','status');
 const details=E('div','zCompanionDetails'),identity=E('div','zCompanionIdentity'),confirm=E('div','zCompanionConfirm');details.hidden=true;
 const row=()=>{const n=E('div');n.className='zCompanionRow';return n};
 const name=E('input','zCompanionName');name.type='text';name.maxLength=50;name.autocomplete='off';
 const nameLabel=E('label','zCompanionNameLabel');nameLabel.htmlFor=name.id;
 const remember=E('input','zCompanionRemember');remember.type='checkbox';
 const rLabel=E('label','zCompanionRememberLabel'),rText=E('span');rLabel.append(remember,rText);
 const use=B('zCompanionUse'),yes=B('zCompanionYes'),change=B('zCompanionChange'),forget=B('zCompanionForget');
 const pState=E('p','zCompanionProfileStatus');pState.setAttribute('role','status');
 const v=E('input','zCompanionVoice');v.type='checkbox';const vLabel=E('label'),vText=E('span');vLabel.append(v,vText);
 const voiceState=E('p','zCompanionVoiceState');voiceState.setAttribute('role','status');
 const volume=E('input','zCompanionVolume');volume.type='range';volume.min='0';volume.max='100';volume.value='75';volume.step='5';
 const volumeLabel=E('label'),volumeText=E('span');volumeLabel.htmlFor=volume.id;volumeLabel.append(volumeText,volume);
 const save=B('zCompanionSave'),privacy=E('p','zCompanionPrivacy');
 const form=E('form','zCompanionForm'),q=E('input','zCompanionQuestion');q.type='search';q.maxLength=1000;q.autocomplete='off';
 const qLabel=E('label','zCompanionQuestionLabel');qLabel.htmlFor=q.id;
 const ask=B('zCompanionAsk');ask.type='submit';const guide=B('zCompanionGuide'),answer=E('p','zCompanionAnswer');answer.setAttribute('role','status');answer.style.whiteSpace='pre-wrap';
 const mic=B('zCompanionMic'),micCancel=B('zCompanionMicCancel'),micState=E('p','zCompanionMicState');micCancel.hidden=true;micState.setAttribute('role','status');
 const creationStatus=E('p','zCompanionCreationStatus');creationStatus.setAttribute('role','status');const creationCancel=B('zCompanionCreationCancel');creationCancel.hidden=true;
 const creationHint=E('p','zCompanionCreationHint');
 const source=E('p','zCompanionSource'),eventTitle=E('h3','zCompanionEventTitle'),events=E('ul','zCompanionEvents');
 let prof=core.profile({}),confirmed=false,persisted=false,busy=false,chatBusy=false,conversationEpoch=0,lastQuestion='',lastVoice=0,lastSnapshot=null,seen=new Set(),history=[],speakTicket=0,ownUtterance=null,storedName='',activeCreation=null,creationLanguage='';
 let nativeAudio=null,nativePending=false,queuedVoice='',voiceLanguage=lang();
 let micID=0,micActive=null;
 function syncRobot(){try{win.zvxMusic19Speech?.(!!(nativePending||nativeAudio||ownUtterance||micActive))}catch{}if(robot3D){try{robot3D.setState(doc.hidden||details.hidden?'idle':micActive?'listening':face.classList.contains('speaking')?'speaking':chatBusy?'processing':'idle')}catch{}}}
 const micCopy=()=>STT_COPY[lang()]||STT_COPY.pt;
 const voiceEnabled=()=>confirmed&&v.checked&&!details.hidden&&!doc.hidden&&!micActive;
 function stopMic(show=true){
  const current=micActive;if(!current)return;
  micActive=null;syncRobot();clearTimeout(current.timer);micCancel.hidden=true;mic.disabled=false;
  try{Promise.resolve(win.zvxAssistantSTTCancel(current.id)).catch(()=>{})}catch{}
  if(show)micState.textContent=micCopy().cancelled;
 }
 async function startMic(){
  if(micActive||busy||chatBusy||details.hidden||doc.hidden)return;
  const t=micCopy();
  if(!confirmed){micState.textContent=t.confirm;return}
  if(typeof win.zvxAssistantSTTStart!=='function'||typeof win.zvxAssistantSTTPoll!=='function'||typeof win.zvxAssistantSTTCancel!=='function'){micState.textContent=t.unavailable;return}
  stopVoice();
  const current={id:++micID,language:lang(),epoch:conversationEpoch,draft:q.value};
  micActive=current;syncRobot();mic.disabled=true;micCancel.hidden=false;micState.textContent=t.wait;
  const valid=()=>micActive===current&&current.language===lang()&&current.epoch===conversationEpoch&&!details.hidden&&!doc.hidden&&confirmed;
  const deadline=Date.now()+47000;
  // A separate deadline works even if a renderer binding never resolves.
  const timer=current.timer=setTimeout(()=>{if(micActive===current){stopMic(false);micState.textContent=micCopy().unavailable}},47000);
  try{
   const accepted=await win.zvxAssistantSTTStart(current.id,current.language,true);
   if(!valid()){if(accepted){try{Promise.resolve(win.zvxAssistantSTTCancel(current.id)).catch(()=>{})}catch{}}return}
   if(accepted!==true){micState.textContent=t.unavailable;return}
   while(valid()&&Date.now()<deadline){
    const reply=await win.zvxAssistantSTTPoll(current.id);
    if(!valid())return;
    if(reply?.status==='pending'){await new Promise(resolve=>setTimeout(resolve,200));continue}
    if(reply?.status==='ready'&&typeof reply.text==='string'&&reply.text.trim()&&reply.text.length<=8192&&q.value===current.draft){
     q.value=Array.from(reply.text.trim()).slice(0,1000).join('');micState.textContent=t.ready;
    }else if(reply?.status==='silence'){micState.textContent=t.silence}
    else if(reply?.status==='cancelled'){micState.textContent=t.cancelled}
    else{micState.textContent=t.unavailable}
    return;
   }
   if(valid()){stopMic(false);micState.textContent=t.unavailable}
  }catch{if(valid()){stopMic(false);micState.textContent=t.unavailable}}
  finally{clearTimeout(timer);if(micActive===current){micActive=null;syncRobot();micCancel.hidden=true;mic.disabled=false}}
 }
 const voiceVolume=()=>Math.max(0,Math.min(1,Number(volume.value)/100||0));
 function voice(text){
  if(!voiceEnabled()||!text||voiceVolume()===0)return;
  if(nativePending||nativeAudio||ownUtterance){queuedVoice=String(text).slice(0,400);return}
  const clipped=Array.from(String(text)).slice(0,400).join('');
  const spoken=lang()==='pt'?clipped.replace(/ZEUVORYX/g,'Zeuvórix'):clipped;
  const ticket=++speakTicket;
  if(typeof win.zvxAssistantVoiceRender==='function'&&typeof win.Audio==='function'){
   nativePending=true;syncRobot();
   Promise.resolve().then(()=>{if(ticket!==speakTicket||!voiceEnabled())return null;return win.zvxAssistantVoiceRender(ticket,lang(),spoken)}).then(r=>{
    if(ticket!==speakTicket)return;
    nativePending=false;
    if(!voiceEnabled()){syncRobot();return;}
    if(!r||r.status!=='ready'||typeof r.wav!=='string'||r.wav.length>2800000||!/^[A-Za-z0-9+/]+={0,2}$/.test(r.wav)||String(r.language||'').toLowerCase().split('-')[0]!==lang()){browserVoice(spoken,ticket);return}
    const a=new win.Audio('data:audio/wav;base64,'+r.wav);nativeAudio=a;a.volume=voiceVolume();syncRobot();
    a.onplaying=()=>{if(ticket===speakTicket&&voiceEnabled()){face.classList.add('speaking');syncRobot()}};
    a.onended=()=>finishVoice(ticket);
    a.onerror=()=>{if(ticket===speakTicket){nativeAudio=null;browserVoice(spoken,ticket)}};
    Promise.resolve(a.play()).catch(()=>{if(ticket===speakTicket&&nativeAudio===a){nativeAudio=null;browserVoice(spoken,ticket)}});
   }).catch(()=>{if(ticket===speakTicket){nativePending=false;browserVoice(spoken,ticket)}});
   return;
  }
  browserVoice(spoken,ticket);
 }
 function finishVoice(ticket){
  if(ticket!==speakTicket)return;
  face.classList.remove('speaking');ownUtterance=null;nativeAudio=null;nativePending=false;syncRobot();
  const next=queuedVoice;queuedVoice='';if(next&&voiceEnabled())voice(next);
 }
 function browserVoice(text,ticket){
  if(ticket!==speakTicket||!voiceEnabled()){if(ticket===speakTicket)syncRobot();return;}
  if(typeof win.speechSynthesis==='undefined'||typeof win.SpeechSynthesisUtterance!=='function'){voiceState.textContent=tr().voicefail;finishVoice(ticket);return}
  if(win.speechSynthesis.speaking||win.speechSynthesis.pending){voiceState.textContent=tr().voicefail;finishVoice(ticket);return}
  const now=Date.now();
  try {const compatible=win.speechSynthesis.getVoices().filter(x=>x.localService===true&&typeof x.lang==='string'&&x.lang.toLowerCase().split('-')[0]===lang());const local=compatible.find(x=>/Francisca|Jenny|Dalia|Luciana|Joana|Maria|Michelle|Samantha|Zira|Monica|Paulina|Helena|Ava|Aria|Sonia|Elvira/i.test(x.name))||compatible[0];if(!local){voiceState.textContent=tr().voicefail;finishVoice(ticket);return}
   const u=new win.SpeechSynthesisUtterance(text);u.voice=local;u.lang=local.lang;u.volume=voiceVolume();
   u.onstart=()=>{if(ticket===speakTicket&&voiceEnabled()){face.classList.add('speaking');syncRobot()}};u.onend=()=>finishVoice(ticket);u.onerror=()=>{if(ticket===speakTicket){voiceState.textContent=tr().voicefail;finishVoice(ticket)}};
   lastVoice=now;ownUtterance=u;syncRobot();win.speechSynthesis.speak(u);
  }catch{voiceState.textContent=tr().voicefail;finishVoice(ticket)}
 }
 function stopVoice(){const prior=speakTicket++;queuedVoice='';nativePending=false;if(typeof win.zvxAssistantVoiceCancel==='function'&&prior>0){try{Promise.resolve(win.zvxAssistantVoiceCancel(prior)).catch(()=>{})}catch{}}if(nativeAudio){const a=nativeAudio;nativeAudio=null;a.onended=null;a.onerror=null;a.onplaying=null;try{a.pause();a.removeAttribute?.('src');a.load?.()}catch{}}if(ownUtterance){ownUtterance=null;try{win.speechSynthesis.cancel()}catch{}}face.classList.remove('speaking');syncRobot()}
 // Reset interactive identity state without cancelling or changing the scanner itself.
 function resetConversation(){stopMic(false);micState.textContent='';if(activeCreation){activeCreation.cancel();activeCreation=null}creationStatus.textContent='';creationCancel.hidden=true;conversationEpoch++;chatBusy=false;syncRobot();lastQuestion='';q.value='';answer.textContent='';source.textContent='';history=[];renderEvents();stopVoice();lastVoice=0;voiceState.textContent='';}
 function paintWelcome(say=false){const w=core.welcome(prof,lang(),new Date(),confirmed);greeting.textContent=w.text;identity.hidden=!!prof.name;confirm.hidden=!prof.name||confirmed;forget.hidden=!prof.name;change.hidden=!prof.name;save.hidden=!persisted||!confirmed||prof.name!==storedName;if(say)voice(w.text)}
 function translate(){if(voiceLanguage!==lang()){stopMic(false);micState.textContent='';stopVoice();voiceLanguage=lang()}const t=tr();mic.textContent=micCopy().start;micCancel.textContent=micCopy().stop;volumeText.textContent=({pt:'Volume',en:'Volume',es:'Volumen'})[lang()]||'Volume';const cc=CREATIVE_COPY[lang()]||CREATIVE_COPY.pt;if(activeCreation&&creationLanguage!==lang()){activeCreation.cancel();creationStatus.textContent=cc.cancelled}creationHint.textContent=cc.hint;creationCancel.textContent=cc.stop;title.textContent=t.title;toggle.textContent=details.hidden?t.toggle:t.close;toggle.setAttribute('aria-expanded',String(!details.hidden));nameLabel.textContent=t.name;rText.textContent=t.remember;use.textContent=t.use;yes.textContent=t.yes;change.textContent=t.change;forget.textContent=t.forget;vText.textContent=t.voice;save.textContent=t.save;privacy.textContent=t.privacy;qLabel.textContent=t.q;q.placeholder=t.q;ask.textContent=t.ask;guide.textContent=t.guide;eventTitle.textContent=t.status;paintWelcome();if(!lastSnapshot)scanStatus.textContent=t.idle}
 function open(){details.hidden=!details.hidden;if(details.hidden){stopMic();stopVoice()}syncRobot();translate()}
 async function persist(){if(busy)return;busy=true;try{const saved=await win.zvxAssistantProfileSave({name:prof.name,voice:v.checked,reminders:prof.reminders});prof=core.profile(saved);persisted=true;storedName=prof.name;pState.textContent=tr().saved}catch{pState.textContent=tr().unsaved}finally{busy=false;paintWelcome()}}
 async function enter(){if(busy)return;const p=core.profile({name:name.value,voice:v.checked,reminders:true});if(!p.name){pState.textContent=tr().bad;return}resetConversation();prof=p;confirmed=true;name.value='';pState.textContent='';if(remember.checked)await persist();paintWelcome(true)}
 function renderEvents(){events.replaceChildren(...history.map(e=>E('li',null,e.text)))}
 function observe(raw){
  const now=new Date(),s=scanSnapshot(raw,now);
  if(scanRobot3D){try{scanRobot3D.setState(!doc.hidden&&s?.scan.state==='running'?'processing':'idle')}catch{}}
  if(!s){if(raw&&typeof raw.running==='boolean'&&!raw.running&&!raw.done&&!raw.error&&!lastSnapshot)scanStatus.textContent=tr().idle;return;}
  lastSnapshot=s;
  let a=core.alerts(s,lang(),now,seen,prof);if(seen.size>512){seen=new Set([...seen].slice(-256))}
  if(!a.length)return;
  history=[...a,...history].slice(0,5);renderEvents();scanStatus.textContent=a[0].text;voice(a[0].text);
 }
 // The host invokes only after a successful native getScanState response.
 win.zvxAssistantObserve=observe;
 top.append(face);if(robot3D)top.append(robot3D.element);if(scanRobot3D)top.append(scanRobot3D.element);top.append(title,toggle);identity.append(nameLabel,name,rLabel,use);confirm.append(yes);
 const settings=row();settings.append(vLabel,volumeLabel,save,change,forget);
 const qr=row();qr.append(q,ask,guide,mic,micCancel);form.append(qLabel,qr,micState,creationHint,creationStatus,creationCancel);
 details.append(identity,confirm,settings,pState,voiceState,privacy,form,answer,source,eventTitle,events);
 card.append(top,greeting,scanStatus,details);header.after(card);
 toggle.onclick=open;use.onclick=enter;name.addEventListener('keydown',e=>{if(e.key==='Enter'){e.preventDefault();enter()}});
 yes.onclick=()=>{if(busy)return;resetConversation();confirmed=true;v.checked=prof.voice;paintWelcome(true)};
 change.onclick=()=>{if(busy)return;resetConversation();name.value='';pState.textContent=persisted?tr().privacy:'';remember.checked=false;v.checked=false;prof=core.profile({});confirmed=false;paintWelcome();name.focus()};
 forget.onclick=async()=>{if(busy)return;busy=true;resetConversation();v.checked=false;name.value='';try{if(persisted&&prof.name===storedName){if(await win.zvxAssistantProfileForget()!==true)throw Error('forget failed');persisted=false;storedName=''}prof=core.profile({});confirmed=false;pState.textContent=persisted?tr().forgotSession:tr().forgot;remember.checked=false;paintWelcome()}catch{pState.textContent=tr().forgetFailed}finally{busy=false}};
 v.onchange=()=>{if(!v.checked){stopVoice();voiceState.textContent=''}else if(confirmed)voice(greeting.textContent)};
 volume.oninput=()=>{if(voiceVolume()===0){stopVoice();return}if(nativeAudio)nativeAudio.volume=voiceVolume();if(ownUtterance)ownUtterance.volume=voiceVolume()};
 mic.onclick=startMic;micCancel.onclick=()=>stopMic();doc.addEventListener?.('visibilitychange',()=>{if(doc.hidden){stopMic();stopVoice();if(scanRobot3D){try{scanRobot3D.setState('idle')}catch{}}}});win.addEventListener?.('pagehide',()=>{stopMic();stopVoice()});win.addEventListener?.('blur',()=>{stopMic();stopVoice()});
 save.onclick=()=>{if(persisted&&confirmed&&prof.name===storedName)persist()};
 creationCancel.onclick=()=>{if(activeCreation){activeCreation.userCancelled=true;activeCreation.cancel();creationStatus.textContent=(CREATIVE_COPY[lang()]||CREATIVE_COPY.pt).cancelled}};
 form.onsubmit=async e=>{e.preventDefault();if(busy||chatBusy)return;stopMic();const question=q.value.trim();if(!question)return;const epoch=conversationEpoch;chatBusy=true;syncRobot();try{lastQuestion=question;const items=articles[lang()]||articles.pt||[];let fact=null;if(typeof win.zeusCoreVerifiedFact==='function'&&!windowsWarning(question.normalize('NFD').replace(/\p{M}/gu,'').toLowerCase(),lang()))fact=await queryVerifiedFact(win,question,lang());if(epoch!==conversationEpoch)return;let a;
 if(!fact&&creativeRequest(question,lang())){
  const language=lang(),cc=CREATIVE_COPY[language],c=creativeControl(win);activeCreation=c;creationLanguage=language;creationStatus.textContent=cc.wait;creationCancel.hidden=false;
  try{a=await queryLocalCreation(win,question,language,c);if(epoch!==conversationEpoch||language!==lang())return;
   if(!a){creationStatus.textContent=c.stopped&&c.userCancelled?cc.cancelled:cc.unavailable;return}
   creationStatus.textContent='';
  }finally{if(activeCreation===c){activeCreation=null;creationCancel.hidden=true}}
 }else a=fact||answerWithGuide(question,lang(),core,items,win.zvxGuideRequest,true);if(!fact&&lang()==='pt'&&/lent[oa]|lentid|mem[oó]ria|\bram\b|\bcpu\b|disco|armazenamento/i.test(question)){try{const m=await win.zvxAssistantSystemMetrics();const gib=n=>(n/1073741824).toFixed(2)+' GiB';const facts=[];if(Number.isFinite(m.cpu))facts.push('CPU: '+m.cpu.toFixed(1)+'%');if(m.ram_total>0)facts.push('RAM disponível: '+gib(m.ram_available)+' de '+gib(m.ram_total));if(m.disk_total>0)facts.push('Disco '+m.disk_root+': '+gib(m.disk_free)+' livres de '+gib(m.disk_total));a.text+=' '+(facts.length?'Medições locais ('+m.at+'): '+facts.join('; ')+'.':'Medições indisponíveis.');}catch{a.text+=' Consulta nativa indisponível.'}}if(epoch!==conversationEpoch)return;if(!fact&&audioIntent(question,lang())){a.text+=' '+await queryAudio(win,undefined,lang())}if(epoch!==conversationEpoch)return;answer.textContent=(answer.textContent?answer.textContent+'\n\n':'')+'Você: '+question+'\nZeus: '+a.text;answer.textContent=answer.textContent.slice(-12000);source.textContent=a.source?tr().source+': '+a.source:'';voice(a.text)}finally{if(epoch===conversationEpoch){chatBusy=false;syncRobot()}}};
 guide.onclick=()=>{const question=q.value.trim()||lastQuestion;if(question&&typeof win.zvxGuideRequest==='function'){win.zvxGuideRequest(question)}else{const b=doc.getElementById('zGuideOpen');if(b)b.focus();answer.textContent=tr().noanswer}};
 const observer=new win.MutationObserver(translate);observer.observe(doc.documentElement,{attributes:true,attributeFilter:['lang']});translate();
 // No profile voice is activated until a person confirms identity.
 Promise.resolve().then(()=>win.zvxAssistantProfileLoad()).then(raw=>{if(confirmed||prof.name)return;prof=core.profile(raw);persisted=!!prof.name;storedName=prof.name;remember.checked=persisted;if(prof.name){details.hidden=false;translate()}paintWelcome()}).catch(()=>{pState.textContent=tr().unsaved});
 return {observe};
}
if(typeof module==='object'&&module.exports){module.exports={describeAudio,queryAudio,scanSnapshot,install,supportRoute,answerWithGuide,queryVerifiedFact,creativeRequest,creativeControl,queryLocalCreation};return}
install(root.document,root,root.ZvxCompanionCore,root.ZvxCompanionHelp||{});
})(typeof window==='object'?window:globalThis);
