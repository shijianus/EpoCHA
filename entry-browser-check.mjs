import {mkdtemp,readFile,writeFile} from 'node:fs/promises';
import {randomBytes,createHmac} from 'node:crypto';
import {createServer} from 'node:http';
import {spawn} from 'node:child_process';
import {strict as assert} from 'node:assert';

const root=new URL('../',import.meta.url);
const out=await mkdtemp(new URL('evidence/inline-entry-',root).pathname);
const executable=process.env.ENTRY_EXECUTABLE||(await readFile(new URL('service.executable',root),'utf8')).trim();
const api='http://127.0.0.1:18510',app='http://127.0.0.1:18511';
const secret=randomBytes(32).toString('base64url'),master=randomBytes(32);
const key=createHmac('sha256',master).update('epocha-api-v1/secret').digest();
await writeFile(out+'/config.json',JSON.stringify({master:master.toString('base64url'),base:api,demo_site:'qa',sites:[{site_key:'qa',secret_digest:createHmac('sha256',key).update(secret).digest('base64url'),origins:[app],types:['entry'],levels:['easy']}]}),{mode:0o600});
const fixture=createServer((req,res)=>{
  if(req.url==='/init.js'){
    res.setHeader('Content-Type','text/javascript');
    res.end(`window.saved='';window.successes=0;window.expired=0;window.receivedAt=0;window.completedAt=0;addEventListener('message',e=>{if(e.origin==='${api}'&&e.data?.action==='success')receivedAt=performance.now()});window.opts={siteKey:'qa',onSuccess(r){saved=r;successes++;completedAt=performance.now()},onExpire(){saved='';expired++}};window.widget=EpoCHA.mount('#slot',opts);`);
  }else{
    res.setHeader('Content-Type','text/html');
    res.end(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><script src="${api}/widget.js" defer></script><script src="/init.js" defer></script><body style="margin:0;padding:22px 17px"><div id="slot"></div></body></html>`);
  }
});
await new Promise((resolve,reject)=>{fixture.once('error',reject);fixture.listen(18511,'127.0.0.1',resolve)});
const child=spawn(executable,['-listen','127.0.0.1:18510','-config',out+'/config.json','-db',out+'/qa.db'],{stdio:['ignore','ignore','pipe']});
let childLog='',ws,top,serial=0;child.stderr.on('data',c=>childLog+=c);const pending=new Map(),results=[],errors=[];
function cmd(method,params={}){return new Promise((resolve,reject)=>{const id=++serial;const timer=setTimeout(()=>{pending.delete(id);reject(Error(method+' timeout'))},15000);pending.set(id,{resolve,reject,timer});ws.send(JSON.stringify({id,method,params}))})}
async function evaluate(expression,context=top){const r=await cmd('script.evaluate',{expression,target:{context},awaitPromise:true});if(r.type==='exception')throw Error(r.exceptionDetails.text);return r.result?.value}
async function until(expression,ms=15000){const end=Date.now()+ms;while(Date.now()<end){if(await evaluate(expression))return;await new Promise(r=>setTimeout(r,50))}throw Error('condition: '+expression)}
async function check(name,expression){assert.equal(await evaluate(expression),true,name);results.push(name)}
async function click(selector='.epocha-entry'){const p=JSON.parse(await evaluate(`JSON.stringify((()=>{const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect();return{x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})())`));await cmd('input.performActions',{context:top,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:[{type:'pointerMove',x:p.x,y:p.y},{type:'pointerDown',button:0},{type:'pointerUp',button:0}]}]})}
async function keypress(value){await cmd('input.performActions',{context:top,actions:[{type:'key',id:'keyboard',actions:[{type:'keyDown',value},{type:'keyUp',value}]}]})}
async function screenshot(name){const r=await cmd('browsingContext.captureScreenshot',{context:top,origin:'viewport'});await writeFile(out+'/'+name+'.png',Buffer.from(r.data,'base64'))}
async function fresh(){await cmd('browsingContext.navigate',{context:top,url:app,wait:'complete'});await until('!!window.widget')}
try{
  let ready=false;for(let i=0;i<100;i++){if(child.exitCode!==null)throw Error('isolated service failed');try{if((await fetch(api+'/healthz')).ok){ready=true;break}}catch{}await new Promise(r=>setTimeout(r,100))}assert(ready,'isolated service ready');
  ws=new WebSocket('ws://127.0.0.1:9223/session');await new Promise((resolve,reject)=>{ws.addEventListener('open',resolve,{once:true});ws.addEventListener('error',reject,{once:true})});
  ws.addEventListener('message',event=>{const p=JSON.parse(event.data);if(p.method==='log.entryAdded'&&p.params.level==='error')errors.push(p.params.text);const t=pending.get(p.id);if(t){pending.delete(p.id);clearTimeout(t.timer);p.type==='error'?t.reject(Error(p.error+': '+p.message)):t.resolve(p.result)}});
  const session=await cmd('session.new',{capabilities:{alwaysMatch:{}}});({context:top}=await cmd('browsingContext.create',{type:'tab'}));
  await cmd('session.subscribe',{events:['log.entryAdded'],contexts:[top]});
  if(process.env.ENTRY_REDUCED==='1'){
    await fresh();await check('native reduced motion preference active',"matchMedia('(prefers-reduced-motion: reduce)').matches");
    await evaluate('window.startedAt=performance.now();widget.open()');await check('reduced motion loader does not rotate',"document.querySelector('.epocha-spinner').getAnimations({subtree:true}).length===0&&getComputedStyle(document.querySelector('.epocha-spinner-cover')).opacity==='0'");
    await until('successes===1');await check('reduced motion has complete static check',"getComputedStyle(document.querySelector('.epocha-tick path')).strokeDashoffset==='0px'&&document.querySelector('.epocha-tick path').getAnimations().length===0");
    await check('reduced motion does not impose presentation wait',"completedAt>=receivedAt&&completedAt-receivedAt<150");
    const response=await evaluate('saved');const r=await (await fetch(api+'/siteverify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({secret,response})})).json();assert.equal(r.success,true);results.push('reduced motion still requires real siteverify');
    await screenshot('reduced-motion-success');
  }else{
  // Keep the real challenge pending while sampling motion against measurements from the reference.
  const spinnerLatency=await cmd('script.addPreloadScript',{functionDeclaration:"()=>{const original=window.fetch;window.fetch=async(...args)=>{if(String(args[0])==='/api/challenge')await new Promise(r=>setTimeout(r,10000));return original(...args)}}"});
  await cmd('browsingContext.setViewport',{context:top,viewport:{width:375,height:300},devicePixelRatio:1});await fresh();await click();
  await check('spinner has independently moving arc and cover',"!!document.querySelector('.epocha-spinner-arc .epocha-spinner-cover')");
  const phaseSamples=[];
  for(const [ms,angle,coverAngle,opacity] of [[0,0,45,1],[125,67.5,67.5,.875],[250,135,90,.75],[375,190,112.5,.625],[500,245,135,.5],[625,301.875,157.5,.375],[750,358.75,180,.25],[1000,472.5,225,0],[1500,700,135,.5],[1875,810,67.5,.875]]){
    const phase=JSON.parse(await evaluate(`JSON.stringify((()=>{const e=document.querySelector('.epocha-spinner');for(const a of e.getAnimations({subtree:true})){a.pause();a.currentTime=${ms}}const r=getComputedStyle(document.querySelector('.epocha-spinner-arc')),c=getComputedStyle(document.querySelector('.epocha-spinner-cover'));return {ms:${ms},ring:r.transform,cover:c.transform,opacity:Number(c.opacity),width:r.width,border:r.borderTopWidth,scale:getComputedStyle(e).scale}})())`));
    const expectedMatrix=degrees=>[Math.cos(degrees*Math.PI/180),Math.sin(degrees*Math.PI/180),-Math.sin(degrees*Math.PI/180),Math.cos(degrees*Math.PI/180)];
    for(const [value,degrees] of [[phase.ring,angle],[phase.cover,coverAngle]]){const actual=value.match(/matrix\(([^)]+)\)/)?.[1].split(',').map(Number);assert(actual,'phase transform must exist');expectedMatrix(degrees).forEach((v,i)=>assert(Math.abs(v-actual[i])<.002,`reference angle at ${ms}ms`))}
    assert(Math.abs(phase.opacity-opacity)<.002,`reference opacity at ${ms}ms`);assert.equal(phase.width,'36px');assert.equal(phase.border,'6px');assert.equal(phase.scale,'0.75');phaseSamples.push(phase);results.push(`spinner matches reference phase ${ms}ms`);await screenshot('spinner-'+ms+'ms');
  }
  await writeFile(out+'/spinner-phases.json',JSON.stringify(phaseSamples,null,2));
  await evaluate('widget.reset();widget.open()');await check('retry restarts arc and cover phase',"document.querySelector('.epocha-spinner').getAnimations({subtree:true}).every(a=>a.currentTime<150)");await evaluate('widget.reset()');await cmd('script.removePreloadScript',{script:spinnerLatency.script});
  // Only the test driver adds latency, so the screenshot can observe a genuine pending API request.
  const latency=await cmd('script.addPreloadScript',{functionDeclaration:"()=>{const original=window.fetch;window.fetch=async(...args)=>{if(String(args[0])==='/api/challenge')await new Promise(r=>setTimeout(r,1400));return original(...args)}}"});
  for(const width of [1280,375,320]){
    await cmd('browsingContext.setViewport',{context:top,viewport:{width,height:width===1280?700:667},devicePixelRatio:1});await fresh();
    await check(width+' measured reference geometry',"(()=>{const r=document.querySelector('.epocha-entry').getBoundingClientRect();return r.width===Math.min(315,innerWidth-34)&&r.height===76})()");
    await check(width+' reference internal alignment',"(()=>{const b=document.querySelector('.epocha-entry').getBoundingClientRect(),c=document.querySelector('.epocha-checkbox').getBoundingClientRect(),t=document.querySelector('.epocha-entry-label').getBoundingClientRect(),logo=document.querySelector('.epocha-brand svg').getBoundingClientRect();return c.width===27&&c.height===27&&Math.abs(c.left-b.left-15)<1&&Math.abs(t.left-b.left-55)<1&&logo.width===48&&Math.abs(logo.height-44.4)<.1&&getComputedStyle(document.querySelector('.epocha-entry-label')).fontSize==='16px'})()");
    await check(width+' current brand fits entry',"(()=>{const b=document.querySelector('.epocha-brand'),s=b.querySelector('svg'),r=s.getBoundingClientRect(),v=s.viewBox.baseVal;return v.width===80&&v.height===74&&Math.abs(r.width/r.height-80/74)<.01&&r.left>=b.getBoundingClientRect().left-.5&&r.right<=b.getBoundingClientRect().right+.5&&r.bottom<=b.getBoundingClientRect().bottom+.5})()");
    await check(width+' reference label and surface',"document.querySelector('.epocha-entry-label').textContent===\"I'm not a robot\"&&getComputedStyle(document.querySelector('.epocha-entry')).backgroundColor==='rgb(249, 249, 249)'");
    await check(width+' no popup or choices',"!document.querySelector('dialog,select,.choice')");
    await check(width+' no overflow',"document.documentElement.scrollWidth<=innerWidth");
    await screenshot(width+'-idle');await click();
    await check(width+' inline busy',"document.querySelector('.epocha-entry').getAttribute('aria-busy')==='true'&&document.querySelector('.epocha-entry').dataset.state==='loading'");
    await check(width+' hidden nonfocusable transport',"(()=>{const f=document.querySelector('iframe');return f.hidden&&f.tabIndex===-1&&f.getBoundingClientRect().width===0})()");
    await evaluate('window.firstFrame=document.querySelector("iframe");widget.open();widget.open()');
    await check(width+' duplicate starts ignored',"document.querySelector('iframe')===firstFrame&&document.querySelectorAll('iframe').length===1");
    await screenshot(width+'-loading');
    await new Promise(r=>setTimeout(r,850));await check(width+' animation cannot bypass pending API',"successes===0&&widget.getResponse()===''&&document.querySelector('.epocha-entry').dataset.state==='loading'");
    await until('successes===1');await check(width+' success without popup',"!document.querySelector('iframe,dialog')&&document.querySelector('.epocha-entry').dataset.state==='verified'&&widget.getResponse()===saved");
    await check(width+' fixed label after success',"document.querySelector('.epocha-entry-label').textContent===\"I'm not a robot\"");
    await check(width+' check draws progressively',"(()=>{const p=document.querySelector('.epocha-tick path');return p&&p.getAnimations().some(a=>a.effect.getTiming().duration===400)})()");
    if(width===1280){
      await evaluate("window.checkAnimation=document.querySelector('.epocha-tick path').getAnimations()[0];checkAnimation.pause()");
      for(const ms of [0,120,280,400]){await evaluate(`checkAnimation.currentTime=${ms}`);await screenshot('check-'+ms+'ms')}
      await evaluate('checkAnimation.play()');
    }
    await new Promise(r=>setTimeout(r,450));await screenshot(width+'-success');
    const response=await evaluate('saved');const verify=async s=>(await fetch(api+'/siteverify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({secret:s,response})})).json();
    assert.equal((await verify('incorrect')).success,false);assert.equal((await verify(secret)).success,true);assert.equal((await verify(secret)).success,false);results.push(width+' real siteverify, wrong secret nonconsumption and replay');
  }
  await fresh();await evaluate("document.querySelector('.epocha-entry').focus()");await keypress(' ');await until('successes===1');results.push('Space keyboard completion');
  await evaluate('widget.reset()');await check('reset clears token',"widget.getResponse()===''&&document.querySelector('.epocha-entry').dataset.state==='idle'");await keypress('\uE007');await until('successes===2');results.push('Enter keyboard completion');
  await evaluate('window.realNow=Date.now;Date.now=()=>realNow()+130000;window.expiryResult=widget.getResponse();Date.now=realNow');await check('expired response cannot be returned',"expiryResult===''&&saved===''&&document.querySelector('.epocha-entry').dataset.state==='expired'");
  await fresh();await click();await evaluate(`(()=>{const f=document.querySelector('iframe');window.oldWindow=f.contentWindow;window.oldChannel=new URL(f.src).searchParams.get('channel');window.postMessage({channel:oldChannel,action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120},location.origin);const ev=new MessageEvent('message',{origin:'https://wrong.example',data:{channel:oldChannel,action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120}});Object.defineProperty(ev,'source',{value:f.contentWindow});window.dispatchEvent(ev)})()`);
  await check('wrong source and origin rejected',"widget.getResponse()===''&&successes===0");
  await evaluate('widget.reset();widget.open()');await evaluate(`(()=>{const ev=new MessageEvent('message',{origin:${JSON.stringify(api)},data:{channel:oldChannel,action:'success',response:'stale',expires:Math.floor(Date.now()/1000)+120}});Object.defineProperty(ev,'source',{value:oldWindow});window.dispatchEvent(ev)})()`);await check('old frame message rejected',"widget.getResponse()===''&&successes===0");await until('successes===1');
  await fresh();await evaluate("opts.siteKey='missing';widget.open()");await until("document.querySelector('.epocha-entry').dataset.state==='error'");await check('API error stays inline',"!document.querySelector('dialog,iframe')&&widget.getResponse()===''&&successes===0");await screenshot('error');
  await evaluate("opts.siteKey='qa'");await click();await until('successes===1');results.push('retry uses real API successfully');
  await fresh();await click();await evaluate('widget.destroy()');await new Promise(r=>setTimeout(r,1800));await check('destroy cancels pending work',"!document.querySelector('.epocha-embed,iframe,dialog')&&successes===0&&widget.getResponse()===''");
  const external=(await fetch(api+'/api/challenge',{method:'POST',headers:{Origin:api,'Content-Type':'application/json'},body:JSON.stringify({site_key:'qa',origin:'https://unregistered.example',type:'entry',level:'easy',mode:'visual'})}));assert.equal(external.status,400);results.push('unregistered origin rejected');
  await cmd('script.removePreloadScript',{script:latency.script});
  await fresh();await evaluate('window.startedAt=performance.now();widget.open()');await until('receivedAt>0');await check('fast API waits for reference loading cadence',"receivedAt-startedAt<700&&successes===0&&widget.getResponse()===''&&document.querySelector('.epocha-entry').dataset.state==='loading'");await until('successes===1');await check('success requires API and minimum presentation time',"completedAt>=receivedAt&&completedAt-startedAt>=790");
  for(const action of ['reset','destroy']){await fresh();await evaluate('widget.open()');await until('receivedAt>0');await evaluate(`widget.${action}()`);await new Promise(r=>setTimeout(r,950));await check(action+' cancels pending successful presentation',"successes===0&&widget.getResponse()===''")}
  await fresh();await evaluate('widget.open()');await until('receivedAt>0');await evaluate('window.realNow=Date.now;Date.now=()=>realNow()+130000');await until("document.querySelector('.epocha-entry').dataset.state==='expired'");await evaluate('Date.now=realNow');await check('pending response rechecks expiry before success',"successes===0&&widget.getResponse()===''");
  if(process.env.PREVIEW_URL){
    await cmd('browsingContext.navigate',{context:top,url:process.env.PREVIEW_URL+'/materials',wait:'complete'});await until("document.querySelectorAll('.question-card').length===13");await check('archive preserves materials and uses real entry SDK',"!!document.querySelector('#bank-entry .epocha-entry')&&document.querySelectorAll('.card-bottom a').length===1");
    await cmd('browsingContext.setViewport',{context:top,viewport:{width:375,height:667},devicePixelRatio:1});
    await cmd('browsingContext.navigate',{context:top,url:process.env.PREVIEW_URL+'/play',wait:'complete'});await until("!!document.querySelector('.epocha-entry')");await check('public play no selectors',"!document.querySelector('select,dialog')");await screenshot('public-idle');await click();await new Promise(r=>setTimeout(r,200));await screenshot('public-loading');await until("document.querySelector('.epocha-entry').dataset.state==='verified'");await new Promise(r=>setTimeout(r,450));await screenshot('public-success');await click('#business-submit');await until("document.getElementById('business-status').textContent.startsWith('提交成功')");results.push('public HTTPS play and business verification');
  }
  }
  assert.equal(errors.length,0,'browser console errors');
  await writeFile(out+'/results.json',JSON.stringify({status:'PASS',checks:results.length,results,errors,browser:session.capabilities.browserName,version:session.capabilities.browserVersion,scope:'First inline entry, Linux Firefox, real server and cross-origin SDK',not_run:['screen reader hardware','physical phone','human resistance evaluation']},null,2));
  console.log(JSON.stringify({status:'PASS',checks:results.length,evidence:out}));
}catch(error){await writeFile(out+'/failure.json',JSON.stringify({error:String(error),results,errors},null,2));console.error('Evidence: '+out);throw error}
finally{
  if(ws?.readyState===WebSocket.OPEN){try{if(top)await cmd('browsingContext.close',{context:top});await cmd('session.end')}finally{ws.close()}}
  if(child.exitCode===null){child.kill('SIGTERM');await new Promise(r=>child.once('exit',r))}await new Promise(r=>fixture.close(r));await writeFile(out+'/service.log',childLog);
}
import './linux-only.mjs';
