// Pure report counters; no claims of physical disk I/O.
function z310Count(v){return typeof v==="number"&&Number.isFinite(v)&&v>=0?v:null}
function z310Delta(prev,s,now){
 const r=s.report||{},id=String(r.scan_id||r.started||'');
 const n=z310Count(Object.hasOwn(s,"finding_total")?s.finding_total:!s.running&&s.done&&Array.isArray(r.findings)?r.findings.length:null);
 const files=z310Count(Object.hasOwn(r,"files")?r.files:s.files),bytes=z310Count(Object.hasOwn(r,"bytes")?r.bytes:s.bytes);
 const active=Boolean(s.running||s.done)&&!!id;
 const same=active&&prev&&prev.id===id;
 const dt=same?(now-prev.now)/1000:0;
 const measurable=same&&s.running&&prev.running&&dt>0&&files!==null&&bytes!==null&&prev.files!==null&&prev.bytes!==null&&files>=prev.files&&bytes>=prev.bytes;
 return {state:active?{id,n,files,bytes,now,running:!!s.running}:null,alerts:active&&n!==null&&(!same||prev.n!==null)?Math.max(0,n-(same?prev.n:0)):null,filesRate:measurable?(files-prev.files)/dt:null,bytesRate:measurable?(bytes-prev.bytes)/dt:null};
}
function z310Remaining(used,bytes,mode){return mode==='full'&&z310Count(used)!==null&&z310Count(bytes)!==null?Math.max(0,used-bytes):null}
if(typeof module!=='undefined'&&module.exports)module.exports={z310Delta,z310Remaining};
