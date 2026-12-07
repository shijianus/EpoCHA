import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,mkdtemp,writeFile,mkdir,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';

assert.equal(process.platform,'linux','BLOCKED: Linux browser required');
const [base,out,privateLedger]=process.argv.slice(2);
assert.ok(base&&out);
await mkdir(out,{recursive:true});
const profile=await mkdtemp(join(tmpdir(),'epocha-r029-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
async function until(label,fn,ms=20000){const end=Date.now()+ms;do{const value=await fn();if(value)return value;await delay(60)}while(Date.now()<end);throw Error('Timed out: '+label)}
try {
 const settings=await until('browser port',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 let seq=0;const pending=new Map(),statuses=[],exceptions=[];
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);
  if(m.method==='Runtime.exceptionThrown')exceptions.push(m.params);
  if(m.method==='Network.responseReceived'){const u=new URL(m.params.response.url);if(u.origin===base&&u.pathname.startsWith('/api/'))statuses.push([u.pathname,m.params.response.status])}
  if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}
 });
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value};
 const lookup=s=>`document.querySelector('iframe')?.contentDocument?.querySelector(${JSON.stringify(s)})`;
 const exists=s=>evaluate('!!'+lookup(s));
 const pixels=()=>evaluate(lookup('#sample')+"?.toDataURL()");
 const shot=async name=>writeFile(join(out,name),Buffer.from((await call('Page.captureScreenshot',{format:'png'})).data,'base64'));
 const nav=async path=>{await call('Page.navigate',{url:base+path});await until(path,()=>evaluate('document.readyState==="complete"'))};
 const input=async text=>{await evaluate(lookup('#answer')+'.focus()');await call('Input.insertText',{text});await until('submit ready',()=>exists('#submit:enabled'));await evaluate(lookup('#submit')+'.click()')};
 const ledger=async()=>JSON.parse((await readFile(privateLedger,'utf8')).trim().split('\n').at(-1));
 await call('Page.enable');await call('Runtime.enable');await call('Network.enable');
 await call('Emulation.setDeviceMetricsOverride',{width:1280,height:800,deviceScaleFactor:1,mobile:false});
 await nav('/');assert.equal(await evaluate('document.querySelectorAll("article").length'),3);
 assert.ok(await evaluate('!!document.querySelector(\'a[href="/materials"]\')'));
 await shot('home.png');
 await nav('/materials');await until('archive materials',()=>evaluate('document.querySelectorAll(".question-card").length===12'));
 await nav('/play');await until('entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 await evaluate('document.querySelector(".epocha-entry").click()');
 await until('entry verified',()=>evaluate('document.querySelector(".epocha-entry").dataset.state==="verified"'));
 await evaluate('document.querySelector("#business-submit").click()');
 await until('entry business confirmation',()=>evaluate('document.querySelector("#business-status").textContent.includes("提交成功")'));
 await shot('entry-verified.png');
 await nav('/play/hold');await until('hold entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 await evaluate('document.querySelector(".epocha-entry").click()');
 await until('hold ready',()=>exists('#hold-button:enabled'));
 await evaluate(lookup('#hold-button')+'.focus()');
 await call('Input.dispatchKeyEvent',{type:'keyDown',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await delay(500);
 await call('Input.dispatchKeyEvent',{type:'keyUp',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await delay(400);
 await call('Input.dispatchKeyEvent',{type:'keyDown',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await until('hold verified',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"'));
 await call('Input.dispatchKeyEvent',{type:'keyUp',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await shot('hold-verified.png');
 await nav('/play/text-recognition');await until('text entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 assert.equal(await evaluate('document.querySelector("#render-mode").options.length'),7);
 assert.equal(await evaluate('document.querySelector("#preview-mode").options.length'),5);
 assert.ok(await evaluate('EpoCHA.mountLetters===EpoCHA.mountTextRecognition&&EpoCHA.mountVeiledLetters===EpoCHA.mountTextRecognition'));
 const matrix=[],seen=new Set();
 for(const mode of ['r027','negative','deconstructed','contour','fragmented','gestalt','texture']){
  for(const level of ['classic','easy','standard','enhanced','hell']){
   const width=level==='enhanced'?667:375,height=level==='enhanced'?320:667;
   await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
   await evaluate(`(()=>{const m=document.querySelector('#render-mode'),l=document.querySelector('#preview-mode');m.value=${JSON.stringify(mode)};l.value=${JSON.stringify(level)};m.dispatchEvent(new Event('change'));document.querySelector('.epocha-entry').click()})()`);
   await until('ready '+mode+'/'+level,()=>exists('#sample[data-ready]'));
   const before=await pixels();assert.ok(!seen.has(before),'repeated generated canvas');seen.add(before);
   assert.equal(await evaluate(lookup('#motion')+'.disabled'),mode!=='r027');
   assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth'));
   assert.ok(await evaluate(`(()=>{const d=document.querySelector('iframe').contentDocument;return d.documentElement.scrollWidth<=d.documentElement.clientWidth&&['#sample','#answer','#submit','#refresh'].every(s=>{const r=d.querySelector(s).getBoundingClientRect();return r.x>=0&&r.y>=0&&r.right<=d.documentElement.clientWidth+1&&r.bottom<=d.documentElement.clientHeight+1})})()`));
   if(level==='standard')await shot(mode+'-375.png');
   await evaluate(lookup('#refresh')+'.click()');
   await until('fresh image',async()=>await exists('#sample[data-ready]')&&(await pixels())!==before);
   if(privateLedger){const a=await ledger();await input(a.answer);await until('business accepted',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"'))}
   else {await input('AAAAA0');await until('wrong answer rejected and replaced',()=>evaluate('!!'+lookup('#sample[data-ready]')+'&&'+lookup('#feedback')+'.textContent.includes("已换一题")'));await evaluate('document.querySelector(".ec-dismiss").click()')}
   matrix.push({mode,level,viewport:[width,height],refresh:true,serverResult:privateLedger?'correct+business accepted':'wrong rejected'});
  }
 }
 // Same iframe controls: pause/resume and reduced motion preserve the answer.
 await evaluate(`document.querySelector('#render-mode').value='r027';document.querySelector('#preview-mode').value='classic';document.querySelector('#render-mode').dispatchEvent(new Event('change'));document.querySelector('.epocha-entry').click()`);
 await until('baseline motion',()=>exists('#sample[data-ready]'));
 const first=await pixels();await until('different animation frame',async()=>(await pixels())!==first);
 await evaluate(lookup('#motion')+'.click()');const paused=await pixels();await delay(440);assert.equal(await pixels(),paused);
 await evaluate(lookup('#motion')+'.click()');await until('resume',async()=>(await pixels())!==paused);
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});
 await delay(100);const still=await pixels();await delay(400);assert.equal(await pixels(),still);
 await input('AAAAA0');await until('wrong retry',()=>evaluate('!!'+lookup('#sample[data-ready]')+'&&'+lookup('#feedback')+'.textContent.includes("已换一题")'));
 if(!privateLedger){
  await evaluate('document.querySelector(".ec-dismiss").click()');
  await evaluate(`document.querySelector('#render-mode').value='negative';document.querySelector('#preview-mode').value='classic';document.querySelector('#render-mode').dispatchEvent(new Event('change'));document.querySelector('.epocha-entry').click()`);
  await until('public reading checkpoint',()=>exists('#sample[data-ready]'));
  await writeFile(join(out,'public-prompt.png'),Buffer.from((await pixels()).split(',')[1],'base64'));
  console.log('PUBLIC_READING_CHECKPOINT='+join(out,'public-prompt.png'));
  const answer=await until('public reading input',()=>readFile(join(out,'public-answer.in'),'utf8').catch(()=>false),180000);
  await input(answer.trim());await until('public business accepted',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"'));
  await shot('public-verified.png');
 }
 assert.ok(statuses.some(([p,s])=>p==='/api/redeem'&&s===400));
 assert.ok(statuses.some(([p,s])=>p==='/api/redeem'&&s===200));
 assert.ok(statuses.some(([p,s])=>p==='/api/demo/verify'&&s===200));
 assert.equal(exceptions.length,0);
 await writeFile(join(out,'result.json'),JSON.stringify({status:'PASS',platform:process.platform,base,browser:await call('Browser.getVersion'),matrix,entry:true,hold:true,materials:true,aliases:true,motion:true,wrongAnswer:true,networkStatuses:statuses,privateFixture:!!privateLedger,humanTrials:'NOT_RUN',realMobile:'NOT_RUN'},null,2)+'\n');
 console.log('PASS Linux browser: three original questions, archive, 35 render/level combinations, refresh, real redeem/business verification, motion');
}finally{ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
