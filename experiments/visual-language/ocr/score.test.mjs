import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,mkdir,writeFile,readFile,rm} from 'node:fs/promises';
import {join} from 'node:path';
import {tmpdir} from 'node:os';
import {spawnSync} from 'node:child_process';
assert.equal(process.platform,'linux');
test('OCR configurations stay separate and missing, malformed, wrong case and timeout remain in denominators',async()=>{
 const root=await mkdtemp(join(tmpdir(),'epocha-ocr-score-'));
 try{
  for(const d of ['public','private','out'])await mkdir(join(root,d));
  const manifest=[0,1,2,3].map(n=>({id:String(n),mode:'fixture',level:'standard',image:`samples/${n}.png`}));
  await writeFile(join(root,'public/manifest.json'),JSON.stringify(manifest));
  await writeFile(join(root,'private/ground-truth.json'),JSON.stringify(manifest.map(r=>({id:r.id,answer:'Ag4mQ2'}))));
  const calls=[];
  for(const psm of [7,13])for(let n=0;n<4;n++){
   if(psm===13&&n===0)continue;
   calls.push(`${n}.png\t${psm}\t${n===3?124:0}\t1000000`);
   await writeFile(join(root,'out',`${n}.png.psm${psm}.txt`),['Ag4mQ2\n','ag4mQ2\n','bad',''][n]);
  }
  await writeFile(join(root,'out/calls.tsv'),calls.join('\n')+'\n');await writeFile(join(root,'out/tool-fingerprint.txt'),'fixture only');
  const p=spawnSync(process.execPath,[new URL('./score.mjs',import.meta.url).pathname,root,join(root,'out')],{encoding:'utf8'});assert.equal(p.status,0,p.stderr);
  const r=JSON.parse(await readFile(join(root,'out/ocr-summary.json'),'utf8'));
  assert.equal(r.configurations.psm7.fixture.n,4);assert.equal(r.configurations.psm7.fixture.exact,1);assert.equal(r.configurations.psm7.fixture.malformed,1);assert.equal(r.configurations.psm7.fixture.tool_failures,1);
  assert.equal(r.configurations.psm13.fixture.n,4);assert.equal(r.configurations.psm13.fixture.exact,0);assert.equal(r.configurations.psm13.fixture.tool_failures,2);assert.ok(!JSON.stringify(r).includes('Ag4mQ2'));
 }finally{await rm(root,{recursive:true,force:true})}
});
