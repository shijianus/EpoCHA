import assert from 'node:assert/strict';
import {writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
assert.equal(process.platform,'linux','BLOCKED: Linux required');
const [base,out]=process.argv.slice(2),records=[];
for(const path of ['/','/library','/play','/play/hold','/play/text-recognition','/materials','/brand','/research','/research/blind']){
 const r=await fetch(base+path),b=Buffer.from(await r.arrayBuffer());assert.equal(r.status,200,path);assert.ok(b.length);
 records.push({path,status:r.status,bytes:b.length,sha256:createHash('sha256').update(b).digest('hex')});
}
const catalog=await fetch(base+'/api/catalog').then(r=>r.json());
assert.deepEqual(catalog.published_types.map(t=>t.id),['entry','hold','text-recognition']);
assert.equal(catalog.production_ready,false);
assert.deepEqual(catalog.text_profiles.map(p=>p.id),['classic','easy','standard','enhanced','hell']);
const post=async(body)=>{const r=await fetch(base+'/api/challenge',{method:'POST',headers:{Origin:base,'Content-Type':'application/json'},body:JSON.stringify(body)});return {status:r.status,q:await r.json()}};
const common={site_key:catalog.demo_site,origin:base,type:'text-recognition',mode:'visual'},matrix=[],rejected=[];let previous;
for(const profile of catalog.text_profiles){
 assert.equal(profile.default_render_mode,'r027');
 if(profile.id!=='hell')assert.deepEqual(profile.render_modes.map(m=>m.id),['r027']);
 for(const mode of profile.render_modes){
  assert.ok(mode.levels.includes(profile.id));
  const r=await post({...common,level:profile.id,render_mode:mode.id,...(previous?{replace_challenge:previous}:{})});
  assert.equal(r.status,200,mode.id+'/'+profile.id);const q=r.q,b=Buffer.from(q.image,'base64');
  assert.equal(q.render_mode,mode.id);assert.equal(q.level,profile.id);assert.equal(q.case_sensitive,true);
  assert.ok(b.length<=65536);assert.equal(q.assurance,'experimental-visual');
  for(const field of ['answer','seed','verifier','glyphs'])assert.equal(Object.hasOwn(q,field),false);
  matrix.push({level:profile.id,mode:mode.id,bytes:b.length,version:q.renderer_version});previous=q.challenge;
 }
}
for(const level of catalog.text_levels.filter(l=>l!=='hell'))for(const mode of catalog.text_render_modes.filter(m=>m.id!=='r027')){
 const r=await post({...common,level,render_mode:mode.id,replace_challenge:previous});
 assert.equal(r.status,400);assert.deepEqual(r.q,{error:'request-rejected'});rejected.push({level,mode:mode.id,status:400});
}
const replacement=await post({...common,level:'standard',replace_challenge:previous});
assert.equal(replacement.status,200,'invalid combinations must not consume previous challenge');
assert.equal(replacement.q.render_mode,'r027');
assert.equal((await post({...common,level:'standard',replace_challenge:previous})).status,400,'replacement replay');
await writeFile(out+'/http-result.json',JSON.stringify({status:'PASS',platform:process.platform,base,records,matrix,rejected,replacementPreserved:true},null,2)+'\n');
console.log(`PASS public HTTP: ${matrix.length} valid combinations, ${rejected.length} rejected combinations, original default and replacement preserved`);
