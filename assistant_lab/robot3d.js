/* Original procedural, articulated CSS 3D geometry. No assets, network, audio,
 * animation timers, or native capabilities. The historical portrait stays intact. */
(function(root){
'use strict';
const STATES=new Set(['idle','listening','processing','speaking']);
const CSS=`
#zCompanionRobot3D{position:relative;width:108px;height:124px;flex:none;perspective:480px;pointer-events:none}
#zCompanionRobot3D .zr-scene{position:absolute;left:54px;top:14px;transform-style:preserve-3d;transform:rotateX(-8deg) rotateY(-21deg)}
#zCompanionRobot3D .zr-node,#zCompanionRobot3D .zr-box{position:absolute;left:0;top:0;transform-style:preserve-3d}
#zCompanionRobot3D .zr-box{width:var(--w);height:var(--h)}
#zCompanionRobot3D .zr-face{position:absolute;box-sizing:border-box;border:1px solid #7297b5;background:#b8c8d7;backface-visibility:hidden}
#zCompanionRobot3D .zr-front,#zCompanionRobot3D .zr-back{width:var(--w);height:var(--h)}
#zCompanionRobot3D .zr-front{transform:translateZ(calc(var(--d) / 2));background:linear-gradient(125deg,#edf5fc,#697f98)}
#zCompanionRobot3D .zr-back{transform:rotateY(180deg) translateZ(calc(var(--d) / 2));background:#32465e}
#zCompanionRobot3D .zr-left,#zCompanionRobot3D .zr-right{width:var(--d);height:var(--h);left:calc((var(--w) - var(--d)) / 2);background:#526c87}
#zCompanionRobot3D .zr-left{transform:rotateY(-90deg) translateZ(calc(var(--w) / 2))}
#zCompanionRobot3D .zr-right{transform:rotateY(90deg) translateZ(calc(var(--w) / 2))}
#zCompanionRobot3D .zr-top,#zCompanionRobot3D .zr-bottom{width:var(--w);height:var(--d);top:calc((var(--h) - var(--d)) / 2)}
#zCompanionRobot3D .zr-top{transform:rotateX(90deg) translateZ(calc(var(--h) / 2));background:#dae5ed}
#zCompanionRobot3D .zr-bottom{transform:rotateX(-90deg) translateZ(calc(var(--h) / 2));background:#263a50}
#zCompanionRobot3D .zr-eye,#zCompanionRobot3D .zr-mouth,#zCompanionRobot3D .zr-core{position:absolute;display:block;background:#0f4054;border:1px solid #b9f4f3}
#zCompanionRobot3D .zr-eye{width:7px;height:5px;top:7px;border-radius:2px;background:#52e7e0}
#zCompanionRobot3D .zr-eye.left{left:5px}#zCompanionRobot3D .zr-eye.right{right:5px}
#zCompanionRobot3D .zr-mouth{width:11px;height:3px;left:9px;top:17px;border-radius:2px}
#zCompanionRobot3D .zr-core{width:12px;height:12px;left:10px;top:10px;border-radius:50%;background:#76edd4}
#zCompanionRobot3D .zr-head{transform-origin:0 20px}
#zCompanionRobot3D .zr-arm{transform-origin:0 0}
#zCompanionRobot3D[data-state=listening] .zr-head{animation:zr-nod 1.2s alternate infinite ease-in-out}
#zCompanionRobot3D[data-state=processing] .zr-core{animation:zr-pulse 1s alternate infinite ease-in-out}
#zCompanionRobot3D[data-state=speaking] .zr-mouth{animation:zr-mouth .28s alternate infinite ease-in-out}
#zCompanionRobot3D[data-state=speaking] .zr-arm{animation:zr-gesture .8s alternate infinite ease-in-out}
@keyframes zr-nod{to{rotate:1 0 0 12deg}}
@keyframes zr-pulse{to{background:#ffe3a0}}
@keyframes zr-mouth{to{height:7px}}
@keyframes zr-gesture{to{rotate:1 0 0 -30deg}}
@media(prefers-reduced-motion:reduce){#zCompanionRobot3D *,#zCompanionRobot3D{animation:none!important}}
`;
function mount(doc,instance='zCompanionRobot3D'){
 if(instance!=='zCompanionRobot3D'&&instance!=='zCompanionRobot3DSecond')return null;
 const node=(tag,cls,parent)=>{const n=doc.createElement(tag);n.className=cls;if(parent)parent.append(n);return n};
 if(doc.getElementById(instance))return null;
 const stage=node('div','zr-stage');stage.id=instance;stage.setAttribute('aria-hidden','true');
 const scene=node('div','zr-scene',stage);
 function joint(parent,cls,x,y,z){const n=node('div','zr-node '+cls,parent);n.style.transform='translate3d('+x+'px,'+y+'px,'+z+'px)';return n}
 function box(parent,w,h,d,x,y,z){
  const n=node('div','zr-box',parent);n.style.setProperty('--w',w+'px');n.style.setProperty('--h',h+'px');n.style.setProperty('--d',d+'px');
  n.style.transform='translate3d('+x+'px,'+y+'px,'+z+'px)';
  const faces={};for(const side of ['front','back','left','right','top','bottom'])faces[side]=node('div','zr-face zr-'+side,n);
  return faces.front;
 }
 const torso=box(scene,34,33,19,-17,28,0);node('span','zr-core',torso);
 const head=joint(scene,'zr-head',0,1,0),front=box(head,30,24,23,-15,0,0);
 node('span','zr-eye left',front);node('span','zr-eye right',front);node('span','zr-mouth',front);
 box(scene,12,5,12,-6,25,0);
 for(const dir of [-1,1]){
  const shoulder=joint(scene,'zr-arm',dir*23,31,0);
  box(shoulder,10,21,12,-5,0,0);
  const elbow=joint(shoulder,'zr-elbow',0,23,0);
  box(elbow,9,19,10,-4.5,0,0);
  box(scene,12,20,14,dir*9-6,63,0);
  box(scene,14,7,21,dir*9-7,85,3);
 }
 const style=node('style','zr-style');style.textContent=instance==='zCompanionRobot3D'?CSS:CSS.split('#zCompanionRobot3D').join('#'+instance);stage.append(style);
 function setState(state){stage.setAttribute('data-state',STATES.has(state)?state:'idle')}
 setState('idle');return {element:stage,setState};
}
const api={mount};
if(typeof module==='object'&&module.exports)module.exports=api;else root.ZvxRobot3D=api;
})(typeof window==='object'?window:globalThis);
