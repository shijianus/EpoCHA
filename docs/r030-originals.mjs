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
 const stability=[],transitions=[];
 const stable=async(requireModal=false)=>{
  await until('loaded, decoded, opaque modal',()=>evaluate(`(async()=>{
   if(document.readyState!=='complete')return false;
   await document.fonts.ready;
   for(const entry of document.querySelectorAll('.epocha-entry[data-state="verified"]'))
    if(entry.getAnimations({subtree:true}).some(a=>a.playState==='running'&&Number.isFinite(a.effect.getComputedTiming().endTime)))return false;
   const modal=document.querySelector('dialog[open]');if(!modal)return ${!requireModal};
   const d=modal.querySelector('iframe')?.contentDocument;
   if(!d||d.readyState!=='complete')return false;await d.fonts.ready;
   if([...d.images].some(i=>!i.complete||!i.naturalWidth))return false;
   if(Number(getComputedStyle(modal).opacity)<.999||modal.getAnimations().some(a=>a.playState==='running'))return false;
   let previous='';for(let i=0;i<4;i++){await new Promise(requestAnimationFrame);const r=JSON.stringify([modal,...d.querySelectorAll('#sample,#answer,#submit,#refresh')].map(e=>{const b=e.getBoundingClientRect();return [b.x,b.y,b.width,b.height]}));if(i&&r!==previous)return false;previous=r}
   return true;
  })()`));
  stability.push(await evaluate(`(()=>{const m=document.querySelector('dialog[open]');return {opacity:m?Number(getComputedStyle(m).opacity):null,animations:m?m.getAnimations().map(a=>a.playState):[],ready:document.readyState}})()`));
 };
 const shot=async name=>{await stable(await evaluate('!!document.querySelector(".ec-question-dialog iframe")'));await writeFile(join(out,name),Buffer.from((await call('Page.captureScreenshot',{format:'png'})).data,'base64'))};
 const nav=async path=>{const previous=await evaluate('performance.timeOrigin');await call('Page.navigate',{url:base+path});await until(path,()=>evaluate('document.readyState==="complete"&&performance.timeOrigin!=='+previous))};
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
 await until('hold verified',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"')).catch(async error=>{await shot('hold-failed.png');console.log(await evaluate(`({host:document.querySelector('#result')?.textContent,entry:document.querySelector('.epocha-entry')?.dataset.state,frame:document.querySelector('iframe')?.contentDocument?.body.textContent})`));console.log(statuses);throw error});
 await call('Input.dispatchKeyEvent',{type:'keyUp',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await shot('hold-verified.png');
 console.log('PASS Linux original questions and completed finite success animations');
}finally{ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
