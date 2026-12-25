/* ZEUVORYX REQ-045: local UI guidance. No native operations or network. */
(function(root){
'use strict';
const LANGS={
 pt:{open:'Assistente de navegação',title:'Como posso ajudar?',placeholder:'Ex.: como faço uma varredura completa?',submit:'Mostrar onde fica',close:'Encerrar orientação',voice:'Voz local',voiceMissing:'Não há voz local compatível instalada. A orientação continua em texto.',voiceError:'Voz indisponível. Continue pelo texto.',intro:'Pergunte onde fica uma ferramenta. Não inicio operações por você.',unknown:'Não reconheci a ferramenta com segurança. Escolha um dos atalhos abaixo ou faça uma pergunta mais específica.',ambiguous:'Você quer varredura rápida ou completa do ZEUVORYX, ou análise do Defender?',missing:'Esta ferramenta não está disponível nesta tela ou versão. Não vou indicar um botão incorreto.',menu:(n,label)=>'No menu '+n+', selecione “'+label+'”.',target:(label)=>'Encontre o botão destacado “'+label+'”.',disabled:label=>'Encontrei “'+label+'”, mas está indisponível no momento. Confira o estado da operação.',correct:label=>'Isso mesmo! É o botão “'+label+'”.',wrong:label=>'Ainda não. Procure o controle destacado “'+label+'”.',selected:label=>'Você selecionou “'+label+'”. Confira a mensagem do programa e confirme a operação, se necessário.',left:n=>'à esquerda, item '+n,right:n=>'à direita, item '+n,above:n=>'de navegação, item '+n,
 quick:'Varredura rápida',full:'Varredura completa',cancel:'Cancelar varredura',quarantine:'Quarentena',alerts:'Alertas',defender:'Motor Defender',defQuick:'Verificação rápida Defender',defFull:'Verificação completa Defender',defStatus:'Consultar proteção',clam:'ClamAV',fraud:'Examinar mensagem suspeita',link:'Examinar endereço',reports:'Relatórios',update:'Verificar atualização',games:'Sala de jogos',help:'Ajuda inteligente',media:'Autenticidade de vídeo',tools:'Ferramentas',intel:'Inteligência de ameaças',engine:'Motor e IA'},
 en:{open:'Navigation assistant',title:'How can I help?',placeholder:'E.g. how do I run a full scan?',submit:'Show me where',close:'End guidance',voice:'Local voice',voiceMissing:'No compatible local voice is installed. Text guidance remains available.',voiceError:'Voice unavailable. Continue with text.',intro:'Ask where a feature is. I will not start operations for you.',unknown:'I could not identify the feature safely. Choose a shortcut or ask a more specific question.',ambiguous:'Do you want a quick or full ZEUVORYX scan, or a Defender scan?',missing:'This feature is not available on this screen or version. I will not indicate the wrong button.',menu:(n,label)=>'In the menu '+n+', select “'+label+'”.',target:label=>'Find the highlighted “'+label+'” button.',disabled:label=>'I found “'+label+'”, but it is currently unavailable. Check the operation status.',correct:label=>'That is the “'+label+'” button!',wrong:label=>'Not yet. Look for the highlighted “'+label+'” control.',selected:label=>'You selected “'+label+'”. Check the program message and confirm if necessary.',left:n=>'on the left, item '+n,right:n=>'on the right, item '+n,above:n=>'navigation, item '+n,
 quick:'Quick scan',full:'Full scan',cancel:'Cancel scan',quarantine:'Quarantine',alerts:'Alerts',defender:'Defender engine',defQuick:'Defender quick scan',defFull:'Defender full scan',defStatus:'Check protection',clam:'ClamAV',fraud:'Check suspicious message',link:'Check link',reports:'Reports',update:'Check updates',games:'Game lounge',help:'Smart help',media:'Video authenticity',tools:'Tools',intel:'Threat intelligence',engine:'Engine and AI'},
 es:{open:'Asistente de navegación',title:'¿Cómo puedo ayudarte?',placeholder:'Ej.: ¿cómo hago un análisis completo?',submit:'Mostrar ubicación',close:'Finalizar guía',voice:'Voz local',voiceMissing:'No hay una voz local compatible instalada. La guía continúa en texto.',voiceError:'Voz no disponible. Continúa por texto.',intro:'Pregunta dónde está una función. No inicio operaciones por ti.',unknown:'No pude identificar la función con seguridad. Elige un acceso o pregunta con más precisión.',ambiguous:'¿Quieres un análisis rápido o completo de ZEUVORYX, o de Defender?',missing:'La función no está disponible en esta pantalla o versión. No indicaré un botón incorrecto.',menu:(n,label)=>'En el menú '+n+', selecciona “'+label+'”.',target:label=>'Busca el botón destacado “'+label+'”.',disabled:label=>'Encontré “'+label+'”, pero no está disponible ahora. Revisa el estado.',correct:label=>'¡Eso es! Es el botón “'+label+'”.',wrong:label=>'Aún no. Busca el control destacado “'+label+'”.',selected:label=>'Seleccionaste “'+label+'”. Revisa el mensaje del programa y confirma si es necesario.',left:n=>'a la izquierda, elemento '+n,right:n=>'a la derecha, elemento '+n,above:n=>'de navegación, elemento '+n,
 quick:'Análisis rápido',full:'Análisis completo',cancel:'Cancelar análisis',quarantine:'Cuarentena',alerts:'Alertas',defender:'Motor Defender',defQuick:'Análisis rápido Defender',defFull:'Análisis completo Defender',defStatus:'Consultar protección',clam:'ClamAV',fraud:'Examinar mensaje sospechoso',link:'Examinar enlace',reports:'Informes',update:'Buscar actualizaciones',games:'Sala de juegos',help:'Ayuda inteligente',media:'Autenticidad de vídeo',tools:'Herramientas',intel:'Inteligencia de amenazas',engine:'Motor e IA'}
};
// Only this registry may select a control. Model output and user text never
// become DOM selectors, commands or HTML. Existing desktop handlers execute
// solely on genuine user interaction, retaining their own confirmations.
const registry=typeof module==='object'&&module.exports?require('./zeus_registry.json'):root.zvxGuideRegistry;
const languages=['pt','en','es'];
// "described" means documented, never enabled, safe, or operational.
const statusLabels=Object.freeze({described:Object.freeze({pt:'Descrição cadastrada',en:'Registered description',es:'Descripción registrada'})});
function readRegistry(source){
 const exact=(obj,keys)=>obj&&typeof obj==='object'&&!Array.isArray(obj)&&Object.keys(obj).length===keys.length&&keys.every(k=>Object.hasOwn(obj,k));
 const nonempty=s=>typeof s==='string'&&s.trim()===s&&s.length>0;
 if(!exact(source,['schema','platform','coverage','controls'])||source.schema!==2||source.platform!=='Windows x64'||source.coverage!=='partial: existing guide targets only'||!Array.isArray(source.controls)||!source.controls.length)throw new Error('Invalid Zeus guide registry metadata');
 const records=Object.create(null),selectors=new Set();
 for(const c of source.controls){
  if(!exact(c,['id','selector','description','status'])||!nonempty(c.id)||!languages.every(l=>Object.hasOwn(LANGS[l],c.id)&&typeof LANGS[l][c.id]==='string')||Object.hasOwn(records,c.id)||!nonempty(c.selector)||selectors.has(c.selector)||!exact(c.description,languages)||!languages.every(l=>nonempty(c.description[l]))||!nonempty(c.status)||!Object.hasOwn(statusLabels,c.status))throw new Error('Invalid Zeus guide registry control');
  if(!/^(?:#[A-Za-z][\w-]*|(?:nav|#[A-Za-z][\w-]*) button\[data-(?:page|native)="[A-Za-z][\w-]*"\])$/.test(c.selector))throw new Error('Invalid Zeus guide selector');
  records[c.id]=Object.freeze({selector:c.selector,description:Object.freeze({...c.description}),status:c.status});
  selectors.add(c.selector);
 }
 return Object.freeze(records);
}
const records=readRegistry(registry);
const TARGETS=Object.freeze(Object.fromEntries(Object.entries(records).map(([id,c])=>[id,c.selector])));
function registryDetail(id,language){
 if(!Object.hasOwn(records,id))return null;
 const c=records[id],l=languages.includes(language)?language:'pt';
 return {description:c.description[l],status:c.status,statusLabel:statusLabels[c.status][l]};
}
const shortcuts=['quick','full','cancel','quarantine','defender','clam','fraud','reports','update','games','help'];
function norm(raw){return String(raw??'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase().replace(/[^\p{L}\p{N}]+/gu,' ').trim();}
function intent(raw){
 if(typeof raw!=='string'||raw.length>300||/[<>]/.test(raw))return null;
 const q=norm(raw);
 // Destructive instructions are outside the guide's action vocabulary.
 if(/\b(apagar|excluir|deletar|delete|erase|eliminar|borrar|desativar|disable|desactivar)\b/.test(q))return null;
 const has=r=>r.test(q);
 if(has(/\b(cancelar|cancel|cancelacion|parar|interromper|stop|detener)\b/)&&has(/\b(varredura|scan|analise|analisis|clamav)\b/))return has(/\bclamav\b/)?null:'cancel';
 if(has(/\b(defender)\b/))return has(/\b(rapida|rapido|quick)\b/)?'defQuick':has(/\b(completa|completo|full)\b/)?'defFull':'defender';
 if(has(/\b(varredura|scan|analise|analisis)\b/)){
  if(has(/\bclamav\b/))return 'clam';
  const quick=has(/\b(rapida|rapido|quick)\b/),full=has(/\b(completa|completo|full|total)\b/);
  return quick===full?'ambiguous':quick?'quick':'full';
 }
 const rules=[['clam',/\bclamav\b/],['quarantine',/\b(quarentena|quarantine|cuarentena)\b/],['fraud',/\b(golpe|golpes|fraude|fraudes|scam|estafa|mensagem suspeita|suspicious message|mensaje sospechoso)\b/],['link',/\b(link|links|url|enlace|endereco)\b/],['reports',/\b(relatorio|relatorios|reports|report|informes|informe)\b/],['update',/\b(atualizar|atualizacao|atualizacoes|update|updates|actualizar|actualizaciones)\b/],['games',/\b(jogo|jogos|games|game|juegos|classics|arcade)\b/],['alerts',/\b(alerta|alertas|alerts)\b/],['media',/\b(video|c2pa|autenticidade|authenticity|autenticidad)\b/],['help',/\b(ajuda|help|ayuda)\b/],['defStatus',/\b(protecao|protection|proteccion)\b/],['intel',/\b(ameacas|threat intelligence|amenazas)\b/],['engine',/\b(motor|inteligencia artificial|artificial intelligence)\b/],['tools',/\b(ferramentas|tools|herramientas)\b/]];
 const matches=rules.filter(([,r])=>has(r));
 return matches.length===1?matches[0][0]:null;
}
function install(doc,win){
 if(doc.getElementById('zGuideOpen'))return null;
 const main=doc.querySelector('main'),header=main?.querySelector('header'),nav=doc.querySelector('nav');
 if(!main||!header||!nav)return null;
 const lang=()=>String(doc.documentElement.lang||'pt').toLowerCase().split('-')[0];
 const t=()=>LANGS[lang()]||LANGS.pt;
 const el=(tag,id)=>{let n=doc.createElement(tag);if(id)n.id=id;return n};
 const button=(id,text)=>{let n=el('button',id);n.type='button';n.textContent=text;return n};
 const open=button('zGuideOpen',t().open);open.setAttribute('aria-controls','zGuidePanel');open.setAttribute('aria-expanded','false');
 const panel=el('div','zGuidePanel');panel.className='card';panel.hidden=true;
 const heading=el('h2','zGuideTitle'),form=el('form','zGuideForm'),input=el('input','zGuideQuestion');
 input.type='search';input.maxLength=300;input.autocomplete='off';input.spellcheck=false;
 const ask=button('zGuideAsk',t().submit);ask.type='submit';
 const voice=el('input','zGuideVoice');voice.type='checkbox';const voiceLabel=el('label');voiceLabel.append(voice,doc.createTextNode(' '+t().voice));
 const voiceStatus=el('p','zGuideVoiceStatus');voiceStatus.setAttribute('role','status');
 const message=el('p','zGuideMessage');message.setAttribute('role','status');message.setAttribute('aria-live','polite');
 const detail=el('p','zGuideDetails');detail.hidden=true;
 const close=button('zGuideClose',t().close),buttons=el('div','zGuideShortcuts');
 const label=el('label');label.htmlFor=input.id;label.id='zGuideLabel';
 const style=el('style','zGuideCss');style.textContent='#zGuidePanel[hidden]{display:none!important}#zGuidePanel{margin:10px 0;padding:14px;position:relative}#zGuideForm,#zGuideShortcuts{display:flex;gap:8px;flex-wrap:wrap}#zGuideQuestion{flex:1;min-width:160px}#zGuideShortcuts{margin:8px 0}#zGuidePanel label{display:block;margin:6px 0}.zGuideTarget{outline:3px solid #23b77b!important;outline-offset:4px;box-shadow:0 0 0 6px rgba(35,183,123,.22)!important;animation:zGuidePulse .85s ease-in-out 2}@keyframes zGuidePulse{50%{outline-offset:7px}}@media(prefers-reduced-motion:reduce){.zGuideTarget{animation:none!important}}';
 doc.head.append(style);form.append(label,input,ask);panel.append(heading,form,voiceLabel,voiceStatus,message,buttons,close,detail);(header.querySelector('.actions')||header).append(open);header.after(panel);
 let active=null,highlighted=null,currentStage=null,lastText='',lastWrong=0,lastCorrect=null,spoken=false;
 const see=n=>!!n&&n.isConnected&&!n.closest('[hidden],.hidden,[aria-hidden="true"]')&&win.getComputedStyle(n).visibility!=='hidden'&&n.getClientRects().length>0;
 const labelFor=n=>(n?.innerText||n?.textContent||n?.getAttribute('aria-label')||'').trim().replace(/\s+/g,' ').slice(0,100);
 const one=selector=>{const nodes=doc.querySelectorAll(selector);return nodes.length===1?nodes[0]:null};
 const resolve=id=>Object.hasOwn(TARGETS,id)?one(TARGETS[id]):null;
 function speak(text){
  if(!voice.checked)return;
  try{
   const api=win.speechSynthesis,v=api?.getVoices().find(x=>x.localService===true&&x.lang.toLowerCase().split('-')[0]===lang());
   if(!api||!v||typeof win.SpeechSynthesisUtterance!=='function'){voiceStatus.textContent=t().voiceMissing;return;}
   const u=new win.SpeechSynthesisUtterance(text);u.voice=v;u.lang=v.lang;u.onend=()=>{spoken=false};u.onerror=()=>{spoken=false;voiceStatus.textContent=t().voiceError};if(spoken)api.cancel();spoken=true;api.speak(u);voiceStatus.textContent='';
  }catch{spoken=false;voiceStatus.textContent=t().voiceError;}
 }
 function say(text){if(lastText===text)return;lastText=text;message.textContent=text;speak(text);}
 function clear(){if(highlighted)highlighted.classList.remove('zGuideTarget');highlighted=null;currentStage=null;lastCorrect=null;}
 function showDetail(id){
  const data=registryDetail(id,lang());
  detail.hidden=!data;
  detail.textContent=data?data.statusLabel+': '+data.description:'';
  if(data)detail.setAttribute('data-registry-status',data.status);else detail.removeAttribute('data-registry-status');
 }
 function halt(){active=null;showDetail(null);clear();lastWrong=0;if(spoken){try{win.speechSynthesis.cancel()}catch{}spoken=false;}}
 function position(target){const items=[...nav.querySelectorAll('button')].filter(see),ix=items.indexOf(target);if(ix<0)return t().above('?');const r=nav.getBoundingClientRect(),m=main.getBoundingClientRect();return r.right<=m.left+8?t().left(ix+1):r.left>=m.right-8?t().right(ix+1):t().above(ix+1);}
 function screenPosition(r,w,h){const x=(r.left+r.right)/2/w,y=(r.top+r.bottom)/2/h;return (x<1/3?'lado esquerdo':x>2/3?'lado direito':'no centro')+', '+(y<1/3?'em cima':y>2/3?'embaixo':'na altura do meio');}
 function mark(node,stage){if(highlighted!==node){clear();highlighted=node;highlighted.classList.add('zGuideTarget');const r=node.getBoundingClientRect();if(r.top<0||r.bottom>win.innerHeight||r.left<0||r.right>win.innerWidth)node.scrollIntoView({block:'nearest',inline:'nearest',behavior:'auto'});}currentStage=stage;}
 function render(){
  if(!active)return;
  const id=active;
  showDetail(id);
  const goal=resolve(id);
  if(!goal){halt();showDetail(id);say(t().missing);return;}
  const targetVisible=see(goal);
  if(!targetVisible){
   const section=goal.closest('section[id]');
   const route=section&&[...nav.querySelectorAll('button[data-page]')].filter(n=>n.dataset.page===section.id&&see(n));
   if(!route||route.length!==1){halt();showDetail(id);say(t().missing);return;}
   mark(route[0],'route');say(t().menu(position(route[0]),labelFor(route[0])));return;
  }
  mark(goal,'target');
  const name=labelFor(goal)||t()[active];
  if(goal.disabled||goal.getAttribute('aria-disabled')==='true'){say(t().disabled(name));return;}
  if(nav.contains(goal))say(t().menu(position(goal),name));else say(lang()==='pt'?'O botão “'+name+'” fica '+screenPosition(goal.getBoundingClientRect(),win.innerWidth,win.innerHeight)+'. Passa o mouse em cima do contorno verde e clica no botão.':t().target(name));
 }
 function start(id){
  halt();lastText='';
  if(id==='ambiguous'){say(t().ambiguous);return;}
  if(!id||!Object.hasOwn(TARGETS,id)){say(t().unknown);return;}
  active=id;render();
 }
 function onPoint(e){
  if(!active||!highlighted||panel.hidden||!see(highlighted))return;
  const control=e.target.closest?.('button,[role="button"]');if(!control||panel.contains(control)||control===open)return;
  if(control===highlighted){
   if(control.disabled||control.getAttribute('aria-disabled')==='true'){say(t().disabled(labelFor(control)));return;}
   if(lastCorrect!==control){lastCorrect=control;say(t().correct(labelFor(control)));}
   return;
  }
  if(!main.contains(control)&&!nav.contains(control))return;
  const now=win.performance.now();if(now-lastWrong<1500&&lastWrong!==0)return;
  lastWrong=now;lastCorrect=null;say(t().wrong(labelFor(highlighted)));
 }
 function onClick(e){
  if(!e.isTrusted||!active||panel.hidden||!highlighted)return;
  const c=e.target.closest?.('button,[role="button"]');if(!c||c.disabled||c.getAttribute('aria-disabled')==='true')return;
  if(c===highlighted&&currentStage==='target'){
   const name=labelFor(c);halt();say(t().selected(name));return;
  }
  if(nav.contains(c)){win.requestAnimationFrame(()=>{if(active)render()});}
 }
 function translate(){
  open.textContent=t().open;heading.textContent=t().title;input.placeholder=t().placeholder;label.textContent=t().placeholder;ask.textContent=t().submit;close.textContent=t().close;voiceLabel.lastChild.textContent=' '+t().voice;
  buttons.replaceChildren(...shortcuts.map(k=>{let b=button('',t()[k]);b.dataset.guideIntent=k;b.onclick=()=>start(k);return b;}));
  if(active){lastText='';render();}else{lastText='';say(t().intro);}
 }
 form.onsubmit=e=>{e.preventDefault();const q=input.value;input.value='';start(intent(q));};
 open.onclick=()=>{panel.hidden=!panel.hidden;open.setAttribute('aria-expanded',String(!panel.hidden));if(panel.hidden)halt();else{lastText='';say(t().intro);input.focus();}};
 close.onclick=()=>{halt();panel.hidden=true;open.setAttribute('aria-expanded','false');open.focus();};
 voice.onchange=()=>{if(!voice.checked){if(spoken)try{win.speechSynthesis.cancel()}catch{}spoken=false;voiceStatus.textContent='';}else speak(message.textContent);};
 doc.addEventListener('pointerover',onPoint,{passive:true});doc.addEventListener('focusin',onPoint,{passive:true});doc.addEventListener('click',onClick,{capture:true,passive:true});
 const observer=new win.MutationObserver(translate);observer.observe(doc.documentElement,{attributes:true,attributeFilter:['lang']});
 translate();
 return {start,render,halt,request(q){panel.hidden=false;open.setAttribute('aria-expanded','true');start(intent(q));return highlighted?message.textContent:(lang()==='pt'?'Não consegui localizar, me fala o que você vê na tela?':message.textContent);},destroy(){halt();observer.disconnect();doc.removeEventListener('pointerover',onPoint);doc.removeEventListener('focusin',onPoint);doc.removeEventListener('click',onClick,true);style.remove();panel.remove();open.remove();}};
}
if(typeof module==='object'&&module.exports){module.exports={intent,install,TARGETS,readRegistry,registryDetail};return;}
const installed=install(root.document,root);if(installed)root.zvxGuideRequest=installed.request;
})(typeof window==='object'?window:globalThis);
