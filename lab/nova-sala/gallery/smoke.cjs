const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const root=__dirname;const read=n=>fs.readFileSync(path.join(root,n),'utf8');const context=vm.createContext({window:{}});
for(const f of ['catalog.js'])vm.runInContext(read(f),context);
new vm.Script(read('gallery.js'));const {ZVX_OLYMPIANS:catalog}=context.window;const available=catalog.map(a=>a[0]);
assert(catalog.length>=12&&catalog.length<=100);assert.equal(new Set(available).size,available.length);assert.deepEqual([...available].sort(),fs.readdirSync(path.join(root,'art')).filter(f=>f.endsWith('.jpg')).map(f=>f.slice(0,-4)).sort());
for(const row of catalog){assert.equal(row.length,10);for(const item of row)assert.equal(typeof item,'string');assert.match(row[0],/^\d{3}-[a-z0-9]+(?:-[a-z0-9]+)*$/);}
for(const id of available){assert(catalog.some(a=>a[0]===id));const art=fs.readFileSync(path.join(root,'art',id+'.jpg'));assert.equal(art.readUInt16BE(0),0xffd8);assert.equal(art.readUInt16BE(art.length-2),0xffd9);assert(art.length>100000&&art.length<2*1024*1024);}
assert(!read('catalog.js').match(/arquimedes|archimedes/i));const html=read('index.html');
for(const file of ['catalog.js','gallery.js','gallery.css'])assert(html.includes(file));
assert(!/https?:\/\//.test(read('gallery.js')));assert(!/fetch\(|XMLHttpRequest|localStorage|speechSynthesis|setInterval/.test(read('gallery.js')));
console.log('PASS: Olympus catalog, '+available.length+' available local artworks, unique IDs, valid JPEG signature, JS syntax; no networking or polling.');
