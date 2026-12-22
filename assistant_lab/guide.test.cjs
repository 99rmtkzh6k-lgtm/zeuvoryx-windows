'use strict';
const {test}=require('node:test'),a=require('node:assert/strict');
const {intent,TARGETS}=require('./guide.js');
test('Portuguese requests route to stable targets',()=>{
 for(const [q,x] of [['Como faço uma varredura completa?','full'],['Quero varredura rápida','quick'],['Cancelar varredura','cancel'],['Onde fica a quarentena?','quarantine'],['Como uso o ClamAV?','clam'],['Examinar mensagem suspeita','fraud'],['verificar link','link'],['Verificar atualizações','update'],['sala de jogos','games'],['relatórios','reports'],['ajuda','help']])a.equal(intent(q),x,q)
});
test('English and Spanish',()=>{a.equal(intent('How do I run a full scan?'),'full');a.equal(intent('¿Dónde está la cuarentena?'),'quarantine');a.equal(intent('Análisis rápido Defender'),'defQuick')});
test('exact scope of Defender and ambiguous scan',()=>{a.equal(intent('varredura completa Defender'),'defFull');a.equal(intent('como faço uma varredura?'),'ambiguous');a.equal(intent('varredura rápida ou completa'),'ambiguous');a.equal(intent('cancelar varredura ClamAV'),null)});
test('unknown inputs and injection never become selectors',()=>{for(const q of ['<script>click()</script>','apagar arquivos','desativar Defender','x'.repeat(301),'not a feature','quarentena relatórios'])a.equal(intent(q),null,q);a.equal(Object.hasOwn(TARGETS,'__proto__'),false);a.equal(Object.isFrozen(TARGETS),true)});
