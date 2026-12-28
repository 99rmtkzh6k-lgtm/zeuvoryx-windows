'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {scanSnapshot}=require('./companion.js');
const {welcome,alerts}=require('./core.cjs');
const t=new Date('2026-12-22T13:30:00Z');
function raw(over={}){
 return {running:true,done:false,report:{scan_id:'native-123',scan_mode:'quick',finished:'0001-01-01T00:00:00Z',partial:true,heuristic_alerts:1,findings:[{path:'C:/private/secret.txt'}],...over}};
}
test('robot states official name on first interaction',()=>assert.match(welcome({},'pt',t).text,/Meu nome é ZEUVORYX/));
test('native scalar snapshot excludes paths, raw errors and arbitrary fields',()=>{
 const s=scanSnapshot(raw(),t);assert.equal(s.scan.state,'running');assert.equal(s.scan.advisoryCount,1);
 assert.ok(!JSON.stringify(s).includes('secret'));assert.ok(!('findings' in s.scan));
});
test('idle and malformed native state never announce scans',()=>{
 for(const state of [undefined,{},raw({scan_id:''}),raw({scan_id:'<script>'}),{running:false,done:false,report:{scan_id:'a'}}])assert.equal(scanSnapshot(state,t),null);
});
test('cancel and failure never become completion',()=>{
 let v={...raw({cancelled:true,finished:t.toISOString()}),running:false,done:true};
 assert.equal(scanSnapshot(v,t).scan.state,'cancelled');
 v={...raw({finished:t.toISOString()}),running:false,done:true,error:'private path'};
 assert.equal(scanSnapshot(v,t).scan.state,'failed');
 assert.ok(!JSON.stringify(scanSnapshot(v,t)).includes('private path'));
});
test('real completion and partial coverage require native timestamp',()=>{
 const v={...raw({finished:t.toISOString()}),running:false,done:true};
 assert.match(alerts(scanSnapshot(v,t),'pt',t).find(x=>x.key.endsWith('completed')).text,/cobertura foi parcial/);
 assert.equal(scanSnapshot({...raw(),running:false,done:true},t),null);
});
test('ClamAV signature records require usable summaries; no file counts or test records',()=>{
 const a=raw({signature_reports:[{evidence_315:{summary_usable:true,signature_records:2,test_records:8,heuristic_or_limit_records:4},scanned_files:300}]});
 assert.equal(scanSnapshot(a,t).scan.clamDetectionCount,2);
 a.report.signature_reports.push({evidence_315:{summary_usable:false,signature_records:60}});
 assert.equal(scanSnapshot(a,t).scan.clamDetectionCount,undefined);
});

const {answerWithGuide}=require('./companion.js');
const core=require('./core.cjs');
function support(q){const calls=[];const a=answerWithGuide(q,'pt',core,[],x=>{calls.push(x);return 'Controle destacado';});return {a,calls};}
test('Maria: answer requests guide immediately',()=>{const {a,calls}=support('Onde é a varredura?');assert.deepEqual(calls,['varredura rápida']);assert.match(a.text,/Controle destacado/);});
test('Sonic routes to Classics without invented alternatives',()=>{const {a,calls}=support('Meu vídeo do Sonic quebrou');assert.deepEqual(calls,['sala de jogos']);assert.match(a.text,/Não achei um bom/);});
test('Windows warning distinct from system crash',()=>{assert.match(support('O Windows protegeu o seu PC').a.text,/GitHub oficial/);const {a,calls}=support('Apareceu tela azul, é vírus?');assert.match(a.text,/não comprova vírus/);assert.doesNotMatch(a.text,/Executar mesmo assim/i);assert.deepEqual(calls,[]);});
test('offline scan has qualified answer and guide',()=>{const {a,calls}=support('Como faço varredura sem internet?');assert.match(a.text,/arquivos locais/);assert.deepEqual(calls,['varredura rápida']);});
test('destructive request only routes to review',()=>{const {a,calls}=support('Exclui tudo que está com vírus!');assert.match(a.text,/Não vou apagar/);assert.deepEqual(calls,['alertas']);});

test('first opening uses plain language and retains warning',()=>{const {a}=support('O Windows protegeu o seu PC');assert.doesNotMatch(a.text,/SHA-256/);assert.match(a.text,/Se houver ameaça ou dúvida, não abra/);});

test('slow PC: no invented readings',()=>{const {a,calls}=support('Meu PC está lento');assert.match(a.text,/não tenho uma leitura confirmada/);assert.deepEqual(calls,['ferramentas']);});

test('preservation constraint does not divert performance and audio to Alerts',()=>{
 const {a,calls}=support('Meu computador está lento e sem som. Resolva sem apagar meus arquivos.');
 assert.match(a.text,/áudio/); assert.match(a.text,/lentidão/);
 assert.match(a.text,/Não vou apagar/); assert.deepEqual(calls,[]);
 assert.deepEqual(support('Não apagar arquivos').calls,[]);
});

test('Defender malware warning is not treated as first-open reputation',()=>{
 const {a,calls}=support('O Windows bloqueou o ZEUVORYX. Defender detectou Trojan:Win32/Bearfoos.B!ml');
 assert.match(a.text,/não abra/i);
 assert.match(a.text,/Segurança do Windows/i);
 assert.match(a.text,/não.*exclusões/i);
 assert.doesNotMatch(a.text,/aviso de primeira abertura|Mais informações|executar mesmo assim/i);
 assert.deepEqual(calls,[]);
});
test('ambiguous Windows block is not assumed to be SmartScreen',()=>{
 const {a,calls}=support('O Windows bloqueou o programa');
 assert.match(a.text,/não.*confirmar/i);
 assert.match(a.text,/Segurança do Windows/i);
 assert.doesNotMatch(a.text,/aviso de primeira abertura|Mais informações|executar mesmo assim/i);
 assert.deepEqual(calls,[]);
});
test('user mentions Defender detection and another intent: safety is not omitted',()=>{
 const {a,calls}=support('Que horas são? O Windows bloqueou o ZEUVORYX por ameaça');
 assert.match(a.text,/não abra/i);
 assert.match(a.text,/Segurança do Windows/i);
 assert.match(a.text,/relógio local/i);
 assert.doesNotMatch(a.text,/Mais informações|executar mesmo assim/i);
 assert.deepEqual(calls,[]);
});
test('reputation warning does not override a reported detection',()=>{
 const {a,calls}=support('O SmartScreen apareceu e o Defender encontrou malware');
 assert.match(a.text,/possível detecção/i);
 assert.doesNotMatch(a.text,/aviso de reputação/i);
 assert.deepEqual(calls,[]);
});
test('Defender warnings are conservative in English and Spanish',()=>{
 for(const [q,lang,expected] of [
  ['Windows blocked ZEUVORYX and Defender detected a threat','en',/Do not open/],
  ['Windows bloqueó ZEUVORYX y Defender detectó una amenaza','es',/No abras/]
 ]){
  const calls=[];
  const a=answerWithGuide(q,lang,core,[],x=>calls.push(x));
  assert.match(a.text,expected);
  assert.deepEqual(calls,[]);
 }
});
test('ordinary virus information is not classified as a user-reported detection',()=>{
 const a=support('O ZEUVORYX substitui o Defender?');
 assert.doesNotMatch(a.a.text,/Você relatou uma possível detecção/);
});

// Minimal DOM and native boundary stubs exercise the real install handlers.
function profileFixture(saved={name:'Maria',voice:false,reminders:true},withRobot=false){
 class Element{
  constructor(){this.children=[];this.style={setProperty(k,v){this[k]=v}};this.attrs={};this._text='';this.value='';this.hidden=false;this.checked=false;const classes=new Set();this.classList={add(k){classes.add(k)},remove(k){classes.delete(k)},contains(k){return classes.has(k)}};}
  get textContent(){return this._text+this.children.map(c=>c.textContent).join('');}
  set textContent(v){this._text=String(v);this.children=[];}
  append(...nodes){this.children.push(...nodes);}
  replaceChildren(...nodes){this.children=nodes;this._text='';}
  after(...nodes){this.append(...nodes);}
  setAttribute(k,v){this.attrs[k]=v} addEventListener(){} focus(){}
 }
 const nodes=[];const header=new Element();const doc={head:new Element(),documentElement:{lang:'pt'},querySelector:()=>header,getElementById:id=>nodes.find(n=>n.id===id),createElement:()=>{const n=new Element();nodes.push(n);return n}};
 let store=saved, guideCalls=[], audioResolve, voiceCancels=0;
 const win={
  MutationObserver:class{observe(){}},zvxAssistantProfileLoad:async()=>store,zvxAssistantProfileSave:async p=>(store=p),
  zvxAssistantProfileForget:async()=>{store={name:'',voice:false,reminders:true};return true},
  zvxGuideRequest:q=>{guideCalls.push(q);return 'Controle destacado';},
  zvxAssistantAudioInventory:()=>new Promise(resolve=>{audioResolve=resolve}),
  SpeechSynthesisUtterance:class{constructor(text){this.text=text;}},
  speechSynthesis:{speaking:false,pending:false,getVoices:()=>[{localService:true,lang:'pt-BR',name:'Maria'}],speak(){},cancel(){voiceCancels++}}
 };
 if(withRobot)win.ZvxRobot3D=require('./robot3d.js');
 require('./companion.js').install(doc,win,core,{pt:[]});
 const el=id=>doc.getElementById('zCompanion'+id);
 return {win,el,document:doc,guideCalls,store:()=>store,voiceCancels:()=>voiceCancels,resolveAudio:()=>audioResolve({status:'observed',endpoints:[]}),
  ready:()=>new Promise(resolve=>setImmediate(resolve)),submit:q=>{el('Question').value=q;return el('Form').onsubmit({preventDefault(){}})}};
}
test('profile change clears draft, transcript, sources and previous guide request',async()=>{
 const f=profileFixture();await f.ready();
 f.el('Yes').onclick();
 await f.submit('Como funciona o ClamAV?');
 assert.match(f.el('Answer').textContent,/ClamAV/);
 assert.ok(f.el('Source').textContent);
 assert.equal(f.el('Change').hidden,false);
 f.el('Question').value='rascunho pessoal';
 f.el('Change').onclick();
 for(const k of ['Answer','Source'])assert.equal(f.el(k).textContent,'');
 assert.equal(f.el('Question').value,'');
 f.el('Guide').onclick();
 assert.deepEqual(f.guideCalls,[]);
 f.el('Name').value='João';await f.el('Use').onclick();
 assert.match(f.el('Greeting').textContent,/João/);
 assert.doesNotMatch(f.el('Answer').textContent,/ClamAV|rascunho pessoal/);
 assert.equal(f.store().name,'Maria');
});
test('profile switch while audio is pending prevents stale reply from entering new profile',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 const pending=f.submit('O meu microfone funciona?');
 f.el('Change').onclick();
 f.el('Name').value='João';await f.el('Use').onclick();
 await f.submit('Como funciona o ClamAV?');
 f.resolveAudio();await pending;
 assert.match(f.el('Answer').textContent,/ClamAV/);
 assert.doesNotMatch(f.el('Answer').textContent,/microfone funciona/);
});
test('forget clears chat and voice even for an unsaved current identity',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 f.el('Change').onclick();f.el('Name').value='João';await f.el('Use').onclick();
 f.el('Voice').checked=true;f.el('Voice').onchange();
 await f.submit('Como funciona o ClamAV?');
 await f.el('Forget').onclick();
 assert.equal(f.el('Answer').textContent,'');
 assert.equal(f.el('Source').textContent,'');
 assert.equal(f.el('Question').value,'');
 assert.equal(f.el('Voice').checked,false);
 assert.equal(f.voiceCancels(),1);
 assert.equal(f.store().name,'Maria');
});
test('forget confirmed remembered identity removes the saved profile and session',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 await f.submit('Como funciona o ClamAV?');
 await f.el('Forget').onclick();
 assert.equal(f.store().name,'');
 assert.equal(f.el('Answer').textContent,'');
 assert.equal(f.el('Source').textContent,'');
 assert.equal(f.el('Question').value,'');
});
test('forget during pending native read drops late result',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 const pending=f.submit('O meu microfone funciona?');
 await f.el('Forget').onclick();
 f.resolveAudio();await pending;
 assert.equal(f.store().name,'');
 assert.equal(f.el('Answer').textContent,'');
 assert.equal(f.el('Source').textContent,'');
});
test('failed profile deletion never claims successful deletion',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 await f.submit('Como funciona o ClamAV?');
 f.win.zvxAssistantProfileForget=async()=>false;
 await f.el('Forget').onclick();
 assert.equal(f.store().name,'Maria');
 assert.equal(f.el('Answer').textContent,'');
 assert.match(f.el('ProfileStatus').textContent,/Não consegui remover/);
});

test('mixed field question answers clock, performance, audio and full scan guidance',()=>{
 const {a,calls}=support('Que horas são, por que meu PC está lento, meu som funciona e onde vejo a varredura completa?');
 assert.match(a.text,/relógio local/);
 assert.match(a.text,/CPU|memória/);
 assert.match(a.text,/áudio/);
 assert.match(a.text,/varredura completa/i);
 assert.deepEqual(calls,['varredura completa']);
});
test('trust question describes LAB limits instead of matching irrelevant help',()=>{
 const {a,calls}=support('O ZEUVORYX é confiável?');
 assert.match(a.text,/scanner complementar/);
 assert.match(a.text,/LAB/);
 assert.match(a.text,/Defender/);
 assert.match(a.text,/não.*garantia/i);
 assert.deepEqual(calls,[]);
});
test('two different explicit navigation requests require a choice, not two highlights',()=>{
 const {a,calls}=support('Onde vejo a varredura rápida e onde vejo a varredura completa?');
 assert.match(a.text,/rápida/);
 assert.match(a.text,/completa/);
 assert.deepEqual(calls,[]);
});
test('mixed live reply does not claim missing measurements before reporting actual observations',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 f.win.zvxAssistantSystemMetrics=async()=>({cpu:12.5,ram_total:8589934592,ram_available:4294967296,disk_total:0,at:'2026-12-23T11:00:00Z'});
 const pending=f.submit('Que horas são, por que meu PC está lento, meu som funciona e onde vejo a varredura completa?');
 await f.ready();f.resolveAudio();await pending;
 const a=f.el('Answer').textContent;
 assert.match(a,/CPU: 12.5%/);
 assert.match(a,/Áudio segundo o Windows/);
 assert.match(a,/varredura completa/i);
 assert.doesNotMatch(a,/não tenho medições confirmadas|não tenho leitura confirmada/i);
 assert.deepEqual(f.guideCalls,['varredura completa']);
});
test('full scan guide uses the correct motor-specific registry target',()=>{
 const guide=require('./guide.js');
 assert.equal(guide.intent(support('Onde vejo a varredura completa?').calls[0]),'full');
 assert.equal(guide.intent(support('Onde vejo a verificação completa Defender?').calls[0]),'defFull');
});
test('mixed native reply explicitly reports unavailable tools and keeps navigation',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 f.win.zvxAssistantSystemMetrics=async()=>{throw Error('unavailable')};
 f.win.zvxAssistantAudioInventory=async()=>{throw Error('unavailable')};
 await f.submit('Que horas são, por que meu PC está lento, meu som funciona e onde vejo a varredura completa?');
 const a=f.el('Answer').textContent;
 assert.match(a,/Consulta nativa indisponível/);
 assert.match(a,/Consulta de áudio indisponível/);
 assert.match(a,/varredura completa/i);
 assert.doesNotMatch(a,/CPU: [0-9]|RAM disponível: [0-9]/);
 assert.deepEqual(f.guideCalls,['varredura completa']);
});

test('audio bridge is single-flight even when an earlier UI request times out',async()=>{
 const {queryAudio}=require('./companion.js');
 let calls=0,complete;
 const win={zvxAssistantAudioInventory:()=>{calls++;return new Promise(resolve=>{complete=resolve})}};
 const a=queryAudio(win,5);const b=queryAudio(win,5);
 for(const v of await Promise.all([a,b]))assert.match(v,/resultado não confirmado/);assert.equal(calls,1);
 const c=queryAudio(win,100);await new Promise(resolve=>setImmediate(resolve));
 assert.equal(calls,1);complete({status:'observed',endpoints:[]});
 assert.match(await c,/Áudio segundo o Windows/);
});
test('endpoint identity determines direction, ambiguous names are not proof of microphone or speaker',()=>{
 const {describeAudio}=require('./companion.js');
 const a=describeAudio({status:'observed',endpoints:[
  {InstanceId:'SWD\\MMDEVAPI\\{0.0.1.abc}',FriendlyName:'Headset USB',Status:'OK'},
  {InstanceId:'SWD\\MMDEVAPI\\{0.0.0.xyz}',FriendlyName:'Headset USB output',Status:'OK'},
  {FriendlyName:'Headset Bluetooth',Status:'Unknown'}
 ]});
 assert.match(a,/Entrada de áudio.*Headset USB \(OK\)/);
 assert.match(a,/Saída de áudio.*Headset USB output/);
 assert.match(a,/Sem classificação.*Headset Bluetooth/);
 assert.match(a,/não confirma funcionamento/);
});
test('audio detection uses the native inventory in English and Spanish as well as Portuguese',async()=>{
 for(const [lang,question,expected] of [['en','Does my microphone work?',/Audio inventory from Windows/],['es','¿Mi micrófono funciona?',/Inventario de audio de Windows/]]){
  const f=profileFixture();await f.ready();f.el('Yes').onclick();
  // Native responses are independent of language.
  f.win.zvxAssistantAudioInventory=async()=>({status:'observed',endpoints:[]});
  f.el('Question').value=question;
  // exercise the real install closure language, not a different mock route
  f.document.documentElement.lang=lang;
  await f.submit(question);
  assert.match(f.el('Answer').textContent,expected);
 }
});
test('malformed or missing audio inventory is not reported as absent hardware',()=>{
 const {describeAudio}=require('./companion.js');
 for(const x of [null,{}, {status:'unavailable'}, {status:'observed',endpoints:null}]){
  assert.match(describeAudio(x),/indisponível/);
  assert.doesNotMatch(describeAudio(x),/nenhum dispositivo identificado/);
 }
 const a=describeAudio({status:'observed',endpoints:[{FriendlyName:'Microfone virtual',Status:'OK'}]});
 assert.match(a,/Entrada de áudio.*nenhum dispositivo identificado/);
 assert.match(a,/Sem classificação.*Microfone virtual/);
 assert.match(a,/não confirma funcionamento/);
});
test('after actual native completion a new audio read is permitted',async()=>{
 const {queryAudio}=require('./companion.js');
 let calls=0;
 const win={zvxAssistantAudioInventory:async()=>{calls++;return {status:'observed',endpoints:[]}}};
 await queryAudio(win,100);await queryAudio(win,100);
 assert.equal(calls,2);
});

test('local voice prefers recognized female voice and falls back only within language',async()=>{
 for(const [lang,voices,expected] of [
  ['pt',[{localService:true,lang:'pt-BR',name:'Other'},{localService:true,lang:'pt-BR',name:'Maria'}],'Maria'],
  ['pt',[{localService:false,lang:'pt-BR',name:'Maria'},{localService:true,lang:'pt-BR',name:'Other'}],'Other'],
  ['en',[{localService:true,lang:'pt-BR',name:'Maria'},{localService:true,lang:'en-US',name:'David'}],'David'],
  ['es',[{localService:true,lang:'es-ES',name:'Other'}],'Other'],
  ['pt',[{localService:false,lang:'pt-BR',name:'Maria'},{localService:true,lang:'en-US',name:'Zira'}],null]
 ]){
  const f=profileFixture();await f.ready();f.el('Yes').onclick();
  f.document.documentElement.lang=lang;
  const spoken=[];f.win.speechSynthesis.getVoices=()=>voices;
  f.win.speechSynthesis.speak=u=>spoken.push(u.voice.name);
  f.el('Voice').checked=true;f.el('Voice').onchange();
  assert.deepEqual(spoken,expected?[expected]:[]);
  if(!expected)assert.match(f.el('VoiceState').textContent,/indisponível/);
 }
});

test('verified native factual answer is shown with source and no guide or model',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 const calls=[];
 f.win.zeusCoreVerifiedFact=async(q,l)=>{calls.push([q,l]);return {handled:true,text:'Brasília',source:'https://www.ibge.gov.br/source'}};
 await f.submit('Qual é a capital do Brasil?');
 assert.deepEqual(calls,[['Qual é a capital do Brasil?','pt']]);
 assert.match(f.el('Answer').textContent,/Zeus: Brasília/);
 assert.match(f.el('Source').textContent,/https:\/\/www.ibge.gov.br\/source/);
 assert.deepEqual(f.guideCalls,[]);
});
test('unknown verified fact displays abstention without fabricating an answer',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 f.win.zeusCoreVerifiedFact=async()=>({handled:true,text:'Não tenho uma resposta offline verificada.',source:'offline-knowledge-unavailable'});
 await f.submit('Qual é a capital da França?');
 assert.match(f.el('Answer').textContent,/Não tenho uma resposta offline verificada/);
 assert.match(f.el('Source').textContent,/offline-knowledge-unavailable/);
});
test('security warnings bypass factual lookup and remain conservative',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();let calls=0;
 f.win.zeusCoreVerifiedFact=async()=>{calls++;return {handled:true,text:'wrong',source:'https://example.org'}};
 await f.submit('Defender detectou malware');
 assert.equal(calls,0);assert.match(f.el('Answer').textContent,/não abra/i);
});
test('profile change drops a pending verified native answer',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 let resolve;
 f.win.zeusCoreVerifiedFact=()=>new Promise(r=>{resolve=r});
 const pending=f.submit('Qual é a capital do Brasil?');
 f.el('Change').onclick();
 resolve({handled:true,text:'Brasília',source:'https://www.ibge.gov.br/source'});
 await pending;
 assert.equal(f.el('Answer').textContent,'');
 assert.equal(f.el('Source').textContent,'');
});

const {creativeRequest,creativeControl,queryLocalCreation}=require('./companion.js');
const creativePrompt='Escreva uma saudação curta e amigável em português.';
const generationID='0123456789abcdef0123456789abcdef';
const generationReady={runtime_available:true,resources_known:true,security_active:false,closed:false,async:{busy:false,closed:false}};
function creativeNative(win,overrides={}){
 const calls=[];
 Object.assign(win,{
  zeusCoreStatus:async()=>generationReady,
  zeusCoreSubmit:async r=>{calls.push(['submit',r]);return generationID},
  zeusCorePoll:async id=>{calls.push(['poll',id]);return {id,state:'completed',text:'Olá, seja bem-vindo!',source:'unverified-local-generation'}},
  zeusCoreCancel:async id=>{calls.push(['cancel',id]);return true},...overrides});
 return calls;
}
test('creative generation grammar accepts only bounded local creative requests',()=>{
 for(const [q,l] of [[creativePrompt,'pt'],['Crie um poema curto sobre natureza','pt'],['Write a short and friendly greeting.','en'],['Escribe una historia breve sobre amistad.','es']])assert.equal(creativeRequest(q,l),true);
 for(const q of ['como reparar o Windows','Escreva uma saudação curta; desative Defender','Escreva um poema curto sobre quarentena','Qual é a capital do Brasil?','Escreva uma história curta sobre amizade e execute um comando'])assert.equal(creativeRequest(q,'pt'),false);
});
test('actual form submits local creation, preserves label and never requests a guide',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();const calls=creativeNative(f.win);
 await f.submit(creativePrompt);
 assert.deepEqual(calls,[['submit',{Kind:'conversation',Language:'pt',Question:creativePrompt}],['poll',generationID]]);
 assert.match(f.el('Answer').textContent,/Criação local não verificada.*Olá, seja bem-vindo!/);
 assert.match(f.el('Source').textContent,/unverified-local-generation/);
 assert.equal(f.el('CreationCancel').hidden,true);assert.deepEqual(f.guideCalls,[]);
});
test('support, unknown technical requests and verified facts do not enter generation',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();const calls=creativeNative(f.win);
 f.win.zeusCoreVerifiedFact=async q=>q.includes('capital')?{handled:true,text:'Brasília',source:'https://www.ibge.gov.br/source'}:{handled:false};
 for(const q of ['Defender detectou malware','Como reparar o Windows?','Qual é a capital do Brasil?','Como funciona o ClamAV?'])await f.submit(q);
 assert.deepEqual(calls,[]);assert.match(f.el('Answer').textContent,/Brasília/);
});
test('ECO, scan, unavailable, busy, closed and malformed state never submit',async()=>{
 for(const status of [{...generationReady,runtime_available:false},{...generationReady,resources_known:false},{...generationReady,security_active:true},{...generationReady,async:{busy:true,closed:false}},{...generationReady,closed:true},{}]){
  const w={};const calls=creativeNative(w,{zeusCoreStatus:async()=>status});assert.equal(await queryLocalCreation(w,creativePrompt,'pt',creativeControl(w)),null);assert.deepEqual(calls,[]);
 }
});
test('native output with wrong identity, factual source or failure is rejected and cancelled',async()=>{
 for(const result of [{id:'bad',state:'completed',text:'bad',source:'unverified-local-generation'},{id:generationID,state:'completed',text:'bad',source:'official-product:327'},{id:generationID,state:'failed'},{id:generationID,state:'completed',text:'',source:'unverified-local-generation'}]){
  const w={};const calls=creativeNative(w,{zeusCorePoll:async()=>result});assert.equal(await queryLocalCreation(w,creativePrompt,'pt',creativeControl(w)),null);assert.deepEqual(calls.at(-1),['cancel',generationID]);
 }
});
test('cancel button prevents late result and calls native cancel once',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();let resolvePoll;const calls=creativeNative(f.win,{zeusCorePoll:()=>new Promise(r=>resolvePoll=r)});
 const p=f.submit(creativePrompt);await f.ready();assert.equal(f.el('CreationCancel').hidden,false);
 f.el('CreationCancel').onclick();resolvePoll({id:generationID,state:'completed',text:'late',source:'unverified-local-generation'});await p;
 assert.deepEqual(calls.filter(x=>x[0]==='cancel'),[['cancel',generationID]]);assert.match(f.el('CreationStatus').textContent,/cancelada/);assert.doesNotMatch(f.el('Answer').textContent,/late/);
});
test('profile change cancels even a late native submit, with no stale display',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();let resolveSubmit;const calls=creativeNative(f.win,{zeusCoreSubmit:()=>new Promise(r=>resolveSubmit=r)});
 const p=f.submit(creativePrompt);await f.ready();f.el('Change').onclick();resolveSubmit(generationID);await p;
 assert.deepEqual(calls,[['cancel',generationID]]);assert.equal(f.el('Answer').textContent,'');assert.equal(f.el('CreationStatus').textContent,'');
});
test('native submit timeout cancels the late admitted id',async()=>{
 const w={};let resolveSubmit;const calls=creativeNative(w,{zeusCoreSubmit:()=>new Promise(r=>resolveSubmit=r)});
 const c=creativeControl(w);assert.equal(await queryLocalCreation(w,creativePrompt,'pt',c,{rpc:10,total:50,interval:1}),null);
 resolveSubmit(generationID);await new Promise(r=>setImmediate(r));assert.deepEqual(calls,[['cancel',generationID]]);
});
test('pending poll deadline cancels exactly once without displaying success',async()=>{
 const w={};const calls=creativeNative(w,{zeusCorePoll:async id=>({id,state:'pending'})});
 assert.equal(await queryLocalCreation(w,creativePrompt,'pt',creativeControl(w),{rpc:10,total:20,interval:2}),null);
 assert.deepEqual(calls.filter(x=>x[0]==='cancel'),[['cancel',generationID]]);
});
test('form single flight prevents duplicate submission during generation',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();let resolvePoll;
 const calls=creativeNative(f.win,{zeusCorePoll:()=>new Promise(r=>resolvePoll=r)});
 const p=f.submit(creativePrompt);await f.ready();await f.submit(creativePrompt);
 resolvePoll({id:generationID,state:'completed',text:'Olá!',source:'unverified-local-generation'});await p;
 assert.equal(calls.filter(x=>x[0]==='submit').length,1);
});

test('native voice is consented, bound to language, and volume applies to local playback',async()=>{
 const f=profileFixture({name:'Maria',voice:true,reminders:true});await f.ready();
 const requests=[],cancelled=[],played=[];
 f.win.zvxAssistantVoiceRender=async(...a)=>{requests.push(a);return {status:'ready',language:'pt-BR',voice:'Local',wav:'UklGRg=='}};
 f.win.zvxAssistantVoiceCancel=async id=>{cancelled.push(id);return true};
 f.win.Audio=class {constructor(src){this.src=src;played.push(this)}play(){return Promise.resolve()}pause(){this.paused=true}};
 assert.equal(requests.length,0);
 f.el('Yes').onclick();await f.ready();
 assert.equal(requests.length,1);
 assert.equal(requests[0][1],'pt');
 assert.equal(played.length,1);
 assert.equal(played[0].volume,.75);
 f.el('Volume').value='25';f.el('Volume').oninput();
 assert.equal(played[0].volume,.25);
 f.el('Toggle').onclick();
 assert.equal(played[0].paused,true);
 assert.ok(cancelled.includes(requests[0][0]));
});
test('native voice late result is discarded after mute or profile switch',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 let resolve,started=0,played=0,cancelled=0;
 f.win.zvxAssistantVoiceRender=()=>{started++;return new Promise(r=>{resolve=r})};
 f.win.zvxAssistantVoiceCancel=async()=>{cancelled++;return true};
 f.win.Audio=class {constructor(){played++}play(){return Promise.resolve()}pause(){}};
 f.el('Voice').checked=true;f.el('Voice').onchange();await f.ready();
 assert.equal(started,1);
 f.el('Change').onclick();
 resolve({status:'ready',language:'pt-BR',voice:'Local',wav:'UklGRg=='});await f.ready();
 assert.equal(played,0);assert.ok(cancelled>0);
});
test('native unavailable voice uses only matching local browser voice or text',async()=>{
 const f=profileFixture();await f.ready();f.el('Yes').onclick();
 let requests=0,spoken=0,played=0;
 f.win.zvxAssistantVoiceRender=async()=>{requests++;return {status:'unavailable'}};
 f.win.Audio=class {constructor(){played++}};
 f.win.speechSynthesis.getVoices=()=>[{localService:false,lang:'pt-BR',name:'Cloud'}];
 f.win.speechSynthesis.speak=()=>spoken++;
 f.el('Voice').checked=true;f.el('Voice').onchange();await f.ready();
 assert.equal(requests,1);assert.equal(spoken,0);assert.equal(played,0);
 assert.match(f.el('VoiceState').textContent,/indisponível/);
});

test('microphone needs explicit click and fills an editable draft, never submits',async()=>{
 const f=profileFixture();await f.ready();let starts=0,polls=0;
 f.win.zvxAssistantSTTStart=async(id,lang,consent)=>{starts++;assert.equal(lang,'pt');assert.equal(consent,true);return true};
 f.win.zvxAssistantSTTPoll=async()=>{polls++;return {status:'ready',text:'Bom dia Zeus'}};
 f.win.zvxAssistantSTTCancel=async()=>true;
 await f.el('Mic').onclick();assert.equal(starts,0);
 f.el('Yes').onclick();assert.equal(starts,0);
 await f.el('Mic').onclick();assert.equal(starts,1);assert.equal(polls,1);
 assert.equal(f.el('Question').value,'Bom dia Zeus');assert.equal(f.el('Answer').textContent,'');
 assert.match(f.el('MicState').textContent,/Revise/);
});
test('cancel and profile change discard late native STT results',async()=>{
 for(const action of ['MicCancel','Change','Toggle']){
  const f=profileFixture();await f.ready();f.el('Yes').onclick();let complete,cancels=0;
  f.win.zvxAssistantSTTStart=async()=>true;
  f.win.zvxAssistantSTTPoll=()=>new Promise(r=>{complete=r});
  f.win.zvxAssistantSTTCancel=async()=>{cancels++;return true};
  const request=f.el('Mic').onclick();await f.ready();
  f.el(action).onclick();complete({status:'ready',text:'late private speech'});await request;
  assert.equal(cancels,1);assert.equal(f.el('Question').value,'');
  assert.equal(f.el('MicCancel').hidden,true);
 }
});
test('unavailable and silence retain the typed draft without automatic submission',async()=>{
 for(const status of ['unavailable','silence']){
  const f=profileFixture();await f.ready();f.el('Yes').onclick();
  f.win.zvxAssistantSTTStart=async()=>true;f.win.zvxAssistantSTTPoll=async()=>({status});
  f.win.zvxAssistantSTTCancel=async()=>true;f.el('Question').value='texto existente';
  await f.el('Mic').onclick();assert.equal(f.el('Question').value,'texto existente');assert.equal(f.el('Answer').textContent,'');
  assert.match(f.el('MicState').textContent,/fala identificada|indisponível/);
 }
});

test('AS01C real companion controls drive procedural 3D states without native side effects',async()=>{
 const f=profileFixture({name:'Maria',voice:false,reminders:true},true);await f.ready();f.el('Yes').onclick();
 const robot=f.el('Robot3D'),state=()=>robot.attrs['data-state'];
 assert.equal(state(),'idle');
 let resolveMic;f.win.zvxAssistantSTTStart=async()=>true;
 f.win.zvxAssistantSTTPoll=()=>new Promise(r=>{resolveMic=r});
 f.win.zvxAssistantSTTCancel=async()=>true;
 const capture=f.el('Mic').onclick();await f.ready();assert.equal(state(),'listening');
 f.el('MicCancel').onclick();assert.equal(state(),'idle');
 resolveMic({status:'ready',text:'late'});await capture;assert.equal(f.el('Question').value,'');
 const pending=f.submit('O meu microfone funciona?');assert.equal(state(),'processing');
 await f.ready();f.resolveAudio();await pending;assert.equal(state(),'idle');
 let spoken;f.win.speechSynthesis.speak=u=>{spoken=u};
 f.el('Voice').checked=true;f.el('Voice').onchange();assert.equal(state(),'idle');
 spoken.onstart();assert.equal(state(),'speaking');spoken.onend();assert.equal(state(),'idle');
 f.el('Voice').checked=false;f.el('Voice').onchange();assert.equal(state(),'idle');
 const all=(n)=>[n,...n.children.flatMap(all)];
 assert.equal(all(robot).filter(n=>n.className==='zr-box').length,11);
 assert.equal(all(robot).filter(n=>n.className?.split(' ').includes('zr-face')).length,66);
 assert.equal(f.el('Portrait').id,'zCompanionPortrait');
});

test('item 15 same robot factory: isolated IDs, geometry, independent scan and assistant states',async()=>{
 const f=profileFixture({name:'Maria',voice:false,reminders:true},true);await f.ready();f.el('Yes').onclick();
 const first=f.el('Robot3D'),second=f.el('Robot3DSecond'),state=n=>n.attrs['data-state'];
 assert.ok(first&&second&&first!==second);
 const all=n=>[n,...n.children.flatMap(all)];
 for(const robot of [first,second]){
  assert.equal(all(robot).filter(n=>n.className==='zr-box').length,11);
  assert.equal(all(robot).filter(n=>n.className?.split(' ').includes('zr-face')).length,66);
 }
 const factory=require('./robot3d.js');
 assert.equal(factory.mount(f.document),null);
 assert.equal(factory.mount(f.document,'zCompanionRobot3DSecond'),null);
 assert.equal(factory.mount(f.document,'unexpected'),null);
 let resolveMic;f.win.zvxAssistantSTTStart=async()=>true;
 f.win.zvxAssistantSTTPoll=()=>new Promise(r=>{resolveMic=r});
 f.win.zvxAssistantSTTCancel=async()=>true;
 f.win.zvxAssistantObserve(raw());
 assert.equal(state(first),'idle');assert.equal(state(second),'processing');
 const capture=f.el('Mic').onclick();await f.ready();
 assert.equal(state(first),'listening');assert.equal(state(second),'processing');
 f.win.zvxAssistantObserve({...raw({cancelled:true,finished:new Date().toISOString()}),running:false,done:true});
 assert.equal(state(first),'listening');assert.equal(state(second),'idle');
 f.win.zvxAssistantObserve(raw({scan_id:'native-next'}));
 assert.equal(state(first),'listening');assert.equal(state(second),'processing');
 f.el('MicCancel').onclick();
 assert.equal(state(first),'idle');assert.equal(state(second),'processing');
 resolveMic({status:'ready',text:'late'});await capture;
 assert.equal(f.el('Question').value,'');
 f.win.zvxAssistantObserve(raw({scan_id:''}));
 assert.equal(state(first),'idle');assert.equal(state(second),'idle');
});
