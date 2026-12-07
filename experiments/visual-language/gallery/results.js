"use strict";
const names={r027:'R027 基准',negative:'正负空间',deconstructed:'解构字形',contour:'轮廓字形',fragmented:'分段字形',gestalt:'视觉补全',texture:'纹理字形',control:'清晰对照'};
const percent=n=>(100*n).toFixed(1)+'%';
fetch('machine-summary.json').then(r=>{if(!r.ok)throw Error('report');return r.json()}).then(r=>{
 document.querySelector('#configuration').textContent=r.engine+' · '+r.configuration;
 for(const [mode,g] of Object.entries(r.groups)){const tr=document.createElement('tr');for(const value of [names[mode],g.exact+' / '+g.n,percent(g.exact_rate),g.exact_rate_95ci.map(percent).join(' – '),percent(g.position_character_rate),g.cpu_p95_ms.toFixed(2)+' ms']){const td=document.createElement('td');td.textContent=value;tr.append(td)}document.querySelector('#results').append(tr)}
 for(const rec of r.machine_error_examples){const card=document.createElement('article');card.className='card';const im=document.createElement('img');im.src=rec.image;im.alt=names[rec.mode]+'机器识别错误样本';const p=document.createElement('p');p.textContent=names[rec.mode]+' / '+rec.level;card.append(im,p);document.querySelector('#errors').append(card)}
}).catch(()=>{document.querySelector('#configuration').textContent='评估报告加载失败。'});
fetch('ocr-summary.json').then(r=>{if(!r.ok)throw Error('OCR report');return r.json()}).then(r=>{
 for(const mode of Object.keys(r.configurations.psm7)){const a=r.configurations.psm7[mode],b=r.configurations.psm13[mode],tr=document.createElement('tr');for(const value of [names[mode],`${a.exact}/${a.n} (${percent(a.exact_rate)})`,`${b.exact}/${b.n} (${percent(b.exact_rate)})`,percent(a.position_character_rate)+' / '+percent(b.position_character_rate),'约 '+Math.max(a.cpu_p95_ms,b.cpu_p95_ms).toFixed(0)+' ms']){const td=document.createElement('td');td.textContent=value;tr.append(td)}document.querySelector('#ocr-results').append(tr)}
 const peak=Number(r.resources['memory.peak'])/1048576;document.querySelector('#ocr-resource').textContent=`1,728 次调用，识别阶段断网，1 CPU / 512MiB 限额。实测峰值内存 ${peak.toFixed(1)} MiB；总用时 110 秒。CPU 数据含进程启动与计时工装开销，分辨率约 10ms。`
}).catch(()=>{document.querySelector('#ocr-resource').textContent='OCR 报告加载失败。'});
