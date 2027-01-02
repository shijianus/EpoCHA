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
 const report={status:'PASS',platform:process.platform,browser:await call('Browser.getVersion'),...result};
 await writeFile(join(out,'pixels.json'),JSON.stringify(report,null,2));
 console.log(JSON.stringify({status:'PASS',frames:60,bytes:result.bytes,backend:result.backend}));
}finally{ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;await rm(profile,{recursive:true,force:true})}
