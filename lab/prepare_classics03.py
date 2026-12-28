"""Replace only the retired local game launcher, without adding a browser bridge to the scanner."""
from pathlib import Path
import re
def one(s,a,b):
    if s.count(a)!=1:raise RuntimeError("Classics anchor "+a[:110]+" count="+str(s.count(a)))
    return s.replace(a,b,1)
def rx(s,a,b):
    s,n=re.subn(a,b,s)
    if n!=1:raise RuntimeError("Classics regex "+a+" count="+str(n))
    return s
root=Path(".")
Path("classics03_windows.go").write_text(Path("lab/classics03_windows.go.txt").read_text(encoding="utf-8"),encoding="utf-8")
p=Path("desktop_windows.go");s=p.read_text(encoding="utf-8")
s=one(s,'import (','import (\n "github.com/zeuvoryx/zeuvoryx/familygate"')
s=one(s,'if !bind("zLabCheck", labcheck.Run) { return }','''if !bind("zLabCheck", labcheck.Run) { return }
familyDir,familyDirErr:=os.UserConfigDir()
familyPath:="";if familyDirErr==nil{familyPath=filepath.Join(familyDir,"ZEUVORYX","family314.json")}
family314=familygate.Open(familyPath)
if !bind("openClassics03",openClassics03){return}
if !bind("zvxMusic19ClassicsActive",func()bool{ classics03mu.Lock();defer classics03mu.Unlock();return classics03running }){return}
if !bind("familyStatus314",family314.Status){return}
if !bind("familySaveClassics03",setFamilyClassics03){return}
if !bind("familyDNSCheck314",func()familygate.DNSCheck{return familySystemDNS314(nativeCtx)}){return}
''')
p.write_text(s,encoding="utf-8")
p=Path("desktop.html");s=p.read_text(encoding="utf-8")
s=one(s,'</nav>','<button id="zClassicsNav03" type="button">Sala de jogos</button><button id="zFamilyNav314" type="button" data-page="family03">Controle parental</button></nav>')
# Integrate the existing navigation registry; do not alter the scanner route or callbacks.
pat=r"(\[[^\[\]\r\n]*'overview'[^\[\]\r\n]*'intel'[^\[\]\r\n]*\])(?=\.forEach\(id=>el\(id\)\.classList\.toggle\('hidden',id!==b\.dataset\.page\))"
s=rx(s,pat,lambda m:m[1][:-1]+",'family03']")
family='''<section id="family03" class="hidden card"><h2>Controle familiar independente</h2><p>O catálogo externo novo não possui classificação individual homologada. Com o controle ativado, a sala inteira fica bloqueada. Não alteramos configurações do Windows nem bloqueamos outros navegadores.</p><label><input id="zFamilyEnable" type="checkbox"> Bloquear acesso à sala de jogos</label><label for="zFamilyPassword">Senha do responsável (10–128 caracteres)</label><input id="zFamilyPassword" type="password" maxlength="128" autocomplete="off"><button id="zFamilySave">Salvar regras</button><p id="zFamilyStatus" role="status"></p><div class="entry"><h3>Proteção no Windows</h3><p>Configure e revise os controles nativos do Microsoft Family Safety com o responsável. O ZEUVORYX não presume que estejam ativos. O filtro DNS familiar é independente e não é alterado pelo aplicativo.</p><button id="zFamilyDNSCheck">Testar DNS atual</button><p id="zFamilyDNSResult" role="status">Não testado; cobertura não confirmada.</p></div></section><p id="zClassicsStatus03" role="status" class="sub"></p>'''
s=one(s,'</main>',family+'</main>')
js=''';(()=>{const z=id=>document.getElementById(id);
const showError=e=>String(e?.message||e);
const open=z("zClassicsNav03");open.onclick=async()=>{open.disabled=true;try{if(await window.openClassics03()===true)z("zClassicsStatus03").textContent="Sala Classics 04 LAB aberta em processo separado.";else z("zClassicsStatus03").textContent="A sala não abriu."}catch(e){z("zClassicsStatus03").textContent=showError(e)}finally{open.disabled=false}};
const load=async()=>{try{const s=await window.familyStatus314();z("zFamilyEnable").checked=s.policy.enabled;z("zFamilyStatus").textContent=s.problem||(s.policy.enabled?"Sala bloqueada pelo responsável":"Sala liberada. Links externos não são classificados.");}catch(e){z("zFamilyStatus").textContent=showError(e)}};
z("zFamilyNav314").addEventListener("click",load);
z("zFamilySave").onclick=async()=>{const b=z("zFamilySave");b.disabled=true;try{await window.familySaveClassics03(z("zFamilyEnable").checked,z("zFamilyPassword").value);await load()}catch(e){z("zFamilyStatus").textContent=showError(e)}finally{z("zFamilyPassword").value="";b.disabled=false}};
z("zFamilyDNSCheck").onclick=async()=>{const b=z("zFamilyDNSCheck"),out=z("zFamilyDNSResult");b.disabled=true;out.textContent="Consultando DNS padrão…";try{const r=await window.familyDNSCheck314();out.textContent=({test_passed:"Bloqueio observado nos dois domínios de teste IPv4",test_not_blocked:"Um ou mais domínios de teste não bloqueados",inconclusive:"Teste inconclusivo"}[r.status]||"Inconclusivo")+" · resultado limitado ao teste DNS IPv4."}catch(e){out.textContent=showError(e)}finally{b.disabled=false}};
})();'''
s=one(s,'</script></body></html>',js+'</script></body></html>')
for obsolete in ('zArcade2048','zRetroDocs','class GameWindow','id="zGames314"'):
    if obsolete in s:raise RuntimeError("Legacy game runtime active: "+obsolete)
p.write_text(s,encoding="utf-8")
p=Path("setup309.iss");s=p.read_text(encoding="utf-8")
s=one(s,'[Files]','[Files]\nSource: "dist\\ClassicsRoom\\*"; DestDir: "{app}\\ClassicsRoom"; Flags: ignoreversion recursesubdirs createallsubdirs')
p.write_text(s,encoding="utf-8")
print("Classics 04: isolated fixed executable, family policy, no legacy game runtime, recursive package.")
