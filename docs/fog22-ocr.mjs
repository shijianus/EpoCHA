import assert from 'node:assert/strict';
import { readFile, writeFile } from 'node:fs/promises';
import { spawnSync } from 'node:child_process';
import { join } from 'node:path';

assert.equal(process.platform,'linux','BLOCKED: Linux required');
const root=process.argv[2];
assert.ok(root,'Pass the private offline sample directory');
const version=spawnSync('tesseract',['--version'],{encoding:'utf8',timeout:10000});
if(version.error?.code==='ENOENT') {
  console.log(JSON.stringify({status:'BLOCKED',reason:'No installed OCR executable; no tools installed or downloaded.'}));
  process.exit(3);
}
assert.equal(version.status,0,version.stderr);
const truth=JSON.parse(await readFile(join(root,'ground-truth.json'),'utf8'));
const manifest=JSON.parse(await readFile(join(root,'manifest.json'),'utf8'));
const answers=new Map(truth.map(x=>[x.ID,x.Answer]));
assert.equal(truth.length,40);
assert.equal(manifest.length,280);
const edit=(a,b)=>{
  let row=Array.from({length:b.length+1},(_,i)=>i);
  for(let i=1;i<=a.length;i++) {const next=[i];for(let j=1;j<=b.length;j++) next[j]=Math.min(next[j-1]+1,row[j]+1,row[j-1]+(a[i-1]===b[j-1]?0:1));row=next;}
  return row[b.length];
};
const groups={};
const raw=[];
for(const rec of manifest) {
  const answer=answers.get(rec.ID);
  assert.match(answer,/^[A-Za-z0-9]{6}$/);
  const g=groups[rec.Group]??= {questions:0,exact:0,firstFrameExact:0,characterMatches:0,characters:0,toolFailures:0,malformed:0,calls:0};
  let exact=false,best=6;
  for(const [index,file] of rec.Frames.entries()) {
    // Fixed before evaluation: English, single text line, raw pixels. This is
    // a narrow baseline, not an optimized OCR attack or a security gate.
    const p=spawnSync('tesseract',[join(root,file),'stdout','-l','eng','--psm','7','-c','tessedit_char_whitelist=ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'],{encoding:'utf8',timeout:15000,env:{...process.env,OMP_THREAD_LIMIT:'1'}});
    g.calls++;
    const text=p.stdout?.replace(/[\r\n]+$/,'')??'';
    const failed=!!p.error||p.status!==0;
    if(failed)g.toolFailures++;
    const valid=!failed&&/^[A-Za-z0-9]{6}$/.test(text);
    if(!failed&&!valid)g.malformed++;
    const match=valid&&text===answer;
    if(index===0&&match)g.firstFrameExact++;
    exact ||= match;
    // Invalid-length output and tool failures retain all six characters in
    // the denominator; position scoring avoids claiming isolated glyph OCR.
    let correct=0;if(valid)for(let i=0;i<6;i++)correct+=Number(text[i]===answer[i]);
    best=Math.min(best,failed?6:edit(answer,text));
    if(index===0){g.characterMatches+=correct;g.characters+=6;}
    raw.push({id:rec.ID,group:rec.Group,file,failed,valid,text});
  }
  g.questions++;g.exact+=Number(exact);
}
for(const g of Object.values(groups)) {
  g.exactRate=g.exact/g.questions;
  g.firstFrameExactRate=g.firstFrameExact/g.questions;
  g.positionCharacterRate=g.characterMatches/g.characters;
}
await writeFile(join(root,'ocr-predictions.json'),JSON.stringify(raw,null,2)+'\n',{mode:0o600});
const report={status:'MEASURED',engine:version.stdout.split('\n')[0],configuration:'eng / PSM 7 / raw / case-sensitive / best exact of frames 0,4,8',groups,human:'NOT_RUN',multimodalAI:'NOT_RUN',isolatedGlyphOCR:'NOT_RUN',preprocessingAttacks:'NOT_RUN'};
await writeFile(join(root,'ocr-results.json'),JSON.stringify(report,null,2)+'\n',{mode:0o600});
console.log(JSON.stringify(report,null,2));
