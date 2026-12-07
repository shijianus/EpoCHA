import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
assert.equal(process.platform,'linux','BLOCKED: Linux required');
const [base,root,evidence]=process.argv.slice(2);
const result={platform:process.platform,url:base,checks:[],at:new Date().toISOString()};
for(const [path,file] of [['/','library.html'],['/play/text-recognition','text-recognition.html'],['/letters-frame.js','letters-frame.js'],['/letters.css','letters.css'],['/hold.js','hold.js']]) {
 const r=await fetch(base+path);assert.equal(r.status,200);
 const bytes=Buffer.from(await r.arrayBuffer());assert.deepEqual(bytes,await readFile(root+'/web/'+file));
 result.checks.push({path,status:200,sha256:createHash('sha256').update(bytes).digest('hex')});
}
const c=await fetch(base+'/api/catalog').then(r=>r.json());
assert.equal(c.published_types.length,3);
assert.equal(c.published_types[2].id,'text-recognition');
assert.equal(c.published_types[2].name,'二维扰字');
assert.match(c.published_types[2].variation,/二维.*分割/);
assert.equal(c.text_alphabet,'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789');
assert.deepEqual(c.text_levels,['classic','easy','standard','enhanced','hell']);
for(const level of c.text_levels) {
 const r=await fetch(base+'/api/challenge',{method:'POST',headers:{'Content-Type':'application/json','Origin':base},body:JSON.stringify({site_key:c.demo_site,origin:base,type:'text-recognition',mode:'visual',level})});
 assert.equal(r.status,200);
 const q=await r.json();assert.equal(q.type,'text-recognition');assert.equal(q.case_sensitive,true);assert.equal(q.mime,'image/png');
 for(const key of ['answer','verifier','seed','glyphs','layers'])assert.equal(key in q,false);
 const raw=Buffer.from(q.image,'base64');assert.ok(raw.length<=65536);assert.equal(raw.readUInt32BE(16),1056);assert.equal(raw.readUInt32BE(20),288);
 result.checks.push({level,status:200,bytes:raw.length,width:1056,height:288,caseSensitive:true});
}
for(const path of ['/play/letters','/play/letters-veil']) {const r=await fetch(base+path,{redirect:'manual'});assert.equal(r.status,308);assert.match(r.headers.get('location'),/^\/play\/text-recognition/)}
for(const path of ['/admin','/api/admin/sites'])assert.equal((await fetch(base+path)).status,404);
await writeFile(evidence+'/http-result.json',JSON.stringify(result,null,2)+'\n');
console.log('PASS Linux public HTTPS, source bytes, canonical name, five levels and private-field boundary');
