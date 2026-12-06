import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
assert.equal(process.platform,'linux');
const [base,root]=process.argv.slice(2);
const checks=[];
const alphabet='ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
async function request(path,options={}) {const response=await fetch(base+path,options);const bytes=Buffer.from(await response.arrayBuffer());return {status:response.status,headers:response.headers,bytes,json:()=>JSON.parse(bytes.toString())}}
const health=await request('/healthz');assert.equal(health.status,200);checks.push({name:'health',status:200});
for (const [url,file] of [['/','library.html'],['/play/text-recognition','text-recognition.html'],['/hold.js','hold.js'],['/letters-frame.js','letters-frame.js']]) {
 const response=await request(url);assert.equal(response.status,200);assert.deepEqual(response.bytes,await readFile(root+'/app/web/'+file));
 checks.push({name:'served source '+url,status:200,sha256:createHash('sha256').update(response.bytes).digest('hex')});
}
const home=(await request('/')).bytes.toString();assert.equal((home.match(/<article/g)||[]).length,3);assert.ok(!home.includes('流动字母')&&!home.includes('雾纹字母'));
for (const path of ['/play/letters','/play/letters-veil','/play?type=letters','/play?type=letters-veil']) {
 const response=await request(path,{redirect:'manual'});assert.equal(response.status,308);assert.ok(response.headers.get('location').startsWith('/play/text-recognition'));
 checks.push({name:'merged route '+path,status:308,location:response.headers.get('location')});
}
const catalog=(await request('/api/catalog')).json();
assert.deepEqual(catalog.published_types.map(x=>x.id),['entry','hold','text-recognition']);assert.equal(catalog.published_types[2].name,'文本识别');assert.equal(catalog.text_alphabet,alphabet);assert.equal(catalog.production_ready,false);
assert.deepEqual(catalog.text_levels,['classic','easy','standard','enhanced','hell']);
const imageHashes=new Set(),tokens=new Set();
for(const type of ['text-recognition','letters','letters-veil']) for(const level of catalog.text_levels) {
 const response=await request('/api/challenge',{method:'POST',headers:{Origin:base,'Content-Type':'application/json'},body:JSON.stringify({type,level,mode:'visual',site_key:catalog.demo_site,origin:base})});
 assert.equal(response.status,200);const q=response.json();assert.equal(q.type,'text-recognition');assert.equal(q.level,level);assert.equal(q.case_sensitive,true);assert.equal(q.mime,'image/png');assert.equal(q.choices,0);
 const png=Buffer.from(q.image,'base64');assert.ok(png.length>100&&png.length<=65536);
 const hash=createHash('sha256').update(png).digest('hex');assert.ok(!imageHashes.has(hash)&&!tokens.has(q.challenge));imageHashes.add(hash);tokens.add(q.challenge);
 checks.push({name:`canonical challenge ${type}/${level}`,status:200,canonicalType:q.type});
}
for(const path of ['/api/admin/sites','/admin']) {const response=await request(path);assert.equal(response.status,404);checks.push({name:path,status:404})}
const material=await request('/api/material?type=text-recognition&level=classic');assert.equal(material.status,400);checks.push({name:'no unbound text media',status:400});
await writeFile(root+'/evidence/http-result.json',JSON.stringify({platform:process.platform,node:process.version,base,checks,completedAt:new Date().toISOString()},null,2)+'\n');
console.log('PASS Linux public HTTPS: single neutral catalog, aliases, 62-character metadata, all five levels and exact served source');
