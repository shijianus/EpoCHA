import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,mkdtemp,writeFile,mkdir,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';
assert.equal(process.platform,'linux','BLOCKED: Linux browser required');
const [base,out]=process.argv.slice(2);assert.ok(base&&out);
await mkdir(out,{recursive:true});const profile=await mkdtemp(join(tmpdir(),'epocha-visual-language-'));
const chromium=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(chromium,'exit');let ws;
const until=async(fn)=>{for(let i=0;i<200;i++){const r=await fn();if(r)return r;await delay(60)}throw Error('browser wait timed out')};
try{
 const settings=await until(()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');let seq=0;const pending=new Map(),exceptions=[];
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);if(m.method==='Runtime.exceptionThrown')exceptions.push(m.params);if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}});
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.text);return r.result.value};
 await call('Page.enable');await call('Runtime.enable');await call('Page.navigate',{url:base});
 await until(()=>evaluate('document.querySelectorAll(".card").length===24'));
 const results=[];const modes=['negative','deconstructed','contour','fragmented','gestalt','texture','r027'];
 for(const [width,height] of [[1440,1000],[375,812],[320,667],[667,320]]){
  await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:width<600});
  for(const mode of modes){
   await evaluate(`document.querySelector('[data-mode="${mode}"]').click()`);
   for(const level of ['classic','easy','standard','enhanced','hell']){
    await evaluate(`document.querySelector('#level').value=${JSON.stringify(level)};document.querySelector('#level').dispatchEvent(new Event('change'))`);
    await until(()=>evaluate('Promise.all([...document.querySelectorAll(".card img")].map(i=>i.decode())).then(()=>true)'));
    const r=await evaluate(`(()=>{const images=[...document.querySelectorAll('.card img')];return {width:innerWidth,height:innerHeight,scroll:document.documentElement.scrollWidth,count:images.length,images:images.map(i=>{const r=i.getBoundingClientRect(),s=getComputedStyle(i);return {natural:[i.naturalWidth,i.naturalHeight],display:[r.width,r.height],filter:s.filter}})}})()`);
    assert.equal(r.width,width);assert.ok(r.scroll<=width,'horizontal overflow');assert.equal(r.count,24);
    for(const im of r.images){assert.deepEqual(im.natural,[264,96]);assert.equal(im.display[0],264);assert.equal(im.display[1],96);assert.equal(im.filter,'none')}
    results.push({mode,level,viewport:[width,height],sample_count:r.count,display:r.images[0].display,overflow:false});
    if(level==='standard'&&height!==320){
     await evaluate('window.scrollTo(0,0)');await delay(50);
     let shot=await call('Page.captureScreenshot',{format:'png'});await writeFile(join(out,`${mode}-${width}.png`),Buffer.from(shot.data,'base64'));
     const rect=await evaluate(`(()=>{const r=document.querySelector('.card img').getBoundingClientRect();return {x:r.x+scrollX,y:r.y+scrollY,width:r.width,height:r.height,scale:1}})()`);
     shot=await call('Page.captureScreenshot',{format:'png',captureBeyondViewport:true,clip:rect});await writeFile(join(out,`${mode}-${width}-actual.png`),Buffer.from(shot.data,'base64'));
    }
   }
  }
 }
 await call('Emulation.setDeviceMetricsOverride',{width:375,height:812,deviceScaleFactor:1,mobile:true});
 await evaluate(`document.querySelector('[data-mode="contour"]').click();document.querySelector('#paired').click()`);
 await until(()=>evaluate('document.querySelectorAll(".card img").length===48'));
 assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth'));
 await call('Page.navigate',{url:new URL('results.html',base).href});
 await until(()=>evaluate('document.querySelectorAll("#results tr").length===8'));
 await until(()=>evaluate('document.querySelectorAll("#ocr-results tr").length===8'));
 assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth'));
 await writeFile(join(out,'results-375.png'),Buffer.from((await call('Page.captureScreenshot',{format:'png'})).data,'base64'));
 await call('Page.navigate',{url:new URL('blind.html',base).href});
 await until(()=>evaluate('!!document.querySelector("#begin")'));
 await evaluate(`document.querySelector('#consent').click()`);await until(()=>evaluate('!document.querySelector("#begin").disabled'));
 await evaluate(`document.querySelector('#begin').click()`);await until(()=>evaluate(`document.querySelector('#trial-image').complete&&document.querySelector('#answer')===document.activeElement`));
 const blind=await evaluate(`({noModeUI:!document.querySelector('#modes')&&!document.querySelector('#level'),noAnswerInDOM:!document.body.innerHTML.includes('ground-truth'),case:document.querySelector('#answer').getAttribute('autocapitalize'),count:document.querySelector('#progress').textContent,src:document.querySelector('#trial-image').getAttribute('src'),manifestKeys:Object.keys(sessions[0][0]),display:(()=>{const r=document.querySelector('#trial-image').getBoundingClientRect();return [r.width,r.height]})(),noOverflow:document.documentElement.scrollWidth<=innerWidth})`);
 assert.ok(blind.noModeUI&&blind.noAnswerInDOM&&blind.noOverflow);assert.equal(blind.case,'off');assert.match(blind.src,/^blind-images\/[a-f0-9-]+\.png$/);assert.deepEqual(blind.manifestKeys.sort(),['id','image']);assert.deepEqual(blind.display,[264,96]);
 await writeFile(join(out,'blind-375.png'),Buffer.from((await call('Page.captureScreenshot',{format:'png'})).data,'base64'));
 // No responses are recorded or exported. This is UI verification only.
 const forbidden=await evaluate(`Promise.all(['/private/ground-truth.json','/ground-truth.json','/../private/ground-truth.json','/predictions.json','/private/blind-mapping.json','/blind-mapping.json'].map(async p=>[p,(await fetch(p)).status]))`);
 for(const [,status] of forbidden)assert.equal(status,404);
 assert.equal(exceptions.length,0);
 const version=await call('Browser.getVersion');
 await writeFile(join(out,'result.json'),JSON.stringify({status:'PASS',base,platform:process.platform,browser:version,checks:results,paired_narrow:true,blind_ui_only:blind,private_paths:forbidden,human_trials_recorded:0,real_mobile:'NOT_RUN',sdk_integration:'NOT_RUN: offline visual lab, production unchanged'},null,2)+'\n');
 console.log(`PASS ${results.length} mode/level/viewport combinations; 24 PNGs decoded each; blind UI only, zero human records`);
}finally{ws?.close();chromium.kill('SIGTERM');await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
