import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
import {join} from 'node:path';
assert.equal(process.platform,'linux','Linux evaluation required');
const [root,predictionFile,...humanFiles]=process.argv.slice(2);
const manifest=JSON.parse(await readFile(join(root,'public/manifest.json'),'utf8'));
const truth=JSON.parse(await readFile(join(root,'private/ground-truth.json'),'utf8'));
const truthByID=new Map(truth.map(r=>[r.id,r.answer]));
const {engine,configuration,predictions}=JSON.parse(await readFile(predictionFile,'utf8'));
assert.equal(new Set(predictions.map(p=>p.image)).size,predictions.length,'duplicate predictions');
assert.equal(new Set(manifest.map(p=>p.image)).size,manifest.length,'duplicate manifest');
const byImage=new Map(predictions.map(r=>[r.image,r]));
assert.equal(predictions.length,manifest.length,'missing prediction rows');
const wilson=(k,n)=>{const z=1.96,d=1+z*z/n,c=(k/n+z*z/(2*n))/d,r=z*Math.sqrt((k/n*(1-k/n)+z*z/(4*n))/n)/d;return [Math.max(0,c-r),Math.min(1,c+r)]};
const quantile=(a,q)=>[...a].sort((a,b)=>a-b)[Math.max(0,Math.ceil(q*a.length)-1)];
const groups={},levels={},errors=[];
function accumulate(g,rec,p){
 const answer=truthByID.get(rec.id);assert.match(answer,/^[A-Za-z0-9]{6}$/);
 const failed=Boolean(p.error),valid=!failed&&/^[A-Za-z0-9]{6}$/.test(p.text),exact=valid&&p.text===answer;
 g.n++;g.exact+=Number(exact);g.tool_failures+=Number(failed);g.malformed+=Number(!failed&&!valid);
 if(valid)for(let i=0;i<6;i++)g.character_matches+=Number(answer[i]===p.text[i]);
 g.wall.push(p.wall_ms);g.cpu.push(p.cpu_ms);return exact;
}
const empty=()=>({n:0,exact:0,character_matches:0,tool_failures:0,malformed:0,wall:[],cpu:[]});
for(const rec of manifest){
 const p=byImage.get(rec.image);assert.ok(p,'prediction absent');
 const exact=accumulate(groups[rec.mode]??=empty(),rec,p);accumulate(levels[rec.mode+'/'+rec.level]??=empty(),rec,p);
 if(!exact&&rec.mode!=='control'&&errors.filter(e=>e.mode===rec.mode).length<4)errors.push({image:rec.image,mode:rec.mode,level:rec.level,kind:'machine baseline recognition error; not a human failure label'});
}
function finish(g){const {wall,cpu,...rest}=g;return {...rest,exact_rate:g.exact/g.n,exact_rate_95ci:wilson(g.exact,g.n),position_character_rate:g.character_matches/(6*g.n),wall_median_ms:quantile(wall,.5),wall_p95_ms:quantile(wall,.95),cpu_p95_ms:quantile(cpu,.95)}}
const human=[];
const aliases=JSON.parse(await readFile(join(root,'private/blind-mapping.json'),'utf8').catch(e=>{if(e.code==='ENOENT')return '[]';throw e}));
const blindByImage=new Map(aliases.map(r=>[r.image,r]));
for(const file of humanFiles){
 const h=JSON.parse(await readFile(file,'utf8'));assert.equal(h.agent_generated,false,'agent responses cannot count as human');assert.ok(h.participant);
 const seen=new Set();let correct=0,skips=0,hidden=0;const times=[],byMode={};
 for(const r of h.responses){const rec=blindByImage.get(r.image)||manifest.find(m=>m.image===r.image);assert.ok(rec);assert.ok(!seen.has(r.image));seen.add(r.image);assert.ok(Number.isFinite(r.duration_ms)&&r.duration_ms>=0);const exact=!r.skipped&&r.answer===(rec.answer??truthByID.get(rec.id));correct+=Number(exact);skips+=Number(r.skipped);times.push(r.duration_ms);hidden+=r.hidden_ms||0;const g=byMode[rec.mode]??={n:0,correct:0,skips:0,times:[]};g.n++;g.correct+=Number(exact);g.skips+=Number(r.skipped);g.times.push(r.duration_ms)}
 for(const g of Object.values(byMode)){g.exact_rate=g.correct/g.n;g.skip_rate=g.skips/g.n;g.median_ms=quantile(g.times,.5);delete g.times}
 human.push({participant:h.participant,n:h.responses.length,correct,first_attempt_exact_rate:correct/h.responses.length,skip_rate:skips/h.responses.length,refreshes:0,refresh_policy:'no per-trial refresh; reload abandons session and cannot be measured',median_ms:quantile(times,.5),hidden_ms:hidden,completed:h.completed,self_reported_no_preview:h.self_reported_no_preview??false,by_mode:byMode});
}
const ocr=await readFile(join(root,'public/ocr-summary.json'),'utf8').then(JSON.parse).catch(e=>{if(e.code==='ENOENT')return null;throw e});
const report={status:'MEASURED_LIMITED_BASELINE',engine,configuration,total:manifest.length,control_adequacy:groups.control?.exact/groups.control?.n>=.90?'PASS for this narrow clean-font control only':'FAIL: weak recognizer; no security inference',groups:Object.fromEntries(Object.entries(groups).map(([k,v])=>[k,finish(v)])),levels:Object.fromEntries(Object.entries(levels).map(([k,v])=>[k,finish(v)])),human:human.length?{status:'PILOT_ONLY',participants:human}:{status:'NOT_RUN',participants:0,reason:'No human response files supplied'},general_ocr:ocr?{status:'MEASURED',report:'ocr-summary.json'}:{status:'BLOCKED',reason:'No completed OCR report for this dataset'},multimodal_ai:'NOT_RUN',machine_error_examples:errors,limitations:['white-box fixed-template baseline, no neural OCR','uniform six-window prior, no true glyph coordinates or private masks','R027 first frame only; candidate designs static','120 paired questions per mode, 24 per level; no security certification','selected font and renderer are shared public knowledge; template source is independent from renderer','difficulty order is not human calibrated']};
await writeFile(join(root,'public/machine-summary.json'),JSON.stringify(report,null,2)+'\n',{mode:0o600});
console.log(JSON.stringify(report,null,2));
