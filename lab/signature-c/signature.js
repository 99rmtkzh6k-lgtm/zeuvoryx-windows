// ZEUVORYX — approved signature, live civil year; no image file writes.
(()=>{
'use strict';
const footer=document.getElementById('zSignatureFooter');
const canvas=document.getElementById('zSignatureArt');
const yearText=document.getElementById('zSignatureYearText');
if(!footer||!canvas||!yearText)return;
const SIZE=1536, AREA={x:679,y:1436,w:47,h:15};
const ctx=canvas.getContext('2d',{alpha:false});
let art=null, year=null, painted=null, timer=null, disposed=false;
function draw(){
 if(!art||!Number.isInteger(year)||!ctx||disposed||painted===year)return;
 // Redraw approved pixels from the unmodified decoded source, then clip all
 // rendering strictly to the rectangle containing the four original digits.
 ctx.drawImage(art,0,0,SIZE,SIZE);
 ctx.save();ctx.beginPath();ctx.rect(AREA.x,AREA.y,AREA.w,AREA.h);ctx.clip();
 ctx.fillStyle='#0d0a06';ctx.fillRect(AREA.x,AREA.y,AREA.w,AREA.h);
 ctx.fillStyle='#d2b797';ctx.font='16px Georgia, serif';ctx.textAlign='center';ctx.textBaseline='alphabetic';
 ctx.fillText(String(year),AREA.x+AREA.w/2,1449,44);
 ctx.restore();
 painted=year;
 canvas.dataset.year=String(year);
 canvas.setAttribute('aria-label','ZEUVORYX © '+year+' L·A·BOTELHO');
 canvas.hidden=false;
}
async function refresh(){
 if(disposed)return;
 try{
  const n=await window.zvxSignatureYear();
  if(!Number.isInteger(n)||n<1000||n>9999)throw Error('invalid year');
  if(disposed)return;
  year=n;yearText.textContent='© '+year+' ZEUVORYX';draw();
 }catch(_){if(!disposed){year=null;painted=null;canvas.hidden=true;yearText.textContent='© ZEUVORYX';}}
 if(!disposed)timer=setTimeout(refresh,1000);
}
async function load(){
 try{
  const info=await window.zvxSignatureInfo();
  if(info.bytes!==493800||info.chunkSize!==98304)throw Error('unexpected verified artwork size');
  let encoded='';
  for(let i=0;i<Math.ceil(info.bytes/info.chunkSize);i++){
   if(disposed)return;
   const part=await window.zvxSignatureChunk(i);
   if(typeof part!=='string')throw Error('invalid chunk');
   encoded+=part;
  }
  if(disposed)return;
  if(encoded.length!==658400)throw Error('invalid encoded artwork length');
  const decoded=new Image();
  decoded.src='data:image/webp;base64,'+encoded;
  await decoded.decode();
  if(disposed)return;
  if(decoded.naturalWidth!==SIZE||decoded.naturalHeight!==SIZE)throw Error('invalid artwork dimensions');
  art=decoded;draw();
 }catch(_){canvas.hidden=true;}
}
window.addEventListener('pagehide',()=>{disposed=true;if(timer!==null)clearTimeout(timer);art=null;},{once:true});
refresh();load();
})();
