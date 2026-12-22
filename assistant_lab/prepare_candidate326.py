"""Finalize the generated 3.0.26 LAB build AFTER the verified 3.0.25 generation pipeline."""
from pathlib import Path
for p in list(Path('.').rglob('*.go'))+[Path('desktop.html'),Path('setup309.iss')]:
    if '.git' in p.parts: continue
    old=p.read_text(encoding='utf-8')
    new=old.replace('3.0.25','3.0.26')
    if p.name=='desktop.html':
        new=new.replace('Licença e fonte correspondente também acompanham o pacote LAB.', 'ClamAV é opcional e não incluído nesta compilação portátil de validação; consulte a fonte e a licença oficiais.')
    if new!=old:p.write_text(new,encoding='utf-8')
for f in ('desktop.html','desktop_windows.go','engine/scan_upgrade.go','updater/check.go','audit/audit.go','setup309.iss'):
    s=Path(f).read_text(encoding='utf-8')
    if '3.0.26' not in s:raise RuntimeError('Version identity missing: '+f)
print('Finalized 3.0.26 LAB candidate source identity; no stable release.')

# First-opening UI: runs only after Windows has allowed the process to start.
p = Path('desktop.html')
s = p.read_text(encoding='utf-8')
anchor = '</body></html>'
assert s.count(anchor) == 1
welcome = """<script>
(function(){
function start(){
 const d=document, main=d.querySelector('main'); if(!main)return;
 const footer=d.createElement('footer');footer.textContent='Produto de autogestão. Sem suporte por telefone ou WhatsApp. O assistente Zeus ensina a usar. Seus direitos legais permanecem preservados.';footer.style.cssText='padding:12px;font-size:12px';main.append(footer);
 try{if(localStorage.getItem('zvxFirstOpening326')==='yes')return}catch(e){}
 const box=d.createElement('dialog');box.id='zvxFirstOpening';box.style.cssText='max-width:480px;width:85%;padding:24px;border:1px solid #888;border-radius:12px;background:#182638;color:white';
 const h=d.createElement('h2');h.textContent='OPA! SOU EU, O ZEUVORYX!';
 const p=d.createElement('p');p.textContent='O Windows pode mostrar uma tela azul antes de abrir. Baixe somente pelo GitHub oficial do ZEUVORYX. Confira a versão e o código SHA-256 publicado junto ao arquivo. Se aparecer um aviso, leia Mais informações para conferir o aplicativo. Se não reconhecer a origem, ou se o Windows indicar uma ameaça, não abra. Mantenha a proteção do Windows ligada.';
 const note=d.createElement('p');note.textContent='Você já abriu o programa. Esta tela é apenas uma orientação, não uma permissão do Windows.';
 const b=d.createElement('button');b.type='button';b.textContent='ENTENDI, PODE ABRIR';b.onclick=function(){try{localStorage.setItem('zvxFirstOpening326','yes')}catch(e){}box.close();box.remove()};
 box.append(h,p,note,b);d.body.append(box);box.showModal();
}
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',start,{once:true});else start();
})();
</script>"""
p.write_text(s.replace(anchor,welcome+anchor,1),encoding='utf-8')
