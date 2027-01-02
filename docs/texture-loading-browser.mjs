import '../linux-only.mjs';
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,writeFile,mkdtemp,mkdir,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';

const [base,out,mode='normal']=process.argv.slice(2);
const baseline=process.argv.includes('--baseline');
assert.equal(new URL(base).protocol,'https:');
assert.ok(['normal','slow','delayed','failure','cancel'].includes(mode));
await mkdir(out,{recursive:true});
const profile=await mkdtemp(join(tmpdir(),'epocha-loading-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--enable-unsafe-swiftshader',
 '--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
const report={platform:process.platform,mode,status:'FAIL',exceptions:[],requests:[]};
const pending=new Map();let seq=0;
async function until(label,fn,ms=30000){const end=Date.now()+ms;do{const value=await fn();if(value)return value;await delay(80)}while(Date.now()<end);throw Error('Timed out: '+label)}
function call(method,params={}){return new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))})}
async function evaluate(expression){const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value}
const doc='document.querySelector("iframe")?.contentDocument';
const el=s=>`${doc}?.querySelector(${JSON.stringify(s)})`;
let delayedActivation,activationRequest;
try {
 const settings=await until('browser',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);
  if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}
  if(m.method==='Runtime.exceptionThrown')report.exceptions.push(m.params.exceptionDetails.text);
  if(m.method==='Network.responseReceived'&&m.params.response.url.startsWith(base+'/api/challenge')){
   report.requests.push({path:new URL(m.params.response.url).pathname,status:m.params.response.status});
   if(m.params.response.url.endsWith('/activate'))activationRequest=m.params.requestId;
  }
  if(m.method==='Fetch.requestPaused'){
   const p=m.params;
   if(mode==='failure')void call('Fetch.fulfillRequest',{requestId:p.requestId,responseCode:503,responseHeaders:[{name:'Content-Type',value:'application/json'}],body:Buffer.from('{"error":"unavailable"}').toString('base64')});
   else {delayedActivation=delay(mode==='delayed'?26000:2000).then(()=>call('Fetch.continueRequest',{requestId:p.requestId})).catch(()=>{})}
  }
 });
 await call('Page.enable');await call('Runtime.enable');await call('Network.enable',{maxTotalBufferSize:15000000,maxResourceBufferSize:8000000});
 report.browser=await call('Browser.getVersion');
 await call('Emulation.setDeviceMetricsOverride',{width:375,height:667,deviceScaleFactor:1,mobile:false});
 await call('Page.navigate',{url:base+'/play/text-recognition?level=hell&render_mode=texture'});
 await until('entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 if(['delayed','failure','cancel'].includes(mode))await call('Fetch.enable',{patterns:[{urlPattern:base+'/api/challenge',requestStage:'Response'}]});
 if(mode==='slow')await call('Network.emulateNetworkConditions',{offline:false,latency:120,downloadThroughput:100*1024,uploadThroughput:100*1024});
 const started=Date.now();
 await evaluate('document.querySelector(".epocha-entry").click()');
 if(baseline){
  await delay(22000);
  report.after22Seconds=await evaluate('({dialog:!!document.querySelector("dialog[open]"),frame:!!document.querySelector("iframe"),status:document.querySelector(".epocha-status")?.textContent})');
  assert.equal(report.after22Seconds.frame,true,JSON.stringify(report.after22Seconds));
 }
 await until('visible loading dialog',()=>evaluate('!!document.querySelector("dialog[open]")'),4000);
 report.loadingDialogMs=Date.now()-started;
 const loadingShot=await call('Page.captureScreenshot',{format:'png'});
 await writeFile(join(out,mode+'-loading.png'),Buffer.from(loadingShot.data,'base64'));
 if(mode==='cancel'){
  await call('Input.dispatchKeyEvent',{type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await call('Input.dispatchKeyEvent',{type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await until('cancelled',()=>evaluate('!document.querySelector("iframe")'));
  await delayedActivation;await delay(500);
  assert.equal(await evaluate('!!document.querySelector("dialog[open]")'),false);
  assert.equal(report.requests.filter(r=>r.path.endsWith('/activate')).length,0);
  report.cancel='PASS';
 }else if(mode==='failure'){
  await until('visible loading error',()=>evaluate(`${el('#feedback')}?.textContent.includes('暂时无法')`));
  assert.equal(await evaluate('!!document.querySelector("dialog[open]")'),true);
  assert.equal(await evaluate(`${el('#refresh')}?.disabled`),false);
  assert.equal(await evaluate('document.body.textContent.includes("Couldn\'t confirm")'),false);
  await call('Fetch.disable');
  await evaluate(el('#refresh')+'.click()');
  await until('retry ready',()=>evaluate(el('#sample')+'?.dataset.ready'),60000);
  report.retry='PASS';
 }else {
  await until('ready after loading',()=>evaluate(el('#sample')+'?.dataset.ready'),85000);
  report.readyMs=Date.now()-started;
  const activated=await call('Network.getResponseBody',{requestId:activationRequest});
  const q=JSON.parse(activated.base64Encoded?Buffer.from(activated.body,'base64').toString():activated.body);
  report.remainingSeconds=q.expires-Date.now()/1000;
  assert.ok(report.remainingSeconds>=22,'loading consumed answer TTL');
  assert.equal(await evaluate(el('#answer')+'?.disabled'),false);
  assert.equal(await evaluate('!!document.querySelector("dialog[open]")'),true);
  if(mode==='delayed')assert.ok(report.readyMs>=26000);
  assert.equal(report.requests.filter(r=>r.path.endsWith('/activate')&&r.status===200).length,1);
 }
 assert.deepEqual(report.exceptions,[]);
 const shot=await call('Page.captureScreenshot',{format:'png'});await writeFile(join(out,mode+'.png'),Buffer.from(shot.data,'base64'));
 report.status='PASS';console.log(JSON.stringify(report));
}catch(error){report.error=error.message;console.error(error);process.exitCode=1}
finally{
 await writeFile(join(out,mode+'.json'),JSON.stringify(report,null,2)+'\n');
 ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;
 await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150});
}
