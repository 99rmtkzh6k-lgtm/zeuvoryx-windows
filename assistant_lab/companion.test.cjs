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
