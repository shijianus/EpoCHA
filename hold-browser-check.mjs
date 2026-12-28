import {mkdtemp,readFile,writeFile} from 'node:fs/promises';
import {randomBytes,createHmac} from 'node:crypto';
import {createServer} from 'node:http';
import {spawn} from 'node:child_process';
import {strict as assert} from 'node:assert';

const root=new URL('../',import.meta.url);
const out=await mkdtemp(new URL('evidence/hold-',root).pathname);
const executable=process.env.ENTRY_EXECUTABLE||(await readFile(new URL('service.executable',root),'utf8')).trim();
const api='http://127.0.0.1:18510',app='http://127.0.0.1:18511';
const master=randomBytes(32);
const secret=createHmac('sha256',createHmac('sha256',master).update('epocha-api-v1/demo-client').digest()).update('qa').digest('base64url');
const key=createHmac('sha256',master).update('epocha-api-v1/secret').digest();
await writeFile(out+'/config.json',JSON.stringify({master:master.toString('base64url'),base:api,demo_site:'qa',sites:[{site_key:'qa',secret_digest:createHmac('sha256',key).update(secret).digest('base64url'),origins:[app,api],types:['entry','hold'],levels:['easy','standard','enhanced']}]}),{mode:0o600});
const fixture=createServer((req,res)=>{
  if(req.url==='/init.js'){
    res.setHeader('Content-Type','text/javascript');
    res.end(`window.saved='';window.successes=0;window.expired=0;window.receivedAt=0;window.completedAt=0;addEventListener('message',e=>{if(e.origin==='${api}'&&e.data?.action==='success')receivedAt=performance.now()});window.opts={siteKey:'qa',onSuccess(r){saved=r;successes++;completedAt=performance.now()},onExpire(){saved='';expired++}};window.widget=EpoCHA.mountHold('#slot',opts);`);
  }else{
    res.setHeader('Content-Type','text/html');
    res.end(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><script src="${api}/widget.js" defer></script><script src="${api}/hold.js" defer></script><script src="/init.js" defer></script><body style="margin:0;padding:22px 17px"><div id="slot"></div></body></html>`);
  }
});
await new Promise((resolve,reject)=>{fixture.once('error',reject);fixture.listen(18511,'127.0.0.1',resolve)});
const child=spawn(executable,['-listen','127.0.0.1:18510','-config',out+'/config.json','-db',out+'/qa.db'],{stdio:['ignore','ignore','pipe']});
let childLog='',ws,top,frame,serial=0;child.stderr.on('data',c=>childLog+=c);const pending=new Map(),results=[],errors=[];
function cmd(method,params={}){return new Promise((resolve,reject)=>{const id=++serial;const timer=setTimeout(()=>{pending.delete(id);reject(Error(method+' timeout'))},15000);pending.set(id,{resolve,reject,timer});ws.send(JSON.stringify({id,method,params}))})}
async function evaluate(expression,context=top){const r=await cmd('script.evaluate',{expression,target:{context},awaitPromise:true});if(r.type==='exception')throw Error(r.exceptionDetails.text);return r.result?.value}
async function until(expression,ms=15000,context=top){const end=Date.now()+ms;while(Date.now()<end){if(await evaluate(expression,context))return;await new Promise(r=>setTimeout(r,50))}throw Error('condition: '+expression)}
async function check(name,expression,context=top){assert.equal(await evaluate(expression,context),true,name);results.push(name)}
async function click(selector='.epocha-entry'){const p=JSON.parse(await evaluate(`JSON.stringify((()=>{const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect();return{x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})())`));await cmd('input.performActions',{context:top,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:[{type:'pointerMove',x:p.x,y:p.y},{type:'pointerDown',button:0},{type:'pointerUp',button:0}]}]})}
async function keypress(value){await cmd('input.performActions',{context:top,actions:[{type:'key',id:'keyboard',actions:[{type:'keyDown',value},{type:'keyUp',value}]}]})}
async function screenshot(name){await evaluate("Promise.all([...document.querySelectorAll('dialog[open]')].flatMap(d=>d.getAnimations()).map(a=>a.finished.catch(()=>{})))");const r=await cmd('browsingContext.captureScreenshot',{context:top,origin:'viewport'});await writeFile(out+'/'+name+'.png',Buffer.from(r.data,'base64'))}
async function fresh(){await cmd('browsingContext.navigate',{context:top,url:app,wait:'complete'});await until('!!window.widget')}
const delay=ms=>new Promise(r=>setTimeout(r,ms));
async function getFrame(){
  for(let i=0;i<80;i++){
    const tree=await cmd('browsingContext.getTree',{root:top});frame=tree.contexts[0].children?.find(c=>c.url.includes('/hold-frame'))?.context;
    if(frame){try{if(await evaluate("!!document.getElementById('card')",frame))return;}catch{}}
    await delay(50);
  }
  throw Error('hold frame missing');
}
async function ready() {
  if (!await evaluate("!!document.querySelector('iframe')")) await enterQuestion();
  await until("!!document.querySelector('dialog[open]')");
  await getFrame();
  await until("document.getElementById('card').dataset.state==='ready'",15000,frame);
  await evaluate("Promise.all(document.querySelector('dialog[open]').getAnimations().map(a=>a.finished.catch(()=>{})))");
}
async function enterQuestion() {
  await until("!!document.querySelector('.epocha-entry')");
  assert(await evaluate("!document.querySelector('dialog[open],iframe')&&document.querySelector('.epocha-entry').getAttribute('aria-checked')==='false'"),'must start on original unchecked entry');
  await click();
  await until("!!document.querySelector('dialog[open] iframe')");
}
async function open(){await fresh();await enterQuestion();await ready();}
async function layout(label) {
  await check(label+' centered within one third of the visible area', `(() => {
    const r=document.querySelector('dialog[open]').getBoundingClientRect(),v=visualViewport;
    return r.width>0&&r.height>0&&r.width*r.height*3<=v.width*v.height&&
      Math.abs(r.x+r.width/2-v.offsetLeft-v.width/2)<1&&Math.abs(r.y+r.height/2-v.offsetTop-v.height/2)<1;
  })()`);
  await check(label+' all content visible and disjoint', `(() => {
    const selectors=['.ec-brand','#heading','#account:not([hidden])','.ec-art','#instruction','#hold-button','#feedback','#access'];
    const boxes=selectors.map(s=>document.querySelector(s)).filter(Boolean).map(e=>e.getBoundingClientRect());
    if(boxes.some(r=>r.width<=0||r.height<=0||r.left<0||r.top<0||r.right>innerWidth+.5||r.bottom>innerHeight+.5))return false;
    return boxes.every((a,i)=>boxes.slice(i+1).every(b=>Math.min(a.right,b.right)-Math.max(a.left,b.left)<=.5||Math.min(a.bottom,b.bottom)-Math.max(a.top,b.top)<=.5));
  })()`,frame);
  const brand=JSON.parse(await evaluate("JSON.stringify(document.querySelector('.ec-brand').getBoundingClientRect().toJSON())",frame));
  await check(label+' close target clear of brand', `(() => {const f=document.querySelector('iframe').getBoundingClientRect(),c=document.querySelector('.ec-dismiss').getBoundingClientRect();return c.width>=44&&c.height>=44&&c.left>=0&&c.right<=innerWidth&&(${brand.right}+f.left<=c.left||${brand.left}+f.left>=c.right||${brand.bottom}+f.top<=c.top||${brand.top}+f.top>=c.bottom)})()`);
}
async function point(selector='#hold-button'){
  const host=JSON.parse(await evaluate("JSON.stringify((()=>{const r=document.querySelector('iframe').getBoundingClientRect();return{x:r.x,y:r.y}})())"));
  const p=JSON.parse(await evaluate(`JSON.stringify((()=>{const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect();return{x:r.x+r.width/2,y:r.y+r.height/2}})())`,frame));
  return{x:Math.round(host.x+p.x),y:Math.round(host.y+p.y)};
}
async function press(type='mouse',selector='#hold-button'){
  const p=await point(selector);await cmd('input.performActions',{context:top,actions:[{type:'pointer',id:type,parameters:{pointerType:type},actions:[{type:'pointerMove',...p},{type:'pointerDown',button:0}]}]});
}
async function release(type='mouse'){await cmd('input.performActions',{context:top,actions:[{type:'pointer',id:type,parameters:{pointerType:type},actions:[{type:'pointerUp',button:0}]}]});}
async function holdKey(type,value=' '){await cmd('input.performActions',{context:top,actions:[{type:'key',id:'keyboard',actions:[{type,value}]}]});}
async function progress(){return Number(await evaluate("document.getElementById('progress').getAttribute('aria-valuenow')",frame));}
async function recordFill(name) {
  await evaluate(`(() => {
    const bar = document.getElementById("fill");
    const samples = [];
    window.holdStart = 0;
    window.firstTick = 0;
    const card = document.getElementById('card');
    const observer = new MutationObserver(() => {
      if (card.dataset.state === 'latched' && !window.fullAt) window.fullAt = performance.now();
    });
    observer.observe(card, {attributes:true, attributeFilter:['data-state']});
    document.getElementById('hold-button').addEventListener('pointerdown',()=>{window.holdStart=performance.now()},{once:true,capture:true});
    window.stopRecording = () => { cancelAnimationFrame(id); observer.disconnect(); return JSON.stringify(samples); };
    function sample(t) {
      const parts = getComputedStyle(bar).clipPath.match(/-?[\\d.]+(?:px|%)/g);
      if (!parts) throw Error("Unreadable fill geometry");
      const right = parts[1] || parts[0];
      const fraction = right.endsWith("%") ? parseFloat(right)/100 : parseFloat(right)/bar.clientWidth;
      window.firstTick ||= t;
      samples.push({t, width:bar.clientWidth, position:100*(1-fraction), state:document.getElementById("card").dataset.state});
      id = requestAnimationFrame(sample);
    }
    let id = requestAnimationFrame(sample);
  })()`,frame);
  await until("window.firstTick > 0",3000,frame);
  await press();
  await until("document.getElementById('card').dataset.state==='verified'",10000,frame);
  await delay(60);await release();
  const samples=JSON.parse(await evaluate("stopRecording()",frame));
  const startMs=await evaluate("holdStart",frame);
  const moving=samples.filter(s=>s.state==='holding');
  const fullAt=await evaluate('fullAt',frame);
  const verified=samples.find(s=>s.state==='verified');
  assert(startMs&&fullAt&&verified,"missing press, full or verified timing");
  const width=moving[0].width;
  assert(moving.length>=30,'insufficient rendered frames');
  let flat=0, longestFlat=0, flatTime=0, backwards=0;
  const speeds=[];
  let start=moving[0];
  for(let i=1;i<moving.length;i++) {
    const previous=moving[i-1], current=moving[i];
    const distance=current.position-previous.position;
    if(Math.abs(distance)<0.001) {
      flat++;
      flatTime+=current.t-previous.t;
      longestFlat=Math.max(longestFlat,flatTime);
    } else flatTime=0;
    if(distance<-.001) backwards++;
    if(current.t-start.t>=250) {
      speeds.push(1000*(current.position-start.position)/(current.t-start.t));
      start=current;
    }
  }
  // Every sliding ~100ms window, including the first and last, uses rendered CSS pixels.
  const edge=[{t:startMs,position:0},...moving.filter(s=>s.t>startMs),{t:fullAt,position:100}];
  const pixelsPer100=[];
  for(let left=0,right=1;left<edge.length;left++){
    right=Math.max(left+1,right);
    while(right<edge.length && edge[right].t-edge[left].t<100)right++;
    if(right===edge.length)break;
    pixelsPer100.push(width*(edge[right].position-edge[left].position)/(edge[right].t-edge[left].t));
  }
  const firstPaint=moving.find(s=>s.position>0);
  const measured={fillMs:Math.round(fullAt-startMs),resultMs:Math.round(verified.t-startMs),
    firstPaintMs:Math.round(firstPaint.t-startMs),minPxPer100:Math.min(...pixelsPer100),width,frames:moving.length,flat,longestFlatMs:Math.round(longestFlat),backwards,
    minRate:Math.min(...speeds),maxRate:Math.max(...speeds)};
  await writeFile(out+'/'+name+'.json',JSON.stringify({measured,samples}));
  console.log(name,JSON.stringify(measured));
  return measured;
}


async function checkRetreat(resume) {
  await evaluate(`(() => {
    const bar = document.getElementById('fill');
    const button = document.getElementById('hold-button');
    const position = () => {
      const parts = getComputedStyle(bar).clipPath.match(/-?[\\d.]+(?:%|px)/g);
      return 100 - parseFloat(parts[1] || parts[0]);
    };
    window.retreatFrames = [];
    window.releaseEdge = null;
    button.addEventListener('pointerup', () => {
      releaseEdge = {t:performance.now(), x:position()};
      let id;
      function sample(t) {
        retreatFrames.push({t,x:position(),pressed:button.getAttribute('aria-pressed')==='true'});
        if (t-releaseEdge.t < 3300) id=requestAnimationFrame(sample);
      }
      id=requestAnimationFrame(sample);
      window.stopRetreat=()=>cancelAnimationFrame(id);
    }, {once:true,capture:true});
  })()`,frame);
  await press();
  await delay(1700);
  await release();
  await until('window.retreatFrames.length>=4',1000,frame);
  if (resume) {
    await delay(330);
    await press();
    await delay(320);
  } else {
    await until('window.retreatFrames.length>5 && retreatFrames.at(-1).x===0',3900,frame);
  }
  const {start,frames}=JSON.parse(await evaluate('stopRetreat();JSON.stringify({start:releaseEdge,frames:retreatFrames})',frame));
  await writeFile(out+(resume?'/retreat-resume.json':'/retreat-zero.json'),JSON.stringify({start,frames}));
  assert(start.x>35 && start.x<92, 'release starts partway along the bar: '+start.x);
  assert(Math.abs(frames[0].x-start.x)<6,'visible position jumped on release');
  const decreasing=frames.filter(frame=>!frame.pressed);
  assert(decreasing.length>=6,'missing retreat frames');
  // The first sample can be on the same draw as pointerup. That interval
  // includes input dispatch; all samples also check the absolute linear path.
  for (const s of decreasing) {
    const expected=Math.max(0,start.x-0.032*Math.max(0,s.t-start.t));
    assert(Math.abs(s.x-expected)<0.6,'visible edge departed from the linear retreat');
  }
  const moving=decreasing.filter(s=>s.x>0 && s.t>start.t+2);
  for(let i=1;i<moving.length;i++) {
    const a=moving[i-1],b=moving[i];
    assert(b.x<a.x,'edge must retreat each frame');
    assert(Math.abs((a.x-b.x)*1000/(b.t-a.t)-32)<1,'retreat must maintain 32 percentage points per second');
  }
  if(resume) {
    const turn=frames[decreasing.length-1];
    assert(turn.x>0 && frames.at(-1).x>turn.x+3,'press again must resume from the visible edge');
    assert(Math.abs(frames[decreasing.length].x-turn.x)<5,'jump on resume');
    await release();
  } else {
    const expected=start.x*1000/32;
    const actual=frames.find(s=>s.x===0).t-start.t;
    assert(Math.abs(actual-expected)<90,'time to reach empty');
    console.log('release '+start.x.toFixed(1)+'% to zero in '+Math.round(actual)+'ms');
  }
  results.push(resume?'press during retreat turns around continuously':'release retreats at a constant visible rate to zero');
}

function requireSmooth(name, measurement, linear=false) {
  assert.equal(measurement.flat,0,name+' held fill stopped');
  assert(measurement.minPxPer100>=measurement.width*.016,name+' minimum visible speed');
  assert(measurement.fillMs>=2800&&measurement.fillMs<=4160,name+' fill time');
  assert(measurement.firstPaintMs<=100&&measurement.resultMs<=6000,name+' response time');
  assert.equal(measurement.backwards,0,name+' reversed while held');
  if (linear) assert(measurement.maxRate<measurement.minRate*1.10,name+' speed changed');
  else assert(measurement.maxRate>measurement.minRate*1.2,name+' lacks visible speed variation');
  results.push(name+' continuously advances with the expected speed profile');
}
try{
  let healthy=false;for(let i=0;i<100;i++){if(child.exitCode!==null)throw Error('isolated service failed');try{if((await fetch(api+'/healthz')).ok){healthy=true;break}}catch{}await delay(100)}assert(healthy);
  ws=new WebSocket('ws://127.0.0.1:9223/session');await new Promise((resolve,reject)=>{ws.addEventListener('open',resolve,{once:true});ws.addEventListener('error',reject,{once:true})});
  ws.addEventListener('message',event=>{const p=JSON.parse(event.data);if(p.method==='log.entryAdded'&&p.params.level==='error')errors.push(p.params.text);const t=pending.get(p.id);if(t){pending.delete(p.id);clearTimeout(t.timer);p.type==='error'?t.reject(Error(p.error+': '+p.message)):t.resolve(p.result)}});
  const session=await cmd('session.new',{capabilities:{alwaysMatch:{}}});({context:top}=await cmd('browsingContext.create',{type:'tab'}));
  await cmd('session.subscribe',{events:['log.entryAdded'],contexts:[top]});
  const trace=await cmd('script.addPreloadScript',{functionDeclaration:`()=>{window.holdTrace=[];window.pendingHolds=0;window.maxPendingHolds=0;const original=fetch;window.fetch=async(...args)=>{const hold=String(args[0])==='/api/hold';if(hold){pendingHolds++;maxPendingHolds=Math.max(maxPendingHolds,pendingHolds)}try{const r=await original(...args);if(hold){const data=await r.clone().json();holdTrace.push({at:performance.now(),down:JSON.parse(args[1].body).down,progress:data.progress})}return r}finally{if(hold)pendingHolds--}}}`});
  const preparation = await cmd('script.addPreloadScript',{functionDeclaration:`() => {
    const send=window.fetch;
    window.fetch=async (...args) => {
      const reply=await send(...args);
      if(String(args[0])==='/api/challenge')await new Promise(done=>setTimeout(done,800));
      return reply;
    };
  }`});
  await fresh();await click();await delay(120);
  await check('preparation stays on the entry until the whole question is ready',
    "document.querySelector('.epocha-entry').dataset.state==='loading'&&!document.querySelector('dialog[open]')");
  await keypress('\uE00C');
  await check('Escape cancels pending preparation',
    "!document.querySelector('iframe,dialog[open]')&&document.querySelector('.epocha-entry').dataset.state==='idle'");
  await delay(850);
  await check('cancelled preparation cannot reopen a dialog',"!document.querySelector('dialog[open]')");
  await cmd('script.removePreloadScript',{script:preparation.script});
  await cmd('browsingContext.setViewport',{context:top,viewport:{width:1553,height:761},devicePixelRatio:1});await open();
  await check('quiet centered white header', "(()=>{const h=document.querySelector('.ec-panel-head'),b=document.querySelector('.ec-brand').getBoundingClientRect();return getComputedStyle(h).backgroundColor==='rgb(255, 255, 255)'&&Math.abs(b.x+b.width/2-innerWidth/2)<2})()",frame);
  await layout('desktop');
  await screenshot('shell-desktop');
  await check('complete frame has no scrolling',"document.documentElement.scrollHeight<=innerHeight&&document.documentElement.scrollWidth<=innerWidth",frame);
  await click('.ec-dismiss');await check('close restores the unchecked original entry',"!document.querySelector('iframe, dialog[open]')&&document.activeElement.matches('.epocha-entry[aria-checked=false]')");
  await keypress(' ');await ready();await keypress('\uE00C');await until("!document.querySelector('dialog[open]')");
  await check('Escape returns without a result',"widget.getResponse()===''&&document.activeElement.matches('.epocha-entry[aria-checked=false]')");
  await ready();await checkRetreat(false);await open();await checkRetreat(true);await open();
  const normalMotion=await recordFill('normal-motion');
  const jitterScript=await cmd('script.addPreloadScript',{functionDeclaration:`() => {
    const send=window.fetch;
    const delays=[180,65,240,100];
    let index=0;
    window.fetch=async (...args)=>{
      const response=await send(...args);
      if(String(args[0])==='/api/hold') await new Promise(done=>setTimeout(done,delays[index++%delays.length]));
      return response;
    };
  }`});
  await open();
  const jitterMotion=await recordFill('jitter-motion');
  await cmd('script.removePreloadScript',{script:jitterScript.script});
  requireSmooth('loopback',normalMotion);
  requireSmooth('variable latency',jitterMotion);
  for(const level of ['standard','enhanced']){
    await fresh();await evaluate("widget.destroy();opts.level='"+level+"';widget=EpoCHA.mount('#slot',{...opts,type:'hold'})");await ready();
    requireSmooth(level,await recordFill(level+'-motion'));
  }
  const offline=await cmd('script.addPreloadScript',{functionDeclaration:`() => {
    const send=window.fetch;
    window.fetch=(...args)=>String(args[0])==='/api/hold' ? new Promise(()=>{}) : send(...args);
  }`});
  await open();
  await evaluate(`document.getElementById('hold-button').addEventListener('pointerdown',()=>window.offlineStart=performance.now(),{once:true,capture:true});
    new MutationObserver(()=>{if(document.getElementById('card').dataset.state==='error')window.offlineEnd=performance.now()}).observe(document.getElementById('card'),{attributes:true})`,frame);
  await press();await until("document.getElementById('card').dataset.state==='checking'",5000,frame);
  await check('unreachable server still provides moving feedback, with no token',"successes===0&&widget.getResponse()===''");
  await until("!!window.offlineEnd",3000,frame);
  const timeoutMs=await evaluate("offlineEnd-offlineStart",frame);
  console.log("offline retry ms",timeoutMs);
  assert(timeoutMs>5500&&timeoutMs<=6000, "offline retry after "+timeoutMs+"ms");
  await check('timeout cannot complete the challenge',"successes===0&&widget.getResponse()===''");
  await release();
  await cmd('script.removePreloadScript',{script:offline.script});
  await open();
  await check('original mount and new mountHold coexist',"typeof EpoCHA.mount==='function'&&typeof EpoCHA.mountHold==='function'");
  await check('reference card geometry',"(()=>{const r=document.getElementById('card').getBoundingClientRect();return r.width<=400&&r.width>=340&&r.height<460})()",frame);
  await check('hold entry uses the current human-machine brand',"(()=>{const b=document.querySelector('.epocha-brand'),s=b.querySelector('svg'),r=s.getBoundingClientRect(),v=s.viewBox.baseVal;return v.width===80&&v.height===74&&Math.abs(r.width/r.height-80/74)<.01&&r.left>=b.getBoundingClientRect().left-.5&&r.right<=b.getBoundingClientRect().right+.5&&r.bottom<=b.getBoundingClientRect().bottom+.5})()");
  await check('reference typography and button dimensions',"(()=>{const b=document.getElementById('hold-button').getBoundingClientRect();return b.width>=220&&b.height>=40&&document.getElementById('access').getBoundingClientRect().top>=b.bottom})()",frame);
  await check('custom SVG brand and illustration loaded',"document.images.length===2&&[...document.images].every(i=>i.complete&&i.naturalWidth>0)&&document.querySelector('.ec-brand').alt==='EpoCHA'&&document.getElementById('account').hidden",frame);
  await screenshot('desktop-idle');await press();await delay(1700);const peak=await progress();assert(peak>10&&peak<100);await check('partial blue fill preserves centered lettering', "(()=>{const fill=document.getElementById('fill');return getComputedStyle(fill).clipPath!=='none'&&getComputedStyle(fill).backgroundColor!=='rgba(0, 0, 0, 0)'&&getComputedStyle(document.getElementById('button-label')).visibility==='visible'&&fill.textContent.trim()==='Press and hold'})()",frame);await screenshot('desktop-holding');const beforeRelease=await progress();
  await release();await delay(1000);const retreat=await progress();assert(retreat<beforeRelease,`release retreats: before=${beforeRelease}, after=${retreat}`);results.push('real pointer hold advances and early release retreats');await screenshot('desktop-paused');
  await press();await until("document.getElementById('card').dataset.state==='latched'",10000,frame);await check('full check only acknowledges the hold',"successes===0&&widget.getResponse()===''");await screenshot('latched');await until("document.getElementById('card').dataset.state==='checking'",3000,frame);await check('three dots during verification',"document.querySelectorAll('.ec-dots circle').length===3&&getComputedStyle(document.querySelector('.ec-dots')).display!=='none'",frame);await screenshot('checking');const samples=JSON.parse(await evaluate('JSON.stringify(holdTrace)',frame));
  await check('hold pulses are serialized',"maxPendingHolds===1",frame);
  await until('successes===1');await delay(1100);
  await check('returns checked and restores focus',"!document.querySelector('iframe, dialog[open]')&&document.activeElement.matches('.epocha-entry[aria-checked=true]')");
  await release();await delay(300);await check('late release does not repeat success',"successes===1&&widget.getResponse()===saved");
  await writeFile(out+'/progress.json',JSON.stringify(samples,null,2));
  const rates=samples.slice(1).flatMap((s,i)=>{const p=samples[i],dt=(s.at-p.at)/1000;return s.down&&p.down&&s.progress<100&&s.progress>p.progress&&dt>.1?[(s.progress-p.progress)/dt]:[]});assert(rates.length>5&&Math.max(...rates)>Math.min(...rates)*1.2,'variable server speed');results.push('observed variable progression from real server');
  await screenshot('desktop-success');
  const response=await evaluate('saved');const verify=async s=>(await fetch(api+'/siteverify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({secret:s,response})})).json();
  assert.equal((await verify('incorrect')).success,false);assert.equal((await verify(secret)).success,true);assert.equal((await verify(secret)).success,false);results.push('real siteverify, wrong secret nonconsumption, replay rejected');
  for(const [width,height] of [[375,667],[320,480],[360,640],[414,896],[568,320],[667,320],[320,320]]){
    await cmd('browsingContext.setViewport',{context:top,viewport:{width,height},devicePixelRatio:1});await open();
    await check(width+'x'+height+' host fits viewport',"document.documentElement.scrollWidth<=innerWidth");
    await check(width+'x'+height+' whole question fits without scrolling',
      "document.documentElement.scrollWidth<=innerWidth&&document.documentElement.scrollHeight<=innerHeight",frame);
    await check(width+'x'+height+' modal and controls fit the available space',
      "(()=>{const d=document.querySelector('dialog[open]'),r=d.getBoundingClientRect();return d.scrollHeight<=d.clientHeight&&d.scrollWidth<=d.clientWidth&&r.top>=0&&r.bottom<=innerHeight})()");
    await check('illustration stays inside its panel at '+width,
      "(()=>{const image=document.querySelector('.ec-art').getBoundingClientRect(),panel=document.querySelector('.ec-panel-stage').getBoundingClientRect();return image.top>=panel.top&&image.bottom<=panel.bottom&&image.left>=panel.left&&image.right<=panel.right&&image.height>20})()",frame);
    await layout(width+'x'+height);
    await check('visible hold and help controls at '+width,
      "['hold-button','access'].every(id=>{const r=document.getElementById(id).getBoundingClientRect();return r.height>=40&&r.top>=0&&r.bottom<=innerHeight})",frame);
    const dimensions=await evaluate("JSON.stringify(document.getElementById('card').getBoundingClientRect().toJSON())",frame);
    await press();await delay(350);await release();await delay(180);
    assert.equal(await evaluate("JSON.stringify(document.getElementById('card').getBoundingClientRect().toJSON())",frame),dimensions,'holding and release should not resize the frame');
    await press('mouse','#access');await release();
    await check('help fits without scrolling at '+width,
      "(()=>{const d=document.getElementById('help'),r=d.getBoundingClientRect();return d.open&&d.scrollHeight<=d.clientHeight&&r.top>=0&&r.bottom<=innerHeight})()",frame);
    await evaluate("document.getElementById('help-close').click()",frame);
    await screenshot(width+'x'+height+'-idle');
  }
  await fresh();await evaluate("widget.destroy();opts.accountLabel='account-label-with-80-characters-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx@example.test';widget=EpoCHA.mountHold('#slot',opts)");await ready();
  const resizeChannel=await evaluate("new URL(document.querySelector('iframe').src).searchParams.get('channel')");
  for(const [width,height] of [[320,568],[667,320],[375,667]]) {
    await cmd('browsingContext.setViewport',{context:top,viewport:{width,height},devicePixelRatio:1});
    await evaluate('new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)))',frame);
    await layout('live resize and long account '+width);
    await press();await delay(260);await release();
    await check('release works after resize '+width,"['ready','paused'].includes(document.getElementById('card').dataset.state)&&document.getElementById('hold-button').getAttribute('aria-pressed')==='false'",frame);
    await check('same challenge survives resize '+width,"new URL(document.querySelector('iframe').src).searchParams.get('channel')==="+JSON.stringify(resizeChannel));
    await screenshot('long-account-'+width);
  }
  await cmd('browsingContext.setViewport',{context:top,viewport:{width:320,height:667},devicePixelRatio:1});await open();
  await evaluate("document.getElementById('hold-button').focus()",frame);await holdKey('keyDown');await delay(900);assert(await progress()>0);await holdKey('keyUp');await delay(600);results.push('Space release pauses');
  await holdKey('keyDown','\uE007');await until('successes===1');await holdKey('keyUp','\uE007');results.push('Enter keyboard completion');
  await evaluate('window.realNow=Date.now;Date.now=()=>realNow()+130000;window.expiredResult=widget.getResponse();Date.now=realNow');await check('SDK discards expired token',"expiredResult===''&&saved===''");await until("document.querySelector('.epocha-entry').dataset.state==='expired'");await screenshot('expired');
  await ready();results.push('expired retry obtains new challenge');
  await press();await delay(1000);await evaluate("document.getElementById('access').focus()",frame);await delay(800);await check('losing focus releases hold',"document.getElementById('hold-button').getAttribute('aria-pressed')==='false'",frame);await release();
  await open();await press('mouse','#access');await release();await check('accessibility dialog opens',"document.getElementById('help').open",frame);await screenshot('accessibility');
  await evaluate("document.getElementById('reduce-motion').click();document.getElementById('help-close').click()",frame);await check('reduced motion uses static checking dots',"getComputedStyle(document.querySelector('.ec-dots circle')).animationName==='none'",frame);
  requireSmooth('reduced motion',await recordFill('reduced-motion'),true);
  await open();await press('touch');await until('successes===1');await release('touch');results.push('touch pointer event completes real flow');
  await open();await evaluate(`(()=>{const f=document.querySelector('iframe');window.oldFrame=f.contentWindow;window.oldChannel=new URL(f.src).searchParams.get('channel');window.postMessage({channel:oldChannel,action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120},location.origin);for(const [origin,channel] of [['https://wrong.example',oldChannel],[${JSON.stringify(api)},'wrong-channel']]){const ev=new MessageEvent('message',{origin,data:{channel,action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120}});Object.defineProperty(ev,'source',{value:f.contentWindow});dispatchEvent(ev)}})()`);await check('wrong message source origin and channel refused',"successes===0&&widget.getResponse()===''");
  await press();await delay(500);await evaluate('widget.reset()');await cmd('input.releaseActions',{context:top});await ready();
  await evaluate(`(()=>{const ev=new MessageEvent('message',{origin:${JSON.stringify(api)},data:{channel:oldChannel,action:'success',response:'stale',expires:Math.floor(Date.now()/1000)+120}});Object.defineProperty(ev,'source',{value:oldFrame});dispatchEvent(ev)})()`);await check('reset ignores previous frame and response',"successes===0&&widget.getResponse()===''");
  await press();await delay(400);await evaluate('widget.destroy()');await cmd('input.releaseActions',{context:top});await delay(500);await check('destroy removes frame and prevents success',"!document.querySelector('iframe')&&widget.getResponse()===''&&successes===0");
  await fresh();await evaluate("opts.siteKey='missing';widget.reset()");await enterQuestion();await getFrame();await until("document.getElementById('card').dataset.state==='error'",5000,frame);await check('rejected site never succeeds',"successes===0&&widget.getResponse()===''");await check('failure fits without scrolling',"document.documentElement.scrollHeight<=innerHeight&&document.documentElement.scrollWidth<=innerWidth",frame);await screenshot('error');await evaluate("opts.siteKey='qa';widget.reset()");await ready();
  await press('mouse','#access');await release();await press('mouse','#back');await release();await check('back cancels and clears iframe',"!document.querySelector('iframe')&&widget.getResponse()===''");
  await cmd('script.removePreloadScript',{script:trace.script});
  // A denied redemption must clear the latched check and permit a fresh attempt.
  const refusal=await cmd('script.addPreloadScript',{functionDeclaration:`()=>{
    const original=fetch;
    let denyOnce=true;
    window.fetch=async (...args)=>{
      if(denyOnce&&String(args[0])==='/api/redeem'){
        denyOnce=false;
        await new Promise(resolve=>setTimeout(resolve,1400));
        return new Response('{}',{status:403});
      }
      return original(...args);
    };
  }`});
  await open();await press();
  await until("document.getElementById('card').dataset.state==='checking'",15000,frame);
  await release();
  await until("document.getElementById('card').dataset.state==='error'",5000,frame);
  await check('denied redemption returns to retry with no token',"successes===0&&widget.getResponse()===''");
  await press();await release();await ready();await press();await until('successes===1');await release();
  results.push('fresh hold after refusal succeeds through server');
  await cmd('script.removePreloadScript',{script:refusal.script});
  const latency=await cmd('script.addPreloadScript',{functionDeclaration:"()=>{const original=fetch;window.pendingHolds=0;window.maxPendingHolds=0;window.fetch=async(...args)=>{if(String(args[0])!=='/api/hold')return original(...args);pendingHolds++;maxPendingHolds=Math.max(maxPendingHolds,pendingHolds);try{await new Promise(r=>setTimeout(r,500));return await original(...args)}finally{pendingHolds--}}}"});
  await open();await press();await delay(100);await release();await delay(1600);await check('release during in-flight pulse is queued without overlap',"maxPendingHolds===1&&document.getElementById('hold-button').getAttribute('aria-pressed')==='false'",frame);await until("document.getElementById('progress').getAttribute('aria-valuenow')==='0'",6000,frame);results.push('delayed early release returns to zero');await cmd('script.removePreloadScript',{script:latency.script});
  // Both documents share epoch time even though their performance origins differ.
  async function watchBusiness() {
    await evaluate(`const slot=document.getElementById('hold-widget');
      new MutationObserver(()=>{if(slot.dataset.verification)window.businessEnd=performance.timeOrigin+performance.now()}).observe(slot,{attributes:true,attributeFilter:['data-verification']})`);
    await evaluate(`document.getElementById('hold-button').addEventListener('pointerdown',()=>parent.businessStart=performance.timeOrigin+performance.now(),{once:true,capture:true})`,frame);
  }
  async function businessTime(outcome) {
    await until("!!window.businessEnd");
    const ms=await evaluate('businessEnd-businessStart');
    assert(ms>0&&ms<=6000,outcome+' business response time '+ms);
    await check(outcome+' business feedback within 6000ms',"document.getElementById('hold-widget').dataset.verification==='"+outcome+"'");
    console.log(outcome+' business ms',ms);
    return ms;
  }
  const stalled=await cmd('script.addPreloadScript',{functionDeclaration:`() => {
    const send=window.fetch;
    window.fetch=(...args)=>String(args[0])==='/api/demo/verify' ? new Promise(()=>{}) : send(...args);
  }`});
  await cmd('browsingContext.navigate',{context:top,url:api+'/play/hold',wait:'complete'});await ready();await watchBusiness();
  await press();await until("document.getElementById('hold-widget').dataset.verification==='failed'",7000);
  const stalledMs=await businessTime('failed');
  assert(stalledMs>=5500);await check('business timeout never checks the box',"!document.querySelector('dialog[open]')&&document.querySelector('.epocha-entry').getAttribute('aria-checked')==='false'");await release();
  await cmd('script.removePreloadScript',{script:stalled.script});
  await open();await evaluate("opts.confirm=async()=>false");await press();
  await until("document.querySelector('.epocha-entry').dataset.state==='error'");
  await check('business rejection returns unchecked and retryable',"!document.querySelector('dialog[open],iframe')&&successes===0&&widget.getResponse()===''&&document.activeElement.matches('.epocha-entry[aria-checked=false]')");
  await release();await evaluate("delete opts.confirm");await ready();await press();await until('successes===1');await release();
  const preview=process.env.PREVIEW_URL||api;
  for (const width of [1280, 320]) {
    await cmd('browsingContext.setViewport',{context:top,viewport:{width,height:800},devicePixelRatio:1});
    await cmd('browsingContext.navigate',{context:top,url:preview+'/',wait:'complete'});
    await check('three current questions and artwork at '+width,
      "document.querySelectorAll('article a.card').length===3&&!!document.querySelector('a[href=\"/play/text-recognition\"]')&&[...document.images].every(i=>i.complete&&i.naturalWidth>0)&&document.documentElement.scrollWidth<=innerWidth");
    await check('responsive library at '+width,
      "(()=>{const [a,b]=document.querySelectorAll('.plate');return innerWidth>660 ? a.offsetTop===b.offsetTop : a.offsetTop<b.offsetTop})()");
    await screenshot('library-'+width);
    const dest=width===320?'/play/hold':'/play';
    const link='article a[href="'+dest+'"]';
    await evaluate("document.querySelector("+JSON.stringify(link)+").scrollIntoView({block:'center'})");await click(link);
    await until("location.pathname==="+JSON.stringify(dest));
    if(width===320){await ready();await check('library opens branded hold widget',"document.querySelector('.ec-art').currentSrc.endsWith('/epocha-icon.svg')",frame);await checkRetreat(false);}
    else await until("!!document.querySelector('.epocha-entry')");
  }
  await cmd('browsingContext.setViewport',{context:top,viewport:{width:1553,height:761},devicePixelRatio:1});
  for (const width of [1280,320]) {
    await cmd('browsingContext.setViewport',{context:top,viewport:{width,height:800},devicePixelRatio:1});
    await cmd('browsingContext.navigate',{context:top,url:preview+'/brand',wait:'complete'});
    await check('brand page visible and loaded '+width,"document.documentElement.scrollWidth<=innerWidth&&document.images.length>=8&&[...document.images].every(i=>i.complete&&i.naturalWidth>0&&i.getBoundingClientRect().right<=innerWidth)&&document.querySelectorAll('a[download]').length===2&&[...document.images].filter(i=>i.getAttribute('src')==='/epocha-logo.svg').every(i=>Math.abs(i.getBoundingClientRect().width/i.getBoundingClientRect().height-80/74)<.01)");
    await screenshot('brand-'+width);
  }
  await cmd('browsingContext.setViewport',{context:top,viewport:{width:1280,height:800},devicePixelRatio:1});
  await cmd('browsingContext.navigate',{context:top,url:preview+'/play/hold',wait:'complete'});await ready();await screenshot('page-desktop-idle');
  await press();await delay(2000);await screenshot('page-desktop-holding');await until("document.getElementById('card').dataset.state==='verified'",15000,frame);await delay(1100);await release();await until("document.getElementById('hold-widget').dataset.verification==='accepted'");await check('public result is a green check on the original entry',"!document.querySelector('iframe, dialog[open]')&&document.activeElement.matches('.epocha-entry[aria-checked=true]')");await screenshot('page-desktop-success');results.push('test page uses same iframe and real business verification');
  await cmd('browsingContext.setViewport',{context:top,viewport:{width:375,height:667},devicePixelRatio:1});await cmd('browsingContext.navigate',{context:top,url:preview+'/play/hold',wait:'complete'});await ready();await screenshot('page-mobile-idle');await check('public mobile no overflow',"document.documentElement.scrollWidth<=innerWidth");
  await watchBusiness();
  requireSmooth('preview',await recordFill('preview-motion'));
  const acceptedMs=await businessTime('accepted');
  assert.equal(errors.length,0,'browser console errors');
  await writeFile(out+'/results.json',JSON.stringify({status:'PASS',checks:results.length,acceptedMs,stalledMs,timeoutMs,results,errors,browser:session.capabilities.browserName,version:session.capabilities.browserVersion,preview,not_run:['physical phone','screen reader hardware','human or AI resistance evaluation','reference dynamic timing measurement']},null,2));console.log(JSON.stringify({status:'PASS',checks:results.length,evidence:out}));
}catch(error){let state;try{state=await evaluate("JSON.stringify({viewport:[innerWidth,innerHeight],boxes:[...document.querySelectorAll('.ec-brand,#heading,#account,.ec-art,#instruction,#hold-button,#feedback,#access')].map(e=>({id:e.id||e.className,rect:e.getBoundingClientRect().toJSON()})),state:document.getElementById('card')?.dataset.state,pressed:document.getElementById('hold-button')?.getAttribute('aria-pressed'),trace:window.holdTrace,feedback:document.getElementById('feedback')?.textContent})",frame);await screenshot('failure')}catch{}await writeFile(out+'/failure.json',JSON.stringify({error:String(error),results,errors,state},null,2));console.error('Evidence: '+out);throw error}
finally{
  if(ws?.readyState===WebSocket.OPEN){try{if(top)await cmd('browsingContext.close',{context:top});await cmd('session.end')}finally{ws.close()}}
  if(child.exitCode===null){child.kill('SIGTERM');await new Promise(r=>child.once('exit',r))}await new Promise(r=>fixture.close(r));await writeFile(out+'/service.log',childLog);
}
import './linux-only.mjs';
