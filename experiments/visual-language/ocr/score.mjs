import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
import {join} from 'node:path';
assert.equal(process.platform,'linux','Linux required');
const [dataset,out]=process.argv.slice(2);
const manifest=JSON.parse(await readFile(join(dataset,'public/manifest.json'),'utf8'));
const truth=new Map(JSON.parse(await readFile(join(dataset,'private/ground-truth.json'),'utf8')).map(r=>[r.id,r.answer]));
const calls=new Map((await readFile(join(out,'calls.tsv'),'utf8')).trim().split('\n').map(line=>{const [name,psm,rc,ns]=line.split('\t');return [name+'/psm'+psm,{rc:Number(rc),ms:Number(ns)/1e6}]}));
const cumulative=(await readFile(join(out,'cumulative-cpu-times.txt'),'utf8').catch(()=>'' )).trim().split('\n');
const seconds=text=>[...text.matchAll(/(\d+)m([\d.]+)s/g)].reduce((sum,m)=>sum+Number(m[1])*60+Number(m[2]),0);
let previous=0;for(let i=0;i+2<cumulative.length;i+=3){const [name,psm]=cumulative[i].split(' ');const total=seconds(cumulative[i+2])*1000,call=calls.get(name+'/'+psm);if(call)call.cpu_ms=Math.max(0,total-previous);previous=total}
const resource={};for(const name of ['memory.peak','memory.max','cpu.stat'])resource[name]=await readFile(join(out,'cgroup-'+name+'.txt'),'utf8').then(s=>s.trim()).catch(()=>null);
const report={status:'MEASURED',engine:await readFile(join(out,'tool-fingerprint.txt'),'utf8'),configuration:'eng / OEM 1 / raw PNG / PSM 7 and PSM 13 separately / exact case / no parameter tuning on holdout',resources:resource,configurations:{},levels:{},limitations:['first frame only','one fixed engine and packaged English model','wall time includes tool startup; CPU includes timeout and child process overhead, shell clock resolution 10ms','PSM configurations reported separately, never unioned into a one-attempt success rate','no neural-model adaptation or multiframe evaluation']};
for(const psm of [7,13]){
 const groups={},levels={};
 const empty=()=>({n:0,exact:0,characters:0,tool_failures:0,malformed:0,wall_ms:[],cpu_ms:[]});
 for(const r of manifest){const file=r.image.split('/').at(-1),call=calls.get(file+'/psm'+psm);
  let text='';if(call)text=(await readFile(join(out,file+'.psm'+psm+'.txt'),'utf8').catch(()=>'' )).replace(/[\r\n]+$/,'');
  const failed=!call||call.rc!==0,valid=!failed&&/^[A-Za-z0-9]{6}$/.test(text),answer=truth.get(r.id);assert.ok(answer);
  for(const g of [groups[r.mode]??=empty(),levels[r.mode+'/'+r.level]??=empty()]){g.n++;g.tool_failures+=Number(failed);g.malformed+=Number(!failed&&!valid);g.exact+=Number(valid&&text===answer);if(valid)for(let i=0;i<6;i++)g.characters+=Number(text[i]===answer[i]);if(call)g.wall_ms.push(call.ms);if(call?.cpu_ms!==undefined)g.cpu_ms.push(call.cpu_ms)}
 }
 for(const g of [...Object.values(groups),...Object.values(levels)]){g.exact_rate=g.exact/g.n;g.position_character_rate=g.characters/(6*g.n);g.wall_ms.sort((a,b)=>a-b);g.cpu_ms.sort((a,b)=>a-b);g.wall_p95_ms=g.wall_ms[Math.max(0,Math.ceil(g.wall_ms.length*.95)-1)];g.cpu_p95_ms=g.cpu_ms[Math.max(0,Math.ceil(g.cpu_ms.length*.95)-1)]??null;delete g.wall_ms;delete g.cpu_ms}
 report.configurations['psm'+psm]=groups
 report.levels['psm'+psm]=levels
}
await writeFile(join(out,'ocr-summary.json'),JSON.stringify(report,null,2)+'\n',{mode:0o600});console.log(JSON.stringify(report,null,2));
