import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,writeFile,mkdtemp,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';
assert.equal(process.platform,'linux');
const [base,out]=process.argv.slice(2);
const profile=await mkdtemp(join(tmpdir(),'epocha-text-library-'));
const child=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(child,'exit');
let ws;
async function until(label,fn) {const end=Date.now()+20000;do {const result=await fn();if(result)return result;await delay(70)}while(Date.now()<end);throw Error('Timeout: '+label)}
try {
 const data=await until('port',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const targets=await fetch('http://127.0.0.1:'+data.split('\n')[0]+'/json/list').then(x=>x.json());
 ws=new WebSocket(targets.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 let id=0;const pending=new Map();
 ws.addEventListener('message',({data})=>{const r=JSON.parse(data);const p=pending.get(r.id);if(p){pending.delete(r.id);if(r.error)p.reject(Error(r.error.message));else p.resolve(r.result)}});
 const call=(method,params={})=>new Promise((resolve,reject)=>{const n=++id;pending.set(n,{resolve,reject});ws.send(JSON.stringify({id:n,method,params}))});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.text);return r.result.value};
 await call('Page.enable');
 for(const [name,width,height] of [['desktop',1280,900],['mobile',375,667]]) {
  await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
  await call('Page.navigate',{url:base+'/'});
  await until('three cards',()=>evaluate("document.querySelectorAll('article a.card').length===3"));
  assert.deepEqual(await evaluate("Array.from(document.querySelectorAll('article h2'),e=>e.textContent)"),['点选确认','变速长按','文本识别']);
  assert.equal(await evaluate('document.documentElement.scrollWidth<=innerWidth'),true);
  const shot=await call('Page.captureScreenshot',{format:'png',captureBeyondViewport:true});
  await writeFile(join(out,'library-'+name+'.png'),Buffer.from(shot.data,'base64'));
 }
 await evaluate("document.querySelector('a[href=\"/play/text-recognition\"]').scrollIntoView({block:'center'})");
 const p=await evaluate("(()=>{const r=document.querySelector('a[href=\"/play/text-recognition\"]').getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}})()");
 await call('Input.dispatchMouseEvent',{type:'mousePressed',button:'left',clickCount:1,...p});await call('Input.dispatchMouseEvent',{type:'mouseReleased',button:'left',clickCount:1,...p});
 await until('canonical entry',()=>evaluate("location.pathname==='/play/text-recognition'&&!!document.querySelector('.epocha-entry')"));
 assert.equal(await evaluate('document.title'),'文本识别 · EpoCHA');
 assert.equal(await evaluate("document.querySelectorAll('#preview-mode option').length"),5);
 const shot=await call('Page.captureScreenshot',{format:'png'});await writeFile(join(out,'text-entry-mobile.png'),Buffer.from(shot.data,'base64'));
 await writeFile(join(out,'library-result.json'),JSON.stringify({platform:process.platform,url:base,userAgent:await evaluate('navigator.userAgent'),cards:['点选确认','变速长按','文本识别'],viewports:[[1280,900],[375,667]],trustedPointerNavigation:true,completedAt:new Date().toISOString()},null,2)+'\n');
 console.log('PASS Linux Chromium: exactly one text card, neutral name, desktop/mobile layout and real pointer navigation to canonical entry');
} finally {
 ws?.close();if(child.exitCode===null)child.kill();await exited;await rm(profile,{recursive:true,force:true,maxRetries:5,retryDelay:200});
}
