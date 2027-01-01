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
const levels=['classic','easy','standard','enhanced','hell'];
assert.deepEqual(catalog.text_levels,levels);
assert.deepEqual(catalog.text_profiles.map(p=>p.id),levels);
const hell=catalog.text_profiles[4],ids=hell.render_modes.map(m=>m.id);
const order=['adaptive-negative','relief','negative','deconstructed','contour','fragmented','gestalt','texture','adaptive','slide','flashlight'];
assert.deepEqual(ids,order.filter(id=>ids.includes(id)));
assert.deepEqual(catalog.text_render_modes.filter(mode=>mode.levels.includes('hell')),hell.render_modes);
assert.equal(hell.default_render_mode,ids[0]??'');
for(const mode of hell.render_modes){
 assert.deepEqual(mode.levels,['hell']);
 assert.equal(mode.group,['adaptive-negative','relief','slide','flashlight'].includes(mode.id)?'candidate':'historical');
}
const post=async(body)=>{const r=await fetch(base+'/api/challenge',{method:'POST',headers:{Origin:base,'Content-Type':'application/json'},body:JSON.stringify(body)});return {status:r.status,q:await r.json()}};
const common={site_key:catalog.demo_site,origin:base,type:'text-recognition',mode:'visual'},matrix=[],rejected=[];let previous;
for(const profile of catalog.text_profiles){
 if(profile.id!=='hell'){
  assert.equal(profile.default_render_mode,'r027');
  assert.deepEqual(profile.render_modes.map(m=>m.id),profile.id==='enhanced'?['r027','texture-r041']:['r027']);
  assert.equal(profile.render_modes[0].group,'baseline');
  assert.deepEqual(profile.render_modes[0].levels,levels.slice(0,4));
 }
 for(const mode of profile.render_modes){
  assert.ok(mode.levels.includes(profile.id));
  const r=await post({...common,level:profile.id,render_mode:mode.id,...(previous?{replace_challenge:previous}:{})});
  assert.equal(r.status,200,mode.id+'/'+profile.id);const q=r.q,b=Buffer.from(q.image,'base64');
  assert.equal(q.render_mode,mode.id);assert.equal(q.level,profile.id);assert.equal(q.case_sensitive===true,mode.id!=='texture'&&mode.id!=='texture-r041');
  if(mode.id==='texture'||mode.id==='texture-r041')assert.equal(q.renderer_version,'r041.1');
  assert.equal(q.presentation,mode.presentation);
  if(mode.id==='adaptive-negative')assert.equal(q.renderer_version,'r033.1');
  if(mode.id==='relief')assert.equal(q.renderer_version,'r032.1');
  assert.ok(b.length>0&&b.length<=65536);assert.equal(q.assurance,'experimental-visual');
  assert.ok(q.challenge&&q.challenge!==previous);
  for(const field of ['answer','seed','verifier','glyphs'])assert.equal(Object.hasOwn(q,field),false);
  matrix.push({level:profile.id,mode:mode.id,bytes:b.length,version:q.renderer_version});previous=q.challenge;
 }
}
const reject=async(fields,error='request-rejected')=>{
 const r=await post({...common,...fields,replace_challenge:previous});
 assert.equal(r.status,400);assert.deepEqual(r.q,{error});
 rejected.push({type:fields.type??common.type,level:fields.level,mode:fields.render_mode??null,status:r.status});
};
if(ids.length){
 const r=await post({...common,level:'hell',replace_challenge:previous});
 assert.equal(r.status,200);assert.equal(r.q.render_mode,ids[0]);assert.ok(r.q.challenge&&r.q.challenge!==previous);
 previous=r.q.challenge;
}else{
 await reject({level:'hell'});
 await reject({level:'hell',render_mode:'adaptive-negative'});
}
for(const type of ['text-recognition','letters','letters-veil'])await reject({type,level:'hell',render_mode:'r027'});
await reject({level:'hell',render_mode:['adaptive-negative','relief']},'invalid-request');
await reject({level:'hell',render_mode:'adaptive-negative,relief'});
for(const level of levels.slice(0,4))for(const id of order)await reject({level,render_mode:id});
for(const level of levels.filter(level=>level!=='enhanced'))await reject({level,render_mode:'texture-r041'});
const replacement=await post({...common,level:'standard',replace_challenge:previous});
assert.equal(replacement.status,200,'invalid combinations must not consume previous challenge');
assert.equal(replacement.q.render_mode,'r027');
assert.equal((await post({...common,level:'standard',replace_challenge:previous})).status,400,'replacement replay');
await writeFile(out+'/http-result.json',JSON.stringify({status:'PASS',platform:process.platform,base,records,matrix,rejected,hellDefault:hell.default_render_mode,replacementPreserved:true},null,2)+'\n');
console.log(`PASS public HTTP: ${matrix.length} valid combinations, ${rejected.length} rejected combinations, hell default ${hell.default_render_mode||'disabled'}, replacement preserved`);
