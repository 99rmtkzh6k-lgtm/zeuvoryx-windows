'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm'),fs=require('node:fs');
const source=fs.readFileSync(require('node:path').join(__dirname,'tunnel.js'),'utf8');
function fixture(){
 class El {
  constructor(tag='div'){this.tagName=tag.toUpperCase();this.children=[];this.classList={toggle(){}};this.dataset={};this.checked=true;}
  append(...n){for(const c of n)c.parent=this;this.children.push(...n);}
  replaceChildren(...n){for(const c of n)c.parent=this;this.children=n;}
  remove(){if(this.parent)this.parent.children=this.parent.children.filter(c=>c!==this);}
  setAttribute(){} removeAttribute(){} scrollIntoView(){}
  querySelector(tag){return this.children.find(c=>c.tagName===tag.toUpperCase())||null;}
 }
 const nodes=new Map(),listeners=new Map(),docListeners=new Map();
 function on(map,name,fn){const a=map.get(name)||[];a.push(fn);map.set(name,a);}
 const emit=(map,name,evt={})=>{for(const fn of map.get(name)||[])fn(evt)};
 const doc={hidden:false,activeElement:null,hasFocus:()=>true,createElement:t=>new El(t),createTextNode:t=>({textContent:t}),
  getElementById:id=>{if(!nodes.has(id))nodes.set(id,new El());return nodes.get(id)},
  querySelectorAll:()=>[],addEventListener:(n,fn)=>on(docListeners,n,fn),baseURI:'https://classics-room.invalid/index.html'};
 let cancels=0,spoken=0,idle;
 const ctx={document:doc,URL,location:new URL(doc.baseURI),Date,encodeURIComponent,setTimeout:()=>0,clearTimeout(){},setInterval:fn=>{idle=fn},
  Audio:class{pause(){}play(){return Promise.resolve()}},
  SpeechSynthesisUtterance:class{},speechSynthesis:{cancel(){cancels++},getVoices:()=>[{localService:true,lang:'pt-BR',name:'Maria'}],speak(){spoken++}},
  ZEUVORYX_I18N:{lang:'pt',t:x=>x},ZEUVORYX_ERAS:[{year:'1977',console:'Atari',game:'Pac-Man',source:'Fonte',file:'Atari.jpg',author:'Autor',license:'CC',video:'id'}],
  ZEUVORYX_HISTORY:{1977:{subtitle:'Contexto',story:'História',source:'https://example.com',label:'Fonte'}},ZEUVORYX_HISTORY_TRANSLATIONS:{pt:{}},ZEUVORYX_CATALOG:[],ZEUVORYX_GAME_FACTS:{},
  addEventListener:(n,fn)=>on(listeners,n,fn)};
 ctx.window=ctx;vm.runInNewContext(source,ctx);
 const el=id=>doc.getElementById(id),fire=(n,e)=>emit(listeners,n,e);
 function playVideo(){el('roomScreen').children[0].children.at(-1).onclick()}
 return {el,fire,doc,fireDoc:(n,e)=>emit(docListeners,n,e),playVideo,spoken:()=>spoken,cancels:()=>cancels,idle:()=>idle()};
}
test('native deactivation stops TV and returning never restarts a preview automatically',()=>{
 const f=fixture();f.playVideo();assert.ok(f.el('roomScreen').querySelector('iframe'));
 f.fire('zvx-room-foreground',{detail:false});
 assert.equal(f.el('roomScreen').querySelector('iframe'),null);
 f.fire('zvx-room-foreground',{detail:true});f.fire('focus');
 assert.equal(f.el('roomScreen').querySelector('iframe'),null);
});
test('external link activation stops narration before native deactivation',()=>{
 const f=fixture();f.el('robotGuide').onclick();assert.equal(f.spoken(),1);
 const before=f.cancels();
 const anchor={href:'https://battle.net/',closest(){return this}};
 f.fireDoc('click',{target:anchor,defaultPrevented:false});
 assert.ok(f.cancels()>before);
 assert.equal(f.el('stopSpeech').hidden,true);
});
test('blur into an existing video iframe does not recreate the iframe',()=>{
 const f=fixture();f.playVideo();
 const frame=f.el('roomScreen').querySelector('iframe');
 f.doc.activeElement=frame;f.fire('blur');
 assert.equal(f.el('roomScreen').querySelector('iframe'),frame);
});
test('internal catalog navigation does not silence narration or change link activation',()=>{
 const f=fixture();f.el('robotGuide').onclick();const before=f.cancels();
 const anchor={href:'https://classics-room.invalid/index.html#catalogo',closest(){return this}};
 f.fireDoc('click',{target:anchor,defaultPrevented:false});
 assert.equal(f.cancels(),before);
 assert.equal(f.el('stopSpeech').hidden,false);
});
test('native foreground loss with an iframe focused still stops media',()=>{
 const f=fixture();f.playVideo();f.doc.activeElement=f.el('roomScreen').querySelector('iframe');
 f.fire('zvx-room-foreground',{detail:false});
 assert.equal(f.el('roomScreen').querySelector('iframe'),null);
});
test('external departure removes the playing iframe without cancelling the link click',()=>{
 const f=fixture();f.playVideo();
 const anchor={href:'https://battle.net/',closest(){return this}};
 let prevented=false;
 f.fireDoc('click',{target:anchor,defaultPrevented:false,preventDefault(){prevented=true}});
 assert.equal(prevented,false);
 assert.equal(f.el('roomScreen').querySelector('iframe'),null);
});
