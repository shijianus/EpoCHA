import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
assert.equal(process.platform,'linux','BLOCKED: Linux evaluation required');
export function outcome(answer,text,failed=false){
 const valid=!failed&&/^[A-Za-z0-9]{6}$/.test(text);let matches=0,cases=0;
 if(valid)for(let i=0;i<6;i++){matches+=Number(answer[i]===text[i]);cases+=Number(answer[i]!==text[i]&&answer[i].toLowerCase()===text[i].toLowerCase())}
 let previous=Array.from({length:text.length+1},(_,i)=>i);
 for(let i=1;i<=answer.length;i++){const row=[i];for(let j=1;j<=text.length;j++)row[j]=Math.min(row[j-1]+1,previous[j]+1,previous[j-1]+Number(answer[i-1]!==text[j-1]));previous=row}
 return {exact:Number(valid&&answer===text),matches,cases,failed:Number(failed),malformed:Number(!failed&&!valid),edits:failed?6:previous.at(-1)};
}
export const wilson=(k,n)=>{const z=1.96,d=1+z*z/n,c=(k/n+z*z/(2*n))/d,r=z*Math.sqrt((k/n*(1-k/n)+z*z/(4*n))/n)/d;return [Math.max(0,c-r),Math.min(1,c+r)]};
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href){
 const [root,ocr,predictionsPath]=process.argv.slice(2);
 const manifest=JSON.parse(await readFile(join(root,'public/manifest.json'),'utf8'));
 const truth=new Map(JSON.parse(await readFile(join(root,'private/ground-truth.json'),'utf8')).map(r=>[r.id,r.answer]));
 const calls=new Map((await readFile(join(ocr,'calls.tsv'),'utf8')).trim().split('\n').map(line=>{const [name,psm,rc,ns]=line.split('\t');return [name+'/psm'+psm,{rc:+rc,ms:+ns/1e6}]}));
 const report={status:'MEASURED_LIMITED_BASELINES',renderer:'r030.2',samples:manifest.length,human:{status:'NOT_RUN',participants:0},modernModels:'BLOCKED: model/tool choice, resource limits and explicit download or external-service authorization required',configurations:{},limitations:['one fixed English Tesseract engine and one fixed template recognizer','no security certification','five visual profiles uncalibrated','multi-view uses all public frames with majority vote, ties earliest frame, no truth used for selection','independent random answers across modes; not paired causal estimates']};
 const empty=()=>({n:0,exact:0,character_matches:0,case_errors:0,tool_failures:0,malformed:0,edit_errors:0,wall_ms:[]});
 function add(g,o,ms){g.n++;g.exact+=o.exact;g.character_matches+=o.matches;g.case_errors+=o.cases;g.tool_failures+=o.failed;g.malformed+=o.malformed;g.edit_errors+=o.edits;if(Number.isFinite(ms))g.wall_ms.push(ms)}
 function finish(g){g.exact_rate=g.exact/g.n;g.exact_95ci=wilson(g.exact,g.n);g.character_error_rate=g.edit_errors/(g.n*6);g.wall_ms.sort((a,b)=>a-b);g.wall_p95_ms=g.wall_ms[Math.max(0,Math.ceil(.95*g.wall_ms.length)-1)]??null;delete g.wall_ms;return g}
 for(const psm of [7,13])for(const strategy of ['first','vote-all']){
  const groups={},levels={};
  for(const r of manifest){
   const images=strategy==='first'?[r.image]:r.frames;
   const readings=[];let ms=0;
   for(const path of images){const file=path.split('/').at(-1),c=calls.get(file+'/psm'+psm);ms+=c?.ms??0;const text=c?await readFile(join(ocr,file+'.psm'+psm+'.txt'),'utf8').then(x=>x.replace(/[\r\n]+$/,'')).catch(()=>''):'';readings.push({text,failed:!c||c.rc!==0})}
   const votes=new Map();for(const p of readings)if(!p.failed&&/^[A-Za-z0-9]{6}$/.test(p.text))votes.set(p.text,(votes.get(p.text)||0)+1);
   const selected=strategy==='first'?readings[0]:votes.size?{text:[...votes].sort((a,b)=>b[1]-a[1])[0][0],failed:false}:readings[0];
   const o=outcome(truth.get(r.id),selected.text,selected.failed);
   add(groups[r.mode]??=empty(),o,ms);add(levels[r.mode+'/'+r.level]??=empty(),o,ms);
  }
  report.configurations['psm'+psm+'-'+strategy]={groups:Object.fromEntries(Object.entries(groups).map(([k,g])=>[k,finish(g)])),levels:Object.fromEntries(Object.entries(levels).map(([k,g])=>[k,finish(g)]))};
 }
 const predictions=JSON.parse(await readFile(predictionsPath,'utf8'));const byImage=new Map(predictions.predictions.map(r=>[r.image,r]));const groups={},levels={};
 for(const r of manifest){const p=byImage.get(r.image),o=outcome(truth.get(r.id),p?.text??'',!p||!!p.error);add(groups[r.mode]??=empty(),o,p?.wall_ms);add(levels[r.mode+'/'+r.level]??=empty(),o,p?.wall_ms)}
 report.configurations['fixed-template-first']={groups:Object.fromEntries(Object.entries(groups).map(([k,g])=>[k,finish(g)])),levels:Object.fromEntries(Object.entries(levels).map(([k,g])=>[k,finish(g)]))};
 report.ocrCalls=calls.size;report.fingerprint=await readFile(join(ocr,'tool-fingerprint.txt'),'utf8');
 await writeFile(join(root,'public/ocr-summary.json'),JSON.stringify(report,null,2)+'\n');
 await writeFile(join(root,'public/machine-summary.json'),JSON.stringify(report.configurations['fixed-template-first'],null,2)+'\n');
 console.log(JSON.stringify(report,null,2));
}
