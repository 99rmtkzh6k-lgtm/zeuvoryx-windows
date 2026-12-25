(function(){
'use strict';
const data=window.ZVX_OLYMPIANS,ready=new Set(data.map(x=>x[0]));
const byId=id=>document.getElementById(id);
const lang=byId('lang'),collection=byId('collection'),viewer=byId('viewer');
const c={
pt:{title:'Galeria do Olimpo',eyebrow:'MITOLOGIA GREGA',sub:'Divindades e lendas gregas em pinturas originais.',count:n=>n+' obras disponíveis',pending:'Pintura em preparação',open:'Ampliar',save:'Salvar imagem',close:'Fechar',next:'Próxima',note:'Interpretações artísticas originais de narrativas míticas, não retratos históricos. Algumas tradições incluem Héstia em vez de Dionísio. Salve as imagens para usá-las como papel de parede nas configurações do Windows.'},
en:{title:'Gallery of Olympus',eyebrow:'GREEK MYTHOLOGY',sub:'Greek divinities and myths in original paintings.',count:n=>n+' paintings available',pending:'Painting in preparation',open:'Enlarge',save:'Save image',close:'Close',next:'Next',note:'Original artistic interpretations of myths, not historical portraits. Some traditions include Hestia instead of Dionysus. Save the images to use as wallpaper in Windows settings.'},
es:{title:'Galería del Olimpo',eyebrow:'MITOLOGÍA GRIEGA',sub:'Divinidades y mitos griegos en pinturas originales.',count:n=>n+' obras disponibles',pending:'Pintura en preparación',open:'Ampliar',save:'Guardar imagen',close:'Cerrar',next:'Siguiente',note:'Interpretaciones artísticas originales de mitos, no retratos históricos. Algunas tradiciones incluyen a Hestia en lugar de Dioniso. Guarda las imágenes para usarlas como fondo en la configuración de Windows.'}
};
const available=data;let current=null;
function el(tag,text,cls){const e=document.createElement(tag);if(text)e.textContent=text;if(cls)e.className=cls;return e}
function url(id){return 'art/'+id+'.jpg';}
function t(){return c[lang.value]||c.pt}
function n(){return ['pt','en','es'].indexOf(lang.value)}
function open(item){current=item;const i=n();byId('artTitle').textContent=item[1+i];byId('large').alt=item[1+i];byId('large').src=url(item[0]);byId('download').href=url(item[0]);byId('download').download='ZEUVORYX-'+item[0]+'.jpg';if(!viewer.open)viewer.showModal();}
function render(){const s=t(),i=n();document.documentElement.lang=lang.value;document.title='ZEUVORYX — '+s.title;byId('back').textContent=({pt:'Voltar à sala',en:'Back to Classics',es:'Volver a Classics'})[lang.value];byId('title').textContent=s.title;byId('eyebrow').textContent=s.eyebrow;byId('subtitle').textContent=s.sub;byId('count').textContent=s.count(available.length);byId('note').textContent=s.note;byId('close').textContent=s.close;byId('next').textContent=s.next;byId('download').textContent=s.save;byId('next').disabled=available.length<2;collection.replaceChildren();
for(const a of data){const card=el('article'),body=el('div',null,'details');if(ready.has(a[0])){const img=el('img');img.src=url(a[0]);img.alt=a[1+i];img.loading='lazy';img.decoding='async';card.append(img);}else card.append(el('div',s.pending,'pending'));
body.append(el('h2',a[1+i]),el('div',a[4+i],'domain'),el('p',a[7+i]));if(ready.has(a[0])){const actions=el('div',null,'actions'),b=el('button',s.open,'open'),link=el('a',s.save);b.type='button';b.onclick=()=>open(a);link.href=url(a[0]);link.download='ZEUVORYX-'+a[0]+'.jpg';actions.append(b,link);body.append(actions)}card.append(body);collection.append(card);}if(current&&viewer.open)open(current)}
lang.onchange=render;byId('close').onclick=()=>viewer.close();byId('next').onclick=()=>{if(available.length>1)open(available[(available.indexOf(current)+1)%available.length])};viewer.addEventListener('close',()=>{byId('large').removeAttribute('src');current=null});
const requested=new URLSearchParams(location.search).get('lang');if(Object.hasOwn(c,requested))lang.value=requested;render();
})();
