'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {profile,welcome,alerts,answer}=require('./core.cjs');
const now=new Date('2026-12-22T09:00:00');
const checked=now.toISOString();
const run=(s,seen=new Set(),prefs={})=>alerts(s,'pt-BR',now,seen,prefs);
const scan=(state,other={})=>({id:'native-scan-1',state,checkedAt:checked,mode:'full',...other});
test('remember only sanitized name and preferences',()=>{
  assert.deepEqual(profile({name:' Leonardo  Botelho ',voice:true,rawPassword:'secret'}),{name:'Leonardo Botelho',voice:true,reminders:true});
  for(const bad of ['<script>','123','a'.repeat(51),'a@b.com'])assert.equal(profile({name:bad}).name,'');
});
test('ask name and confirm remembered identity',()=>{
  assert.equal(welcome({},'pt',now).needs,'name');
  assert.equal(welcome({name:'Leonardo'},'pt',now).needs,'confirmation');
  assert.equal(welcome({name:'Leonardo'},'pt',now,true).text,'Bom dia, Leonardo!');
});
test('greeting follows supplied real local clock in three languages',()=>{
  assert.match(welcome({name:'Leonardo'},'pt',new Date(2026,11,22,14),true).text,/Boa tarde/);
  assert.match(welcome({name:'Leonardo'},'en',new Date(2026,11,22,20),true).text,/Good evening/);
  assert.match(welcome({name:'Leonardo'},'es',now,true).text,/Buenos días/);
});
test('no evidence means no notification',()=>assert.deepEqual(run({}),[]));
test('stale data ignored',()=>assert.deepEqual(run({scan:scan('running',{checkedAt:'2025-01-01'}),defender:{available:true,activeThreats:3,checkedAt:'2025-01-01'}}),[]));
test('running from verified scan, deduplicated',()=>{
  const seen=new Set(),data={scan:scan('running')};
  assert.match(run(data,seen)[0].text,/andamento/);assert.deepEqual(run(data,seen),[]);
});
test('cancel is never completion',()=>{
  const rows=run({scan:scan('cancelled',{finishedAt:checked}),history:{available:true,checkedAt:checked,lastCompleteAt:null,completeInventory:true}});
  assert.equal(rows.length,1);assert.match(rows[0].text,/cancelada/);
});
test('failure is not successful scan',()=>assert.match(run({scan:scan('failed')})[0].text,/não terminou/));
test('completed requires real finish and preserves partial coverage',()=>{
  assert.deepEqual(run({scan:scan('completed')}),[]);
  assert.match(run({scan:scan('completed',{finishedAt:checked,partial:true})})[0].text,/parcial/);
  assert.match(run({scan:scan('completed',{finishedAt:checked})})[0].text,/conferida/);
});
test('advisory, ClamAV and Defender sources never conflated',()=>{
  const rows=run({scan:scan('running',{advisoryCount:4,clamDetectionCount:2}),defender:{available:true,activeThreats:1,checkedAt:checked}});
  assert.equal(rows[0].source,'ZEUVORYX');assert.match(rows[0].text,/não confirma vírus/);
  assert.equal(rows[1].source,'ClamAV');assert.equal(rows[2].source,'Microsoft Defender');
});
test('no fake detection for unavailable or malformed values',()=>{
  assert.equal(run({scan:scan('running',{advisoryCount:'4',clamDetectionCount:-1}),defender:{available:false,activeThreats:3,checkedAt:checked}}).length,1);
});
test('updates must be verified, current and valid',()=>{
  const u={available:true,version:'3.0.26 LAB',checkedAt:checked};
  assert.deepEqual(run({update:u}),[]);
  assert.match(run({update:{...u,verified:true}})[0].text,/3.0.26 LAB/);
  assert.deepEqual(run({update:{...u,verified:true,version:'<script>'}}),[]);
});
test('full scan reminder requires authoritative history and is optional',()=>{
  const h={available:true,checkedAt:checked,lastCompleteAt:null};
  assert.deepEqual(run({history:h}),[]);
  assert.match(run({history:{...h,completeInventory:true}})[0].text,/Não encontrei registro/);
  assert.match(run({history:{...h,lastCompleteAt:'2026-11-20T09:00:00'}})[0].text,/Faz tempo/);
  assert.deepEqual(run({history:{...h,completeInventory:true}},new Set(),{reminders:false}),[]);
});
test('Classics invitation only from real eligibility and visit state',()=>{
  assert.deepEqual(run({games:{available:false,visitedToday:false,checkedAt:checked}}),[]);
  assert.deepEqual(run({games:{available:true,visitedToday:true,checkedAt:checked}}),[]);
  assert.match(run({games:{available:true,visitedToday:false,checkedAt:checked}})[0].text,/Classics/);
});
test('FAQ grounds supported questions and declines unsupported requests',()=>{
  assert.equal(answer('Como compro ClamAV?','pt').source,'https://docs.clamav.net/');
  assert.match(answer('E proteção residente?','pt').text,/Microsoft Defender/);
  assert.equal(answer('O que é IA?','pt').kind,'documented');
  assert.equal(answer('qual a previsão da bolsa amanhã?','pt').kind,'unknown');
});
test('existing local help is used only when strong unique match',()=>{
 const a={title:'Varredura rápida',tags:'scanner rápida',answer:'Resposta oficial armazenada.'};
 assert.equal(answer('varredura rápida','pt',[a]).text,a.answer);
 assert.equal(answer('varredura rápida','pt',[a,{...a,title:'Varredura rápida'}]).kind,'unknown');
});
