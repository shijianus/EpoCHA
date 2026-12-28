import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,mkdtemp,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';
assert.equal(process.platform,'linux','BLOCKED: Linux required');
const [api,app]=process.argv.slice(2);
assert.ok(api && app && api!==app,'Supply the distinct API and app origins from TestR029CrossOriginSDK');
const profile=await mkdtemp(join(tmpdir(),'epocha-r029-sdk-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
const until=async(label,fn)=>{for(let i=0;i<600;i++){const value=await fn();if(value)return value;await delay(50)}throw Error('Timed out: '+label)};
try{
 const settings=await until('browser port',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 let seq=0;const pending=new Map(),statuses=[],requests=[];
 ws.addEventListener('message',({data})=>{
  const m=JSON.parse(data);
  if(m.method==='Network.requestWillBeSent' && m.params.request.url===api+'/api/challenge'){
   const body=JSON.parse(m.params.request.postData);
   requests.push({level:body.level,mode:body.render_mode,plural:'render_modes' in body,replace:!!body.replace_challenge});
  }
  if(m.method==='Network.responseReceived' && m.params.response.url===api+'/api/challenge')statuses.push(m.params.response.status);
  if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}
 });
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
 const evaluate=async (expression,contextId)=>{
  const r=await call('Runtime.evaluate',{expression,contextId,returnByValue:true,awaitPromise:true});
  if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);
  return r.result.value;
 };
 await call('Network.enable',{maxPostDataSize:8192});await call('Page.enable');await call('Runtime.enable');await call('Page.navigate',{url:app});
 await until('entry SDK',()=>evaluate('!!window.widget'));
 await evaluate('widget.open()');
 try { await until('entry response',()=>evaluate('widget.getResponse()')); }
 catch(error) { console.error(JSON.stringify({statuses,ui:await evaluate(`({state:document.querySelector('.epocha-entry')?.dataset.state,status:document.querySelector('.epocha-status')?.textContent})`)})); throw error; }
 const response=await evaluate('widget.getResponse()');
 const verify=async secret=>(await fetch(api+'/siteverify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({secret,response})})).json();
 assert.equal((await verify('wrong-secret')).success,false);assert.equal((await verify('test-secret')).success,true);assert.equal((await verify('test-secret')).success,false);
 await evaluate('widget.reset()');assert.equal(await evaluate('widget.getResponse()'),'');
 assert.ok(await evaluate(`(()=>{
  const before=document.querySelectorAll('.epocha-embed').length;
  const invalid=[{renderMode:'r027'},{renderModes:['relief','r027']},{renderModes:[]},{renderModes:'relief'},
   {renderModes:['']},{renderModes:[null]},{renderModes:['relief'],renderMode:'adaptive'}].map(o=>({level:'hell',...o}));
  for(const level of ['classic','easy','standard','enhanced']){
   for(const renderMode of ['negative','relief','adaptive-negative','flashlight'])invalid.push({level,renderMode});
   invalid.push({level,renderModes:['adaptive-negative','relief']});
  }
  for(const options of invalid)for(const method of ['mountTextRecognition','mountLetters','mountVeiledLetters','mount']){
   let rejected=false;
   try{EpoCHA[method]('#slot',{siteKey:'test',type:'text-recognition',...options})}catch(e){rejected=e instanceof TypeError}
   if(!rejected)return false;
  }
  return document.querySelectorAll('.epocha-embed').length===before;
 })()`),'invalid selections rejected synchronously without creating DOM');

 const issue=async (action,level,mode,replace=false)=>{
  const start=statuses.length;
  await action();
  await until('real cross-origin challenge',()=>statuses.length>start);
  assert.equal(statuses.length,start+1);
  assert.equal(statuses[start],200);
  assert.equal(requests.length,statuses.length);
  assert.deepEqual(requests[start],{level,mode,plural:false,replace});
 };
 for(const [method,level,options,expected] of [
  ['mountHold','easy',{},[]],
  ['mountTextRecognition','hell',{},[]],
  ['mountTextRecognition','hell',{renderMode:'negative'},['negative']],
  ['mountTextRecognition','hell',{renderMode:'relief'},['relief']],
  ['mountTextRecognition','hell',{renderModes:['flashlight','relief']},['flashlight','relief']],
  ['mount','hell',{renderModes:['adaptive-negative','adaptive','relief']},['adaptive-negative','adaptive','relief']],
  ['mountLetters','standard',{},[]],
  ['mountVeiledLetters','classic',{renderMode:'r027'},['r027']],
  ['mountTextRecognition','hell',{renderModes:['relief']},['relief']]
 ]){
  const hold=method==='mountHold';
  const config={siteKey:'test',type:hold?'hold':'text-recognition',level,...options};
  const first=hold?undefined:expected[0]??(level==='hell'?undefined:'r027');
  await issue(()=>evaluate(`(()=>{
   widget.destroy();const options=${JSON.stringify(config)};
   window.widget=EpoCHA[${JSON.stringify(method)}]('#slot',options);
   if(options.renderModes)options.renderModes[0]='r027';
   widget.open();
  })()`),level,first);
  await until('prepared dialog',()=>evaluate('!!document.querySelector("dialog[open]")'));
  assert.equal(await evaluate('document.querySelectorAll("iframe").length'),1);
  assert.equal(await evaluate('document.querySelector("iframe").contentDocument'),null);
  const frameURL=new URL(await evaluate('document.querySelector("iframe").src'));
  assert.equal(frameURL.origin,api);assert.equal(frameURL.searchParams.get('origin'),app);
  assert.equal(frameURL.searchParams.get('level'),level);
  assert.deepEqual(frameURL.searchParams.getAll('render_mode'),expected);
  const geometry=()=>evaluate(`(() => {
   const r=document.querySelector('dialog[open]').getBoundingClientRect(),v=visualViewport;
   return [r.width,r.height,r.x-v.offsetLeft,r.y-v.offsetTop,v.width,v.height];
  })()`);
  const initial=await geometry();
  const [w,h,x,y,vw,vh]=initial;
  assert.ok(w>0 && h>0 && w*h*3<=vw*vh && Math.abs(x+w/2-vw/2)<1 && Math.abs(y+h/2-vh/2)<1,`centered frame: ${initial}`);
  if(!hold){
   // The parent remains cross-origin. Chromium drives controls in the child document itself.
   const {frameTree}=await call('Page.getFrameTree');
   const child=frameTree.childFrames.find(({frame})=>frame.url===frameURL.href);
   assert.ok(child,'missing cross-origin text frame');
   const {executionContextId}=await call('Page.createIsolatedWorld',{frameId:child.frame.id,worldName:'epocha-sdk-test'});
   const inFrame=expression=>evaluate(expression,executionContextId);
   const ready=async mode=>{
    await until('decoded '+mode,()=>inFrame('!!document.querySelector("#sample[data-ready]")'));
    assert.equal(await inFrame('document.querySelector("#sample").dataset.renderMode'),mode);
    assert.equal(await inFrame('document.querySelector("#motion").disabled'),!['adaptive','r027'].includes(mode));
    if(expected.includes('flashlight')){
     const active=mode==='flashlight';
     await until('dialog theme '+mode,()=>evaluate(`document.querySelector('dialog[open]').classList.contains('ec-flashlight-dialog')===${active}`));
     assert.deepEqual(await geometry(),initial,'switching modes must not move or resize the dialog');
     await until('canvas restored '+mode,()=>inFrame(`(() => {
      const c=document.querySelector('#sample');
      return document.querySelector('#motion').hidden===${active} &&
        (${active} ? c.width>264 && c.height>96 && c.tabIndex===0 : c.width===264 && c.height===96 && !c.hasAttribute('tabindex'));
     })()`));
    }
   };
   await ready(first??'adaptive-negative');
   if(expected.length>1){
    for(const mode of [...expected.slice(1),first]){
     await issue(()=>inFrame('document.querySelector("#refresh").click()'),level,mode,true);
     await ready(mode);
    }
    assert.equal(await evaluate('document.querySelector("iframe").src'),frameURL.href);
   }
  }
  await evaluate(`window.postMessage({channel:new URL(document.querySelector('iframe').src).searchParams.get('channel'),action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120,deadlineAt:Date.now()+5000},location.origin)`);
  await delay(100);assert.equal(await evaluate('widget.getResponse()'),'');
  await evaluate('widget.reset()');assert.equal(await evaluate('document.querySelectorAll("iframe").length'),0);
 }
 await evaluate('widget.destroy()');assert.equal(await evaluate('document.querySelectorAll(".epocha-embed").length'),0);
 console.log('PASS Linux cross-origin SDK: entry real siteverify + wrong secret/replay; hold, single/multiple text modes, refresh rotation and level changes; invalid options, forged messages, reset/destroy, exact application Origin');
}finally{ws?.close();if(browser.exitCode===null)browser.kill();await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
