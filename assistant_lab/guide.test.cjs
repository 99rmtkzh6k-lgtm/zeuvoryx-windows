'use strict';
const {test}=require('node:test'),a=require('node:assert/strict');
const {intent,TARGETS}=require('./guide.js');
test('Portuguese requests route to stable targets',()=>{
 for(const [q,x] of [['Como faço uma varredura completa?','full'],['Quero varredura rápida','quick'],['Cancelar varredura','cancel'],['Onde fica a quarentena?','quarantine'],['Como uso o ClamAV?','clam'],['Examinar mensagem suspeita','fraud'],['verificar link','link'],['Verificar atualizações','update'],['sala de jogos','games'],['relatórios','reports'],['ajuda','help']])a.equal(intent(q),x,q)
});
test('English and Spanish',()=>{a.equal(intent('How do I run a full scan?'),'full');a.equal(intent('¿Dónde está la cuarentena?'),'quarantine');a.equal(intent('Análisis rápido Defender'),'defQuick')});
test('exact scope of Defender and ambiguous scan',()=>{a.equal(intent('varredura completa Defender'),'defFull');a.equal(intent('como faço uma varredura?'),'ambiguous');a.equal(intent('varredura rápida ou completa'),'ambiguous');a.equal(intent('cancelar varredura ClamAV'),null)});
test('unknown inputs and injection never become selectors',()=>{for(const q of ['<script>click()</script>','apagar arquivos','desativar Defender','x'.repeat(301),'not a feature','quarentena relatórios'])a.equal(intent(q),null,q);a.equal(Object.hasOwn(TARGETS,'__proto__'),false);a.equal(Object.isFrozen(TARGETS),true)});

const {readRegistry,registryDetail}=require('./guide.js');
const registry=require('./zeus_registry.json');
test('Registry contract consumes all registered fields and localized descriptions',()=>{
 const records=readRegistry(registry);
 a.equal(Object.keys(records).length,20);
 for(const c of registry.controls){
  a.equal(TARGETS[c.id],c.selector);
  for(const l of ['pt','en','es']){
   const d=registryDetail(c.id,l);a.equal(d.description,c.description[l]);a.equal(d.status,c.status);a.ok(d.statusLabel);
  }
  a.equal(registryDetail(c.id,'unsupported').description,c.description.pt);
 }
 a.equal(registryDetail('not-a-control','pt'),null);
 a.equal(registryDetail('__proto__','pt'),null);
});
test('Registry fails closed on malformed schema or records',()=>{
 const mutations=[
  r=>r.schema=1,r=>r.platform='other',r=>r.coverage='',r=>r.controls=[],
  r=>r.controls[0].id='__proto__',r=>r.controls[1].id=r.controls[0].id,
  r=>r.controls[1].selector=r.controls[0].selector,r=>r.controls[0].selector='*',
  r=>delete r.controls[0].description,r=>delete r.controls[0].description.es,
  r=>r.controls[0].description.pt=' ',r=>r.controls[0].status='ready',
  r=>r.controls[0].extra='unexpected',r=>r.extra='unexpected'
 ];
 for(const mutate of mutations){const r=structuredClone(registry);mutate(r);a.throws(()=>readRegistry(r));}
 console.log('Registry negative cases: '+mutations.length+'/'+mutations.length);
});
