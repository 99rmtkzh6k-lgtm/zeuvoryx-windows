/* ZEUVORYX LAB item 19 - local, authenticated, separately controlled music. */
(()=>{'use strict';
 const nav=document.querySelector('nav');if(!nav)return;
 const wrap=document.createElement('section');wrap.id='zMusic19';wrap.setAttribute('aria-label','Música ambiente');wrap.style.cssText='margin:16px 0 0;display:grid;gap:6px;font-size:12px;max-width:100%';
 wrap.innerHTML='<button id="zMusic19Mute" type="button" aria-pressed="false" disabled>Música ambiente</button><label for="zMusic19Volume" id="zMusic19Label">Volume · <output id="zMusic19Level">8%</output></label><input id="zMusic19Volume" aria-label="Volume da música ambiente" type="range" min="0" max="100" step="1" value="8" disabled style="width:100%"><small id="zMusic19Status" role="status" aria-live="polite"></small><details id="zMusic19Credits"><summary>Créditos da música</summary><p>Gods of Greece - Hades — Sascha Ende (ende.app). CC BY 4.0. Uso em loop, sem cortes ou alteração do arquivo.</p><a href="https://ende.app/en/song/13746-gods-of-greece-hades" data-credit="source">Fonte</a> · <a href="https://creativecommons.org/licenses/by/4.0/" data-credit="license">Licença CC BY 4.0</a></details>';
 nav.after(wrap);
 const mute=wrap.querySelector('#zMusic19Mute'),volume=wrap.querySelector('#zMusic19Volume'),level=wrap.querySelector('#zMusic19Level'),status=wrap.querySelector('#zMusic19Status');
 const audio=document.createElement('audio');audio.id='zMusic19Audio';audio.loop=true;audio.preload='metadata';audio.hidden=true;audio.muted=true;audio.volume=0.08;wrap.append(audio);
 let pref={volume:8,muted:true},ready=false,dead=false,voice=false,classics=false,launching=false,loaded=false,focused=document.hasFocus(),busy=false,blocked=false,failed=false,url='',revision=0,saves=Promise.resolve();
 const words=()=>({en:{on:'Music: on',off:'Music: muted',v:'Music volume',credits:'Music credits',wait:'Click to enable playback.',save:'Music preference not saved.',fail:'Music unavailable.'},es:{on:'Música: activa',off:'Música: silenciada',v:'Volumen de música',credits:'Créditos de música',wait:'Haz clic para iniciar el sonido.',save:'Preferencia no guardada.',fail:'Música no disponible.'}}[String(document.documentElement.dataset.zLang||document.documentElement.lang||'pt').slice(0,2)]||{on:'Música: ligada',off:'Música: muda',v:'Volume da música',credits:'Créditos da música',wait:'Clique para iniciar a música.',save:'Preferência de música não salva.',fail:'Música indisponível.'});
 function draw(){const t=words();mute.textContent=pref.muted?t.off:t.on;mute.setAttribute('aria-pressed',String(pref.muted));volume.value=String(pref.volume);level.value=pref.volume+'%';volume.setAttribute('aria-label',t.v);wrap.querySelector('summary').textContent=t.credits;audio.volume=pref.volume/100;audio.muted=pref.muted;}
 function canPlay(){return ready&&loaded&&!dead&&!pref.muted&&pref.volume>0&&!voice&&!classics&&!launching&&!document.hidden&&focused;}
 function reconcile(user=false){
  if(!canPlay()){audio.pause();return;}
  if((blocked&&!user)||busy||!audio.paused)return;
  busy=true;Promise.resolve(audio.play()).then(()=>{blocked=false;if(!canPlay())audio.pause();else if(!failed)status.textContent='';}).catch(()=>{blocked=true;if(canPlay()&&!failed)status.textContent=words().wait;}).finally(()=>{busy=false;});
 }
 function persist(){
  const rev=++revision,p={...pref};
  saves=saves.catch(()=>{}).then(async()=>{try{const r=await window.zvxMusic19Save(p.volume,p.muted);if(r.volume!==p.volume||r.muted!==p.muted)throw Error('receipt');if(rev===revision){failed=false;wrap.dataset.saved=String(rev);status.textContent=blocked&&!pref.muted?words().wait:'';}}catch{if(rev===revision){failed=true;status.textContent=words().save;}}});
 }
 mute.addEventListener('click',()=>{pref.muted=!pref.muted;draw();persist();reconcile(true);});
 volume.addEventListener('input',()=>{pref.volume=Number(volume.value);draw();reconcile(true);});
 volume.addEventListener('change',persist);
 wrap.querySelectorAll('[data-credit]').forEach(a=>a.addEventListener('click',e=>{e.preventDefault();Promise.resolve(window.zvxMusic19Credit(a.dataset.credit)).catch(()=>{status.textContent=words().fail;});}));
 document.addEventListener('click',()=>reconcile(true),{capture:true});
 document.addEventListener('keydown',()=>reconcile(true),{capture:true});
 document.addEventListener('visibilitychange',()=>reconcile());
 window.addEventListener('blur',()=>{focused=false;reconcile();});
 window.addEventListener('focus',()=>{focused=true;reconcile();});
 new MutationObserver(draw).observe(document.documentElement,{attributes:true,attributeFilter:['lang','data-z-lang']});
 window.zvxMusic19Speech=active=>{voice=active===true;reconcile();};
 const classicsButton=document.getElementById('zClassicsNav03');
 if(classicsButton){classics=true;classicsButton.addEventListener('click',()=>{launching=true;reconcile();},{capture:true});}
 const poll=async()=>{if(dead)return;focused=document.hasFocus();try{if(classicsButton){classics=await window.zvxMusic19ClassicsActive();if(!classicsButton.disabled)launching=false;}}catch{if(classicsButton)classics=true;}reconcile();};
 const pollTimer=setInterval(poll,350);
 window.addEventListener('pagehide',()=>{dead=true;clearInterval(pollTimer);audio.pause();audio.removeAttribute('src');audio.load();if(url)URL.revokeObjectURL(url);},{once:true});
 (async()=>{
  try{const p=await window.zvxMusic19Load();if(!Number.isInteger(p.volume)||p.volume<0||p.volume>100||typeof p.muted!=='boolean')throw Error('invalid preferences');pref=p;}
  catch{failed=true;status.textContent=words().save;}
  draw();ready=true;mute.disabled=false;volume.disabled=false;await poll();
  try{
   const i=await window.zvxMusic19Info();if(i.bytes!==6330515||i.chunkSize!==98304)throw Error('track identity');
   const parts=[];let total=0;
   for(let n=0;total<i.bytes;n++){if(dead)return;const raw=atob(await window.zvxMusic19Chunk(n));const block=Uint8Array.from(raw,c=>c.charCodeAt(0));if(block.length!==Math.min(i.chunkSize,i.bytes-total))throw Error('short chunk');parts.push(block);total+=block.length;}
   if(dead)return;url=URL.createObjectURL(new Blob(parts,{type:'audio/mpeg'}));audio.src=url;loaded=true;wrap.dataset.loaded='true';reconcile();
  }catch{if(!dead){failed=true;status.textContent=words().fail;}}
 })();
})();
