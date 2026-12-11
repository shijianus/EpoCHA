import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,mkdtemp,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';
assert.equal(process.platform,'linux','BLOCKED: Linux required');
const [api,app]=process.argv.slice(2);assert.notEqual(api,app);
const profile=await mkdtemp(join(tmpdir(),'epocha-r029-sdk-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
const until=async(label,fn)=>{for(let i=0;i<600;i++){const value=await fn();if(value)return value;await delay(50)}throw Error('Timed out: '+label)};
try{
 const settings=await until('browser port',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');let seq=0;const pending=new Map(),statuses=[];
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);if(m.method==='Network.responseReceived'){const u=new URL(m.params.response.url);if(u.pathname==='/api/challenge')statuses.push(m.params.response.status)}if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}});
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.text);return r.result.value};
 await call('Network.enable');await call('Page.enable');await call('Page.navigate',{url:app});
 await until('entry SDK',()=>evaluate('!!window.widget'));
 await evaluate('widget.open()');
 try { await until('entry response',()=>evaluate('widget.getResponse()')); }
 catch(error) { console.error(JSON.stringify({statuses,ui:await evaluate(`({state:document.querySelector('.epocha-entry')?.dataset.state,status:document.querySelector('.epocha-status')?.textContent,frame:document.querySelector('iframe')?.src})`)})); throw error; }
 const response=await evaluate('widget.getResponse()');
 const verify=async secret=>(await fetch(api+'/siteverify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({secret,response})})).json();
 assert.equal((await verify('wrong-secret')).success,false);assert.equal((await verify('test-secret')).success,true);assert.equal((await verify('test-secret')).success,false);
 await evaluate('widget.reset()');assert.equal(await evaluate('widget.getResponse()'),'');
 assert.ok(await evaluate(`(()=>{const before=document.querySelectorAll('.epocha-embed').length;for(const level of ['classic','easy','standard','enhanced'])for(const renderMode of ['negative','relief'])for(const method of ['mountTextRecognition','mountLetters','mountVeiledLetters']){let rejected=false;try{EpoCHA[method]('#slot',{siteKey:'test',level,renderMode})}catch(e){rejected=e instanceof TypeError}if(!rejected)return false}return document.querySelectorAll('.epocha-embed').length===before})()`),'invalid candidate/level rejected without DOM');
 for(const [kind,mode] of [['hold',''],['text-recognition','negative'],['text-recognition','relief']]){
  const start=statuses.length;
  await evaluate(`widget.destroy();window.widget=EpoCHA.mount${kind==='hold'?'Hold':'TextRecognition'}('#slot',{siteKey:'test',level:'${kind==='hold'?'easy':'hell'}',${kind==='hold'?'':`renderMode:${JSON.stringify(mode)}`}});widget.open()`);
  await until('real cross-origin challenge',()=>statuses.length>start);
  assert.equal(statuses.at(-1),200);
  await until('prepared dialog',()=>evaluate('!!document.querySelector("dialog[open]")'));
  assert.equal(await evaluate('document.querySelector("iframe").contentDocument'),null);
  const frameURL=await evaluate('document.querySelector("iframe").src');assert.equal(new URL(frameURL).searchParams.get('origin'),app);
  if(kind==='text-recognition')assert.equal(new URL(frameURL).searchParams.get('render_mode'),mode);
  await evaluate(`window.postMessage({channel:new URL(document.querySelector('iframe').src).searchParams.get('channel'),action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120,deadlineAt:Date.now()+5000},location.origin)`);
  await delay(100);assert.equal(await evaluate('widget.getResponse()'),'');
  await evaluate('widget.reset()');assert.equal(await evaluate('document.querySelectorAll("iframe").length'),0);
 }
 await evaluate('widget.destroy()');assert.equal(await evaluate('document.querySelectorAll(".epocha-embed").length'),0);
 console.log('PASS Linux cross-origin SDK: entry real siteverify + wrong secret/replay; hold and candidate real issuance/presentation; forged messages, reset/destroy, exact application Origin');
}finally{ws?.close();if(browser.exitCode===null)browser.kill();await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
