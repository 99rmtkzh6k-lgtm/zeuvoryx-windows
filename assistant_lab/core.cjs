'use strict';

// Isolated, read-only assistant contract. No network, shell, scanner mutation,
// storage or automatic quarantine. The host must supply verified snapshots.
const locales = {
  pt: {
    morning:'Bom dia', afternoon:'Boa tarde', evening:'Boa noite',
    intro:'Olá! Sou o assistente ZEUVORYX. Como você quer que eu chame você?',
    confirm:n=>'É você, '+n+'? Confirme ou escolha outro nome.',
    hello:n=>'Tudo bem, '+n+'? Estou aqui para ajudar.',
    unknown:'Não consegui confirmar o estado da varredura. Confira o painel de relatórios.',
    running:'A varredura está em andamento. O scanner continua trabalhando normalmente.',
    cancelled:'A varredura foi cancelada. O resultado não comprova que todos os arquivos estão seguros.',
    error:'A varredura não terminou normalmente. Confira o relatório antes de tentar novamente.',
    complete:(m,p)=>'A varredura '+m+' terminou.'+(p===true?' A cobertura foi parcial.':p!==false?' A cobertura ainda precisa ser conferida.':' Confira o relatório.'),
    heuristic:n=>'O scanner ZEUVORYX registrou '+n+' alerta(s) consultivo(s). Isso não confirma vírus; revise as evidências.',
    signatures:n=>'O ClamAV reportou '+n+' detecção(ões) por assinatura. Revise os resultados antes de agir.',
    defender:n=>'O Microsoft Defender informa '+n+' ameaça(s) ativa(s). Confira a Segurança do Windows.',
    stale:'Faz tempo desde a última varredura completa registrada. Se for conveniente, considere uma nova análise.',
    never:'Não encontrei registro de uma varredura completa no histórico disponível. Quer revisar as opções de análise?',
    update:v=>'A consulta verificada encontrou uma atualização do ZEUVORYX: '+v+'. Confira a versão e as condições antes de instalar.',
    games:'Quando quiser fazer uma pausa, você pode conhecer a sala de jogos Classics.',
    mode:{full:'completa',quick:'rápida',custom:'personalizada',unknown:'registrada'},
    fallback:'Não tenho uma resposta confiável no material local. Consulte a documentação oficial; a pesquisa inteligente online ainda não está conectada.',
    clam:'ClamAV é um motor antivírus externo de código aberto. A integração utiliza um executável e assinaturas próprios do ClamAV. Não é necessário comprar o ClamAV oficial; confira instalação, licença e atualizações no site oficial.',
    quarantine:'O ZEUVORYX e o Defender têm quarentenas separadas. Revise a origem e a evidência do alerta. Não restaure um arquivo suspeito sem verificar sua legitimidade.',
    fraud:'O ZEUVORYX analisa sinais em textos e links fornecidos pelo usuário. Um alerta é consultivo e não bloqueia todas as fraudes. Não compartilhe dados pessoais, senhas ou códigos.',
    protection:'O ZEUVORYX é um scanner complementar. A proteção residente, quando ativa, é fornecida pelo Microsoft Defender ou outro produto compatível. Mantenha a proteção nativa ativa.',
    ai:'Este assistente local consulta informações verificadas e a ajuda existente. Ainda não é um modelo generativo de conversa livre. O modelo de análise de arquivos é separado.'
  },
  en: {
    morning:'Good morning', afternoon:'Good afternoon', evening:'Good evening',
    intro:'Hello! I am the ZEUVORYX assistant. What should I call you?',
    confirm:n=>'Is that you, '+n+'? Confirm or choose another name.',
    hello:n=>'How are you, '+n+'? I am here to help.',
    unknown:'I could not verify scan status. Check the reports panel.',
    running:'A scan is running. The scanner continues working normally.',
    cancelled:'The scan was canceled. The result does not establish that all files are safe.',
    error:'The scan did not finish normally. Review the report before trying again.',
    complete:(m,p)=>'The '+m+' scan finished.'+(p===true?' Coverage was partial.':p!==false?' Coverage still needs review.':' Review the report.'),
    heuristic:n=>'ZEUVORYX reported '+n+' advisory alert(s). These do not confirm malware; review the evidence.',
    signatures:n=>'ClamAV reported '+n+' signature detection(s). Review the results before acting.',
    defender:n=>'Microsoft Defender reports '+n+' active threat(s). Check Windows Security.',
    stale:'It has been some time since the last recorded full scan. Consider another scan if convenient.',
    never:'No full scan was found in the available history. Would you like to review the scan options?',
    update:v=>'The verified update check found ZEUVORYX '+v+'. Review the version and conditions before installation.',
    games:'When you want a break, you can explore the Classics game lounge.',
    mode:{full:'full',quick:'quick',custom:'custom',unknown:'recorded'},
    fallback:'I do not have a reliable answer in local material. Consult official documentation; online intelligent search is not connected yet.',
    clam:'ClamAV is an external open-source antivirus engine. The integration uses its own executable and signatures. There is no need to purchase official ClamAV; see its website for installation, license and updates.',
    quarantine:'ZEUVORYX and Defender have separate quarantines. Review the source and evidence. Do not restore a suspicious file without verifying legitimacy.',
    fraud:'ZEUVORYX analyzes signals in user-supplied text and links. An alert is advisory and does not block all fraud. Never share passwords, codes or private information.',
    protection:'ZEUVORYX is a complementary scanner. Resident protection, when active, is provided by Microsoft Defender or another compatible product. Keep native protection active.',
    ai:'This local assistant uses verified status and existing help. It is not yet a free-form generative conversational model. The file assessment model is separate.'
  },
  es: {
    morning:'Buenos días', afternoon:'Buenas tardes', evening:'Buenas noches',
    intro:'¡Hola! Soy el asistente ZEUVORYX. ¿Cómo quieres que te llame?',
    confirm:n=>'¿Eres tú, '+n+'? Confirma o elige otro nombre.',
    hello:n=>'¿Cómo estás, '+n+'? Estoy aquí para ayudarte.',
    unknown:'No pude verificar el estado del análisis. Revisa los informes.',
    running:'Hay un análisis en curso. El escáner sigue trabajando normalmente.',
    cancelled:'Se canceló el análisis. El resultado no demuestra que todos los archivos sean seguros.',
    error:'El análisis no terminó normalmente. Revisa el informe antes de volver a intentar.',
    complete:(m,p)=>'Terminó el análisis '+m+'.'+(p===true?' La cobertura fue parcial.':p!==false?' Falta revisar la cobertura.':' Revisa el informe.'),
    heuristic:n=>'ZEUVORYX registró '+n+' alerta(s) consultiva(s). No confirma malware; revisa la evidencia.',
    signatures:n=>'ClamAV informó '+n+' detección(es) por firma. Revisa los resultados antes de actuar.',
    defender:n=>'Microsoft Defender informa '+n+' amenaza(s) activa(s). Revisa Seguridad de Windows.',
    stale:'Ha pasado tiempo desde el último análisis completo registrado. Considera otro análisis cuando convenga.',
    never:'No encontré un análisis completo en el historial disponible. ¿Quieres revisar las opciones?',
    update:v=>'La consulta verificada encontró ZEUVORYX '+v+'. Revisa la versión y condiciones antes de instalar.',
    games:'Cuando quieras hacer una pausa, puedes explorar la sala Classics.',
    mode:{full:'completo',quick:'rápido',custom:'personalizado',unknown:'registrado'},
    fallback:'No tengo una respuesta fiable en el material local. Consulta documentación oficial; la búsqueda inteligente en línea aún no está conectada.',
    clam:'ClamAV es un motor antivirus externo de código abierto. Usa su propio ejecutable y firmas. No necesitas comprar ClamAV oficial; consulta su web para instalación, licencia y actualizaciones.',
    quarantine:'ZEUVORYX y Defender tienen cuarentenas separadas. Revisa la fuente y evidencia. No restaures archivos sospechosos sin verificar su legitimidad.',
    fraud:'ZEUVORYX analiza indicios en textos y enlaces proporcionados por el usuario. Una alerta es consultiva y no bloquea todos los fraudes. No compartas contraseñas, códigos ni datos privados.',
    protection:'ZEUVORYX es un escáner complementario. La protección residente, cuando está activa, corresponde a Microsoft Defender u otro producto compatible. Mantén la protección nativa activa.',
    ai:'Este asistente local usa estados verificados y ayuda existente. Todavía no es un modelo generativo de conversación libre. El modelo de análisis de archivos es independiente.'
  }
};

function words(lang) { return locales[String(lang||'pt').toLowerCase().split('-')[0]] || locales.pt; }
function name(raw) {
  if(typeof raw!=='string') return '';
  const n=raw.normalize('NFC').trim().replace(/\s+/gu,' ');
  return n.length && [...n].length<=50 && /^[\p{L}\p{M}]+(?:[ '\u2019-][\p{L}\p{M}]+)*$/u.test(n) ? n : '';
}
function profile(raw) {
  const p=raw&&typeof raw==='object'?raw:{};
  return { name:name(p.name), voice:p.voice===true, reminders:p.reminders!==false };
}
function welcome(raw,lang,now,confirmed=false) {
  const p=profile(raw), t=words(lang);
  if(!p.name) return {needs:'name',text:t.intro};
  if(!confirmed) return {needs:'confirmation',text:t.confirm(p.name)};
  if(!(now instanceof Date)||!Number.isFinite(now.getTime())) return {needs:null,text:t.hello(p.name)};
  const h=now.getHours(), salutation=h<12?t.morning:h<18?t.afternoon:t.evening;
  return {needs:null,text:salutation+', '+p.name+'!'};
}
function count(n) {return Number.isSafeInteger(n)&&n>=0?n:null;}
function validDate(v,now,maxAge) {
  if(typeof v!=='string'||!v.trim())return false;
  const d=Date.parse(v);
  return Number.isFinite(d)&&d<=now&&now-d<=maxAge;
}
const MIN=60000, DAY=24*60*MIN;
function alerts(snapshot,lang,now,seen=new Set(),preferences={}) {
  const t=words(lang),p=profile(preferences),list=[];
  if(!(now instanceof Date)||!Number.isFinite(now.getTime()))return list;
  const time=now.getTime(),s=snapshot&&typeof snapshot==='object'?snapshot:{};
  const push=(key,text,source,priority='normal')=>{
    if(seen.has(key))return;
    seen.add(key);list.push({key,text,source,priority});
  };
  const scan=s.scan;
  if(scan&&typeof scan.id==='string'&&scan.id&&scan.id.length<=128&&validDate(scan.checkedAt,time,2*MIN)){
    const key='scan:'+scan.id+':';
    if(scan.state==='running') push(key+'running',t.running,'ZEUVORYX');
    if(scan.state==='cancelled')push(key+'cancelled',t.cancelled,'ZEUVORYX');
    if(scan.state==='failed')push(key+'failed',t.error,'ZEUVORYX');
    if(scan.state==='completed'&&validDate(scan.finishedAt,time,DAY)) {
      const m=t.mode[Object.hasOwn(t.mode,scan.mode)?scan.mode:'unknown'];
      push(key+'completed',t.complete(m,scan.partial),'ZEUVORYX');
    }
    const a=count(scan.advisoryCount),b=count(scan.clamDetectionCount);
    if(a!==null&&a>0)push(key+'heuristic:'+a,t.heuristic(a),'ZEUVORYX','review');
    if(b!==null&&b>0)push(key+'clam:'+b,t.signatures(b),'ClamAV','review');
  }
  const def=s.defender;
  if(def&&def.available===true&&validDate(def.checkedAt,time,10*MIN)){
    const n=count(def.activeThreats);
    if(n!==null&&n>0)push('defender:'+n,t.defender(n),'Microsoft Defender','review');
  }
  const u=s.update;
  if(u&&u.verified===true&&u.available===true&&validDate(u.checkedAt,time,DAY)&&typeof u.version==='string'&&/^\d+\.\d+\.\d+(?: LAB)?$/.test(u.version)){
    push('update:'+u.version,t.update(u.version),'verified updater');
  }
  // Only authoritative history may generate a reminder. Never infer a missing
  // scan from an empty current session, cancellation, error or partial scan.
  const history=s.history;
  if(p.reminders&&history&&history.available===true&&validDate(history.checkedAt,time,10*MIN)&&!['running','failed','cancelled'].includes(scan?.state)){
    const last=history.lastCompleteAt;
    if(typeof last==='string'&&validDate(last,time,3650*DAY)&&time-Date.parse(last)>=14*DAY)push('full-reminder:'+now.toDateString(),t.stale,'ZEUVORYX history');
    if(last===null&&history.completeInventory===true)push('full-reminder:'+now.toDateString(),t.never,'ZEUVORYX history');
  }
  if(p.reminders&&s.games&&s.games.available===true&&s.games.visitedToday===false&&validDate(s.games.checkedAt,time,2*MIN))push('games:'+now.toDateString(),t.games,'Classics');
  return list.sort((a,b)=>(a.priority==='review'?0:1)-(b.priority==='review'?0:1));
}
function norm(v){return String(v||'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase().replace(/[^\p{L}\p{N}]+/gu,' ').trim();}
const stop=new Set('o a os as e de da do das dos para por um uma qual que como meu minha eu voce me se em com posso quero what is the a can how i to my do and for you que es como mi me el la los las de para puedo'.split(' '));
function answer(question,lang,articles=[]) {
  const t=words(lang);
  if(typeof question!=='string'||question.length>240||/[<>]/.test(question))return {text:t.fallback,source:null,kind:'unknown'};
  const q=norm(question);
  if(/\bclamav\b/.test(q))return {text:t.clam,source:'https://docs.clamav.net/',kind:'documented'};
  if(/\b(quarentena|quarantine|cuarentena|restauracao|restore|restaurar)\b/.test(q))return {text:t.quarantine,source:'https://learn.microsoft.com/defender-endpoint/restore-quarantined-files-microsoft-defender-antivirus',kind:'documented'};
  if(/\b(fraude|fraudes|golpe|scam|fraud|phishing|estafa)\b/.test(q))return {text:t.fraud,source:'ZEUVORYX',kind:'documented'};
  if(/\b(defender|residente|resident|antivirus|tempo real|real time|tiempo real)\b/.test(q))return {text:t.protection,source:'https://learn.microsoft.com/defender-endpoint/microsoft-defender-antivirus-windows',kind:'documented'};
  if(/\b(ia|ai|inteligencia artificial|artificial intelligence)\b/.test(q))return {text:t.ai,source:'ZEUVORYX',kind:'documented'};
  const tokens=[...new Set(q.split(' ').filter(x=>x.length>=3&&!stop.has(x)))];
  const scored=(Array.isArray(articles)?articles:[]).filter(a=>a&&typeof a.answer==='string'&&typeof a.title==='string').map(a=>{
    const title=norm(a.title).split(' '),tags=norm(a.tags).split(' ');
    return {a,score:tokens.reduce((n,k)=>n+(title.includes(k)?5:0)+(tags.includes(k)?3:0),0)};
  }).sort((a,b)=>b.score-a.score);
  // Require strong match and reject ties; do not invent an answer.
  const best=scored[0];
  if(!best||best.score<5||(scored[1]&&best.score===scored[1].score))return {text:t.fallback,source:null,kind:'unknown'};
  return {text:best.a.answer,source:'ZEUVORYX Help: '+best.a.title,kind:'local-help'};
}
module.exports={profile,welcome,alerts,answer};
