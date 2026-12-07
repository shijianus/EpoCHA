import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,mkdir,writeFile,readFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {spawnSync} from 'node:child_process';
assert.equal(process.platform,'linux','Linux required');
test('exact case, malformed and missing records remain failures; anonymous blind records score privately',async()=>{
 const root=await mkdtemp(join(tmpdir(),'epocha-score-fixture-'));
 try{
  await mkdir(join(root,'public'));await mkdir(join(root,'private'));
  const manifest=[0,1,2,3].map(n=>({id:String(n),mode:'control',level:'standard',image:`samples/${n}.png`}));
  await writeFile(join(root,'public/manifest.json'),JSON.stringify(manifest));
  await writeFile(join(root,'private/ground-truth.json'),JSON.stringify(manifest.map(r=>({id:r.id,answer:'Ag4mQ2'}))));
  const predictions=['Ag4mQ2','ag4mQ2','bad',''].map((text,n)=>({image:`samples/${n}.png`,text,error:n===3?'timeout':'',wall_ms:2,cpu_ms:1}));
  const path=join(root,'predictions.json');await writeFile(path,JSON.stringify({engine:'fixture',configuration:'test',predictions}));
  const human=join(root,'human.json');await writeFile(join(root,'private/blind-mapping.json'),JSON.stringify([{image:'blind-images/opaque.png',mode:'control',answer:'Ag4mQ2'}]));
  await writeFile(human,JSON.stringify({participant:'synthetic-scoring-fixture-only',agent_generated:false,responses:[{image:'blind-images/opaque.png',answer:'Ag4mQ2',duration_ms:1200,skipped:false}]}));
  const script=new URL('./score.mjs',import.meta.url).pathname;
  let p=spawnSync(process.execPath,[script,root,path,human],{encoding:'utf8'});assert.equal(p.status,0,p.stderr);
  const r=JSON.parse(await readFile(join(root,'public/machine-summary.json'),'utf8'));
  assert.equal(r.groups.control.n,4);assert.equal(r.groups.control.exact,1);assert.equal(r.groups.control.malformed,1);assert.equal(r.groups.control.tool_failures,1);assert.equal(r.groups.control.character_matches,11);assert.equal(r.human.participants[0].correct,1);
  assert.ok(!JSON.stringify(r).includes('Ag4mQ2'),'truth leaked into public report');
  await writeFile(path,JSON.stringify({predictions:predictions.slice(0,3)}));p=spawnSync(process.execPath,[script,root,path],{encoding:'utf8'});assert.notEqual(p.status,0,'missing prediction accepted');
 }finally{await rm(root,{recursive:true,force:true})}
});
