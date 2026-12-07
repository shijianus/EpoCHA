import assert from 'node:assert/strict';
import {randomInt,randomUUID} from 'node:crypto';
import {readFile,writeFile,mkdir,copyFile} from 'node:fs/promises';
import {join} from 'node:path';
assert.equal(process.platform,'linux','Linux required');
const root=process.argv[2];assert.ok(root);
const manifest=JSON.parse(await readFile(join(root,'public/manifest.json'),'utf8'));
const truth=new Map(JSON.parse(await readFile(join(root,'private/ground-truth.json'),'utf8')).map(r=>[r.id,r.answer]));
// One blind batch per immutable dataset. Refuse accidental remapping after
// participants may have started; a rerun needs a new evidence directory.
await mkdir(join(root,'public/blind-images'));
const aliases=[],buckets=new Map();
for(const r of manifest){if(r.mode==='control')continue;const id=randomUUID(),image='blind-images/'+id+'.png';await copyFile(join(root,'public',r.image),join(root,'public',image));const row={id,image,source:r.image,source_id:r.id,mode:r.mode,level:r.level,answer:truth.get(r.id)};aliases.push(row);const key=r.mode+'/'+r.level;if(!buckets.has(key))buckets.set(key,[]);buckets.get(key).push(row)}
const sessions=[];
const offsets=new Map();
for(const level of ['classic','easy','standard','enhanced','hell']){
 const available=Array.from({length:24},(_,i)=>i);
 for(const key of buckets.keys())if(key.endsWith('/'+level)){const pick=randomInt(available.length);offsets.set(key,available.splice(pick,1)[0])}
}
for(let i=0;i<24;i++){
 const rows=[...buckets.entries()].map(([key,bucket])=>bucket[(i+offsets.get(key))%bucket.length]);
 assert.equal(new Set(rows.map(r=>r.source_id)).size,35,'same answer presented in more than one visual system');
 for(let j=rows.length-1;j>0;j--){const k=randomInt(j+1);[rows[j],rows[k]]=[rows[k],rows[j]]}
 sessions.push(rows.map(({id,image})=>({id,image})))
}
// The blind client receives only opaque identifiers and images. Mapping to
// systems, levels and exact answers is kept outside the HTTP root.
await writeFile(join(root,'public/blind-manifest.json'),JSON.stringify({sessions})+'\n',{mode:0o600,flag:'wx'});
await writeFile(join(root,'private/blind-mapping.json'),JSON.stringify(aliases,null,2)+'\n',{mode:0o600,flag:'wx'});
console.log(`Prepared ${aliases.length} anonymous images and ${sessions.length} balanced sessions`);
