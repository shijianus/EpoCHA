import assert from 'node:assert/strict';import {readFile,writeFile,mkdir,copyFile} from 'node:fs/promises';import {randomUUID,randomInt} from 'node:crypto';import {join} from 'node:path';
assert.equal(process.platform,'linux','BLOCKED: Linux required');
const [root,source]=process.argv.slice(2),pub=join(root,'public');
const rows=JSON.parse(await readFile(join(pub,'manifest.json'),'utf8')).filter(r=>r.mode!=='control');
await mkdir(join(pub,'blind-images'));
const mapping=[],buckets=new Map();for(const r of rows){const id=randomUUID(),image='blind-images/'+id+'.png';await copyFile(join(pub,r.image),join(pub,image));mapping.push({...r,blind_image:image});const key=r.mode+'/'+r.level;if(!buckets.has(key))buckets.set(key,[]);buckets.get(key).push({id,image})}
const sessions=Array.from({length:12},(_,i)=>{const values=[...buckets.values()].map(b=>b[i%b.length]);for(let j=values.length-1;j>0;j--){const k=randomInt(j+1);[values[k],values[j]]=[values[j],values[k]]}return values});
await writeFile(join(pub,'blind-manifest.json'),JSON.stringify({sessions})+'\n',{mode:0o600,flag:'wx'});
await writeFile(join(root,'private/blind-mapping.json'),JSON.stringify(mapping)+'\n',{mode:0o600,flag:'wx'});
for(const [from,to] of [['r030-research.html','index.html'],['r030-research.js','research.js'],['r030-research.css','style.css'],['r030-blind.html','blind.html'],['r030-blind.js','blind.js']])await copyFile(join(source,'web',from),join(pub,to));
console.log('Prepared independent anonymous 20-trial sessions; no human responses created.');
