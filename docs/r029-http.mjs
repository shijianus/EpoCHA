import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFile,writeFile} from 'node:fs/promises';
assert.equal(process.platform,'linux','BLOCKED: Linux required');
const [base,root,out]=process.argv.slice(2);
const sha=b=>createHash('sha256').update(b).digest('hex');
const routes=[];
for(const [path,file] of [['/','library.html'],['/library','library.html'],['/play','play.html'],['/play/hold','hold.html'],['/play/text-recognition','text-recognition.html'],['/materials','bank.html'],['/widget.js','widget.js'],['/hold.js','hold.js'],['/letters-frame.js','letters-frame.js']]){
 const r=await fetch(base+path);assert.equal(r.status,200);assert.equal(sha(Buffer.from(await r.arrayBuffer())),sha(await readFile(root+'/web/'+file)));routes.push({path,status:r.status});
}
const catalog=await fetch(base+'/api/catalog').then(r=>r.json());
assert.deepEqual(catalog.published_types.map(t=>t.id),['entry','hold','text-recognition']);
assert.equal(catalog.types.length,12);assert.equal(catalog.text_render_modes.length,7);assert.equal(catalog.production_ready,false);
const post=async(path,body,origin=base)=>{const r=await fetch(base+path,{method:'POST',headers:{Origin:origin,'Content-Type':'application/json'},body:JSON.stringify(body)});return {status:r.status,data:await r.json()}};
const body={site_key:catalog.demo_site,origin:base,type:'text-recognition',mode:'visual',level:'classic'};
let previous;const matrix=[],identities=new Set(),images=new Set();
for(const mode of ['r027','negative','deconstructed','contour','fragmented','gestalt','texture'])for(const level of ['classic','easy','standard','enhanced','hell']){
 const start=performance.now();const r=await post('/api/challenge',{...body,level,render_mode:mode,...(previous?{replace_challenge:previous}:{})});
 assert.equal(r.status,200);const q=r.data;
 assert.equal(q.render_mode,mode);assert.equal(q.level,level);assert.equal(q.type,'text-recognition');assert.equal(q.case_sensitive,true);assert.equal(q.assurance,'experimental-visual');
 for(const name of ['answer','verifier','seed','glyphs','private'])assert.equal(Object.hasOwn(q,name),false);
 const image=Buffer.from(q.image,'base64');assert.ok(image.length<=65536);assert.equal(image.subarray(1,4).toString(),'PNG');
 const dimensions=[image.readUInt32BE(16),image.readUInt32BE(20)];assert.deepEqual(dimensions,mode==='r027'?[1056,288]:[264,96]);
 const id=sha(q.challenge),hash=sha(image);assert.ok(!identities.has(id)&&!images.has(hash));identities.add(id);images.add(hash);
 matrix.push({mode,level,presentation:q.presentation,dimensions,pngBytes:image.length,issueMS:performance.now()-start,challengeSHA256:id,imageSHA256:hash});previous=q.challenge;
}
assert.equal((await post('/api/challenge',{...body,render_mode:'unknown',replace_challenge:previous})).status,400);
assert.equal((await post('/api/challenge',{...body,site_key:'not-configured',render_mode:'negative'})).status,400);
assert.equal((await post('/api/challenge',{...body,render_mode:'negative'},'https://untrusted.example')).status,403);
for(const type of catalog.types.filter(t=>!['entry','hold'].includes(t.id)).map(t=>t.id))assert.equal((await post('/api/challenge',{...body,type,level:'easy'})).status,400);
for(const path of ['/config.json','/preview.db','/private/ground-truth.json','/ground-truth.json','/api/answer'])assert.equal((await fetch(base+path)).status,404);
await writeFile(out+'/http-result.json',JSON.stringify({status:'PASS',platform:process.platform,base,routes,matrix,originRejected:true,unknownModeRejected:true,archiveIssuanceRejected:true,privatePathsRejected:true},null,2)+'\n');
console.log('PASS public HTTP: exact web bytes, 35 fresh challenge identities/images, budgets, Origin/site/mode policy, archive boundary, private paths');
