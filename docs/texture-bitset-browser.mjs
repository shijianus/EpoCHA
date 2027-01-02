import '../linux-only.mjs';
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {once} from 'node:events';
import {readFile,mkdtemp,writeFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';
const [base,out]=process.argv.slice(2),profile=await mkdtemp(join(tmpdir(),'texture-bitset-browser-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit'),pending=new Map();let ws,seq=0;
async function until(fn){const end=Date.now()+30000;do{const v=await fn();if(v)return v;await delay(50)}while(Date.now()<end);throw Error('timeout')}
function call(method,params={}){return new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))})}
async function evaluate(expression){const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value}
try {
 const active=await until(()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+active.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}});
 await call('Page.enable');await call('Page.navigate',{url:base+'/fixture'});await until(()=>evaluate('globalThis.fixtureReady'));
 const result=await evaluate(`(async()=>{
  const raw=new Uint8Array(await (await fetch('/bits')).arrayBuffer());const q=texturePlayback.decode(raw);
  const canvas=document.querySelector('canvas'),p=texturePlayback.mount(canvas,q.texture_bits,60),ctx=canvas.getContext('2d');
  const hashes=[];
  for(let frame=0;frame<60;frame++){
   p.paint(frame*1000/30+.001,false);
   const digest=new Uint8Array(await crypto.subtle.digest('SHA-256',ctx.getImageData(0,0,264,96).data));
   hashes.push([...digest].map(b=>b.toString(16).padStart(2,'0')).join(''));
  }
  p.paint(2000,false);const loop=ctx.getImageData(0,0,264,96).data;
  const loopHash=[...new Uint8Array(await crypto.subtle.digest('SHA-256',loop))].map(b=>b.toString(16).padStart(2,'0')).join('');
  p.paint(2034,true);const hidden=ctx.getImageData(0,0,264,96).data.every(v=>v===0);
  p.dispose();p.dispose();p.paint(0,false);const disposed=ctx.getImageData(0,0,264,96).data.every(v=>v===0);
  return {hashes,loopHash,hidden,disposed,bytes:raw.length,backend:p.backend};
 })()`);
 const expected=await fetch(base+'/hashes').then(r=>r.json());
 assert.deepEqual(result.hashes,expected);assert.equal(result.loopHash,expected[0]);assert.equal(result.hidden,true);assert.equal(result.disposed,true);
  await call('Network.enable');await call('Network.setCacheDisabled',{cacheDisabled:true});
 await call('Page.navigate',{url:base+'/play/text-recognition?level=hell&render_mode=texture'});
 await until(()=>evaluate('!!document.querySelector(".epocha-entry")'));
 await call('Fetch.enable',{patterns:[{urlPattern:base+'/api/challenge',requestStage:'Response'}]});
 let pauses=0,pauseMode="delay";
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);if(m.method==='Fetch.requestPaused'){
  pauses++;
  if(pauseMode==='failure')void call('Fetch.fulfillRequest',{requestId:m.params.requestId,responseCode:503,responseHeaders:[{name:'Content-Type',value:'application/json'}],body:Buffer.from('{"error":"unavailable"}').toString('base64')}).catch(()=>{});
  else void delay(2000).then(()=>call('Fetch.continueRequest',{requestId:m.params.requestId})).catch(()=>{});
 }});
 const start=Date.now();await evaluate('document.querySelector(".epocha-entry").click()');
 const frame='document.querySelector("iframe")?.contentDocument';
 await until(()=>evaluate(`!!${frame}?.querySelector('#instruction')`));
 await evaluate(`(()=>{const d=${frame},w=d.defaultView;w.loadingLabels=[];const record=()=>w.loadingLabels.push([d.querySelector('#instruction').textContent,d.querySelector('#motion').textContent]);record();new w.MutationObserver(record).observe(d,{childList:true,subtree:true,characterData:true})})()`);
 const loading=await evaluate(`({instruction:${frame}.querySelector('#instruction').textContent,motion:${frame}.querySelector('#motion').textContent})`);
 assert.equal(loading.instruction,'从左到右输入六位大写字母或数字（不区分大小写）。');assert.notEqual(loading.motion,'动画速度');
 await until(()=>evaluate(`${frame}?.querySelector('#sample')?.dataset.ready`));
 const readyMs=Date.now()-start;
 const labels=await evaluate(`document.querySelector('iframe').contentWindow.loadingLabels`);
 assert.ok(labels.length>0);assert.ok(labels.every(([i,m])=>i==='从左到右输入六位大写字母或数字（不区分大小写）。'&&m!=='动画速度'),JSON.stringify(labels));
 await evaluate(`${frame}.querySelector('#motion').click()`);
 assert.equal(await evaluate(`(()=>{const c=${frame}.querySelector('#sample');return c.getContext('2d').getImageData(0,0,c.width,c.height).data.every(v=>v===0)})()`),true);
 await evaluate(`${frame}.querySelector('#motion').click()`);
 await call('Fetch.disable');
 await delay(2100);const refreshStart=Date.now();await evaluate(`${frame}.querySelector('#refresh').click()`);
 await until(()=>evaluate(`${frame}?.querySelector('#sample')?.dataset.ready`));
 const refreshReadyMs=Date.now()-refreshStart;
 const network=await evaluate(`(()=>{const entries=${frame}.defaultView.performance.getEntriesByType('resource').filter(e=>new URL(e.name).pathname==='/api/challenge');const e=entries.at(-1);return {encodedBodySize:e.encodedBodySize,decodedBodySize:e.decodedBodySize,transferSize:e.transferSize,durationMs:e.duration}})()`);
 assert.ok(network.encodedBodySize>0&&network.encodedBodySize<=90000);assert.ok(network.decodedBodySize<=90000);
 await delay(2100);pauseMode='failure';
 await call('Fetch.enable',{patterns:[{urlPattern:base+'/api/challenge',requestStage:'Response'}]});
 await evaluate(`${frame}.querySelector('#refresh').click()`);
 await until(()=>evaluate(`${frame}?.querySelector('#feedback')?.textContent.includes('暂时无法')`));
 assert.equal(await evaluate(`${frame}.querySelector('#refresh').disabled`),false);
 await call('Fetch.disable');await evaluate(`${frame}.querySelector('#refresh').click()`);
 await until(()=>evaluate(`${frame}?.querySelector('#sample')?.dataset.ready`));
 const afterLabels=await evaluate(`document.querySelector('iframe').contentWindow.loadingLabels`);
 assert.ok(afterLabels.every(([i,m])=>i==='从左到右输入六位大写字母或数字（不区分大小写）。'&&m!=='动画速度'));
 assert.equal(pauses,2);
 const shot=await call('Page.captureScreenshot',{format:'png'});await writeFile(join(out,'texture.png'),Buffer.from(shot.data,'base64'));
 const ui={status:'PASS',failureRetry:'PASS',loading,labelsObserved:afterLabels.length,injectedResponseDelayMs:2000,readyMs,refreshReadyMs,network};
 await writeFile(join(out,'loading-ui.json'),JSON.stringify(ui,null,2));
 const report={status:'PASS',ui,platform:process.platform,browser:await call('Browser.getVersion'),...result};
 await writeFile(join(out,'pixels.json'),JSON.stringify(report,null,2));
 console.log(JSON.stringify({status:'PASS',frames:60,bytes:result.bytes,backend:result.backend}));
}finally{ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
