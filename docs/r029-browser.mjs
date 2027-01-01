import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,mkdtemp,writeFile,mkdir,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';

assert.equal(process.platform,'linux','BLOCKED: Linux browser required');
const [base,out,target]=process.argv.slice(2);
const publicUI=target==='--public-ui';
const privateLedger=publicUI?undefined:target;
assert.ok(base&&out);
if(publicUI)assert.equal(new URL(base).protocol,'https:');
await mkdir(out,{recursive:true});
const profile=await mkdtemp(join(tmpdir(),'epocha-r029-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--enable-unsafe-swiftshader','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
async function until(label,fn,ms=20000){const end=Date.now()+ms;do{const value=await fn();if(value)return value;await delay(60)}while(Date.now()<end);throw Error('Timed out: '+label)}
try {
 const settings=await until('browser port',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 let seq=0;const pending=new Map(),statuses=[],exceptions=[],requests=[];
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);
  if(m.method==='Runtime.exceptionThrown')exceptions.push(m.params);
  if(m.method==='Network.requestWillBeSent'&&m.params.request.url===base+'/api/challenge'){
   const body=JSON.parse(m.params.request.postData);
   if(body.type==='text-recognition')requests.push({level:body.level,mode:body.render_mode,plural:'render_modes' in body,replace:!!body.replace_challenge});
  }
  if(m.method==='Network.responseReceived'){const u=new URL(m.params.response.url);if(u.origin===base&&u.pathname.startsWith('/api/'))statuses.push([u.pathname,m.params.response.status])}
  if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}
 });
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value};
 const lookup=s=>`document.querySelector('iframe')?.contentDocument?.querySelector(${JSON.stringify(s)})`;
 const exists=s=>evaluate('!!'+lookup(s));
  const pixels=()=>evaluate(`(async()=>{const c=${lookup('#sample')};if(!c)return null;if(c.dataset.renderMode==='texture'){const w=c.ownerDocument.defaultView;return await new Promise(resolve=>w.requestAnimationFrame(()=>resolve(c.toDataURL())))}return c.toDataURL()})()`);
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
 const checkDialog=async()=>{
  const {x,y,w,h,vw,vh}=await evaluate(`(()=>{
   const r=document.querySelector('.ec-question-dialog[open]').getBoundingClientRect(),v=visualViewport;
   return {x:r.x-v.offsetLeft,y:r.y-v.offsetTop,w:r.width,h:r.height,vw:v.width,vh:v.height};
  })()`);
  const label=`${w}×${h} at ${x},${y} in ${vw}×${vh}`;
  assert.ok(w>0&&h>0&&w<=400&&h<=456&&3*w*h<=vw*vh,'dialog area: '+label);
  assert.ok(x>=11.5&&y>=11.5&&Math.abs(x+w/2-vw/2)<1&&Math.abs(y+h/2-vh/2)<1,'dialog center: '+label);
  if(vw>=1024&&vh>=650)assert.deepEqual([w,h],[400,456]);
  return [w,h];
 };
 const shot=async name=>{await stable(await evaluate('!!document.querySelector(".ec-question-dialog iframe")'));await writeFile(join(out,name),Buffer.from((await call('Page.captureScreenshot',{format:'png'})).data,'base64'))};
 const nav=async path=>{const previous=await evaluate('performance.timeOrigin');await call('Page.navigate',{url:base+path});await until(path,()=>evaluate('document.readyState==="complete"&&performance.timeOrigin!=='+previous))};
 const input=async text=>{await evaluate(lookup('#answer')+'.focus()');await call('Input.insertText',{text});await until('submit ready',()=>exists('#submit:enabled'));await evaluate(lookup('#submit')+'.click()')};
 const ledger=async()=>JSON.parse((await readFile(privateLedger,'utf8')).trim().split('\n').at(-1));
 await call('Page.enable');await call('Runtime.enable');await call('Network.enable',{maxPostDataSize:8192});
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
 for(const [width,height] of [[320,320],[320,480],[375,667],[667,320],[1280,800]]){
  await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
  await stable(true);
  await checkDialog();
  const boxes=await evaluate(`(()=>{
   const d=document.querySelector('iframe').contentDocument,r=d.documentElement;
   return {overflow:r.scrollWidth>r.clientWidth||r.scrollHeight>r.clientHeight,
    art:d.querySelector('.ec-art').offsetHeight,hold:d.querySelector('#hold-button').offsetHeight,help:d.querySelector('#access').offsetHeight};
  })()`);
  assert.ok(!boxes.overflow&&boxes.art>20&&boxes.hold>=44&&boxes.help>=44,`hold ${width}x${height}: ${JSON.stringify(boxes)}`);
 }
 await evaluate(lookup('#hold-button')+'.focus()');
 await call('Input.dispatchKeyEvent',{type:'keyDown',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await delay(500);
 await call('Input.dispatchKeyEvent',{type:'keyUp',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await delay(400);
 await call('Input.dispatchKeyEvent',{type:'keyDown',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await until('hold verified',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"'));
 await call('Input.dispatchKeyEvent',{type:'keyUp',key:' ',code:'Space',windowsVirtualKeyCode:32});
 await shot('hold-verified.png');
 const catalogReply=await fetch(base+'/api/catalog');assert.equal(catalogReply.status,200);
 const catalog=await catalogReply.json(),profiles=catalog.text_profiles,currentCandidate='adaptive-negative';
 assert.deepEqual(profiles.map(profile=>profile.id),['classic','easy','standard','enhanced','hell']);
 for(const profile of profiles.slice(0,4)){
  assert.equal(profile.default_render_mode,'r027');
  assert.deepEqual(profile.render_modes.map(mode=>mode.id),['r027','texture']);
 }
 const hell=profiles.find(profile=>profile.id==='hell'),modes=hell.render_modes;
 assert.equal(hell.default_render_mode,currentCandidate);
 assert.ok(!modes.some(mode=>mode.id==='r027'));
 const candidates=[currentCandidate,'relief'];
 if(privateLedger || modes.some(mode=>mode.id==='slide'))candidates.push('slide');
 if(privateLedger || modes.some(mode=>mode.id==='flashlight'))candidates.push('flashlight');
 assert.deepEqual(modes.filter(mode=>mode.group==='candidate').map(mode=>mode.id),candidates);
 for(const mode of modes){
  if(mode.id==='slide'||mode.id==='flashlight')assert.equal(mode.presentation,'interactive');
  else if([currentCandidate,'relief'].includes(mode.id))assert.equal(mode.presentation,'static');
  else assert.equal(mode.group,'historical');
 }
 assert.equal(modes.find(mode=>mode.id==='adaptive')?.presentation,'animated');
 const selected=()=>evaluate('document.querySelector("#render-mode").value');
 const params=()=>evaluate('new URL(location.href).searchParams.getAll("render_mode")');
 const frameModes=()=>evaluate('new URL(document.querySelector("iframe").src).searchParams.getAll("render_mode")');
 const changeLevel=level=>evaluate(`(()=>{const l=document.querySelector('#preview-mode');l.value=${JSON.stringify(level)};l.dispatchEvent(new Event('change'))})()`);
 const changeMode=mode=>evaluate(`(()=>{const s=document.querySelector('#render-mode');if(s.disabled)throw Error('mode unavailable');s.value=${JSON.stringify(mode)};s.dispatchEvent(new Event('change'))})()`);
 const selectMode=async(mode,level)=>{
  await changeLevel(level);
  if(level==='hell'||mode==='texture'){
   if(await selected()!==mode)await changeMode(mode);
   assert.equal(await selected(),mode);
   assert.deepEqual(await params(),[mode]);
  }else{
   assert.equal(mode,'r027');
   assert.equal(await selected(),'r027');
   assert.deepEqual(await params(),['r027']);
  }
 };
 const expectChallenge=async (action,level,mode,replace=false)=>{
  const start=requests.length;
  await action();
  await until('issued '+level+'/'+mode,()=>requests.length>start);
  await until('decoded '+level+'/'+mode,()=>exists('#sample[data-ready]'));
  await until('text modal open',()=>evaluate('!!document.querySelector("dialog[open]")'));
  assert.equal(await evaluate(lookup('#sample')+'.dataset.renderMode'),mode);
  assert.equal(requests.length,start+1);
  assert.deepEqual(requests[start],{level,mode,plural:false,replace});
 };
 const openText=()=>evaluate('document.querySelector(".epocha-entry").click()');
 const refreshText=()=>evaluate(lookup('#refresh')+'.click()');
 const closeText=()=>evaluate('document.querySelector(".ec-dismiss").click()');
 await nav('/play/text-recognition');await until('text entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 assert.equal(await evaluate('document.querySelector(\'a[href="/research/r032/"]\')?.textContent.trim()'),'R032 历史样本');
 assert.ok(await evaluate('!!document.querySelector(\'a[href="/research"]\')&&!!document.querySelector(\'a[href="/research/blind"]\')'), 'historical research and anonymous study remain reachable');
 assert.equal(await evaluate('document.querySelector("#preview-mode").value'),'standard');
 assert.ok(await evaluate('!document.querySelector("#visual-settings").hidden&&!document.querySelector("#render-mode").disabled'));
 await shot('standard-original.png');
 await nav('/play/text-recognition?level=easy&render_mode=adaptive&render_mode=relief');
 await until('stale query normalized',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 assert.ok(await evaluate('!document.querySelector("#visual-settings").hidden&&new URL(location.href).searchParams.get("render_mode")==="r027"'));
 await changeLevel('hell');
 assert.equal(await selected(),currentCandidate);
 assert.deepEqual(await params(),[currentCandidate]);
 assert.ok(await evaluate(`(()=>{
  const row=document.querySelector('#visual-settings'),s=row.querySelector('select'),level=document.querySelector('#preview-mode');
  return !row.hidden&&row.querySelectorAll('select').length===1&&!row.querySelector('input,details')&&
   s.id==='render-mode'&&!s.disabled&&!s.multiple&&s.size<=1&&s.labels[0].textContent==='视觉模式'&&
   s.offsetHeight===level.offsetHeight&&s.offsetWidth===level.offsetWidth&&s.offsetLeft===level.offsetLeft;
 })()`));
 assert.deepEqual(await evaluate('Array.from(document.querySelectorAll("#render-mode optgroup"),g=>[g.label,Array.from(g.children,o=>o.value)])'),[
  ['当前实验候选',candidates],['历史对照',modes.filter(mode=>mode.group==='historical').map(mode=>mode.id)]
 ]);
 assert.equal(await evaluate('document.querySelector("#preview-mode").options.length'),profiles.length);
 assert.ok(await evaluate('EpoCHA.mountLetters===EpoCHA.mountTextRecognition&&EpoCHA.mountVeiledLetters===EpoCHA.mountTextRecognition'));
 await evaluate('document.querySelector("#render-mode").focus()');
 for(const type of ['keyDown','keyUp'])await call('Input.dispatchKeyEvent',{type,key:'ArrowDown',code:'ArrowDown',windowsVirtualKeyCode:40});
 assert.equal(await selected(),'relief');
 assert.deepEqual(await params(),['relief']);
 await shot('single-selection.png');
 await expectChallenge(openText,'hell','relief');
 assert.deepEqual(await frameModes(),['relief']);
 assert.equal(await evaluate(lookup('#motion')+'.disabled'),true);
 const stillRelief=await pixels();await delay(420);assert.equal(await pixels(),stillRelief);
 await expectChallenge(refreshText,'hell','relief',true);
 await closeText();
 await changeMode('adaptive');
 assert.deepEqual(await params(),['adaptive']);
 await expectChallenge(openText,'hell','adaptive');
 assert.deepEqual(await frameModes(),['adaptive']);
 assert.equal(await evaluate(lookup('#motion')+'.disabled'),false);
 const speedText=()=>evaluate(lookup('#motion')+'.textContent');
 assert.match(await speedText(),/放慢.*0\.5/);
 assert.match(await evaluate(lookup('#instruction')+'.textContent'),/六位/);
 const moving=await pixels();await until('adaptive animation playback',async()=>(await pixels())!==moving);
 await evaluate(lookup('#motion')+'.focus()');
 for(const type of ['keyDown','keyUp'])await call('Input.dispatchKeyEvent',{type,key:' ',code:'Space',windowsVirtualKeyCode:32});
 await until('keyboard half speed',async()=>/恢复.*1/.test(await speedText()));
 const slow=await pixels();await delay(480);assert.notEqual(await pixels(),slow,'half-speed must not pause the scan');
 await evaluate(lookup('#motion')+'.click()');assert.match(await speedText(),/放慢.*0\.5/);
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});
 await until('half speed for reduced motion',async()=>/恢复.*1/.test(await speedText()));
 const reduced=await pixels();await delay(520);assert.notEqual(await pixels(),reduced,'reduced motion still reveals the sequence');
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'no-preference'}]});
 await until('normal speed restored',async()=>/放慢.*0\.5/.test(await speedText()));
 await expectChallenge(()=>input('AAAAAA'),'hell','adaptive');
 assert.match(await evaluate(lookup('#feedback')+'.textContent'),/已换一题/);
 assert.equal(await evaluate(lookup('#motion')+'.disabled'),false);
 await expectChallenge(refreshText,'hell','adaptive',true);
 assert.deepEqual(await frameModes(),['adaptive']);
 assert.equal(await selected(),'adaptive');
 await changeLevel('standard');
 assert.ok(await evaluate('!document.querySelector("#visual-settings").hidden&&!document.querySelector("#render-mode").disabled&&new URL(location.href).searchParams.get("render_mode")==="r027"&&!document.querySelector("iframe")'));
 assert.equal(await selected(),'r027');
 await changeLevel('hell');
 assert.equal(await selected(),currentCandidate);
 const matrix=[],seen=new Set();
 for(const profile of profiles){
  for(const mode of profile.render_modes){
   const level=profile.id,width=level==='enhanced'?667:375,height=level==='enhanced'?320:667;
   await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
   await selectMode(mode.id,level);
   if(mode.group==='historical')assert.equal(await evaluate('document.querySelector("#render-mode").selectedOptions[0].parentElement.label'),'历史对照');
   await expectChallenge(openText,level,mode.id);
   assert.equal(await evaluate('document.querySelector("#visual-settings").hidden'),false);
   assert.deepEqual(await frameModes(),[mode.id]);
   await stable(true);
   const dialogSize=await checkDialog();
   const before=await pixels();assert.ok(!seen.has(before),'repeated generated canvas');seen.add(before);
   if(mode.id==='flashlight'){
    assert.equal(await exists('#slide-range'),false);
    assert.equal(await evaluate(lookup('#motion')+'.hidden'),true);
    assert.ok(await evaluate('document.querySelector("dialog[open]").classList.contains("ec-flashlight-dialog")'));
   }else if(mode.id==='slide'){
    assert.ok(await exists('#slide-range:enabled'));
    assert.equal(await evaluate(lookup('#motion')+'.hidden'),true);
   }else{
    assert.equal(await exists('#slide-range'),false);
    assert.equal(await evaluate(lookup('#motion')+'.disabled'),mode.presentation==='static');
   }
   assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth'));
   assert.ok(await evaluate(`(()=>{const d=document.querySelector('iframe').contentDocument;return d.documentElement.scrollWidth<=d.documentElement.clientWidth&&['#sample','#answer','#submit','#refresh'].every(s=>{const r=d.querySelector(s).getBoundingClientRect();return r.x>=0&&r.y>=0&&r.right<=d.documentElement.clientWidth+1&&r.bottom<=d.documentElement.clientHeight+1})})()`));
   if(level==='hell')await shot(mode.id+'-375.png');
   if(mode.id==='texture'){
    for(const event of ['input','compositionend','paste']){
      await evaluate(`(()=>{const i=${lookup('#answer')};i.value='';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
      assert.equal(await exists('#submit:disabled'),true);
      await evaluate(`(()=>{const i=${lookup('#answer')};i.value='ac7dfq';i.dispatchEvent(new Event(${JSON.stringify(event)},{bubbles:true}))})()`);
      await until('valid input unlocks via '+event,()=>exists('#submit:enabled'));
    }
    await evaluate(`(()=>{const i=${lookup('#answer')};i.value='';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);    const moving=await pixels();
    await until('Texture advances at 30FPS',async()=>await pixels()!==moving);
    await evaluate(lookup('#motion')+'.click()');
    assert.match(await evaluate(lookup('#motion')+'.textContent'),/播放动态噪点/);
    const still=await pixels();
    await stable(true);
    assert.equal(await pixels(),still,'paused Texture stays hidden');
    assert.ok(await evaluate(`(()=>{const gl=${lookup('#sample')}.getContext('webgl'),a=new Uint8Array(264*96*4);gl.readPixels(0,0,264,96,gl.RGBA,gl.UNSIGNED_BYTE,a);return a.every(v=>v===0)})()`));
    await evaluate(lookup('#motion')+'.click()');
    assert.match(await evaluate(lookup('#motion')+'.textContent'),/暂停动态/);
    await until('Texture resumes',async()=>await pixels()!==still);
   }
   if(mode.id==='slide'){
    const {checkSlide}=await import('./r039-slide.mjs');
    await checkSlide({call,evaluate,lookup,pixels,until,stable,shot});
    await expectChallenge(()=>input('AAAAAA'),'hell','slide');
    assert.match(await evaluate(lookup('#feedback')+'.textContent'),/已换一题/);
    assert.equal(await evaluate(lookup('#slide-range')+'.valueAsNumber'),0);
   }
   const flashlight=mode.id==='flashlight'?await import('./r040-flashlight.mjs'):null;
   let flashlightDisplay;
   if(flashlight){
    flashlightDisplay=await flashlight.checkFlashlight({call,evaluate,lookup,until,stable,shot,checkDialog});
    await expectChallenge(()=>input('AAAAAA'),'hell','flashlight');
    await flashlight.assertBlack({evaluate,lookup,stable});
    assert.match(await evaluate(lookup('#feedback')+'.textContent'),/已换一题/);
   }
   if(mode.id==='texture')await delay(2100);
   const previousAsset=privateLedger&&flashlight?(await ledger()).sha256:null;
   await expectChallenge(refreshText,level,mode.id,true);
   assert.deepEqual(await checkDialog(),dialogSize,'stable frame after replacement: '+mode.id);
   if(mode.id==='slide')assert.equal(await evaluate(lookup('#slide-range')+'.valueAsNumber'),0);
   if(flashlight){
    await flashlight.assertBlack({evaluate,lookup,stable});
    if(privateLedger)assert.notEqual((await ledger()).sha256,previousAsset,'fresh dot plates after replacement');
   }else assert.notEqual(await pixels(),before,'fresh image after replacement');
   if(privateLedger){const a=await ledger();await input(mode.id==='texture'?a.answer.toLowerCase():a.answer);await until('business accepted',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"'))}
   else {await input('AAAAAA');await until('wrong answer rejected and replaced',()=>evaluate('!!'+lookup('#sample[data-ready]')+'&&'+lookup('#feedback')+'.textContent.includes("已换一题")'));await evaluate('document.querySelector(".ec-dismiss").click()')}
   if(flashlight)await until('flashlight releases host scrolling',()=>evaluate(`!document.querySelector('dialog[open]') && getComputedStyle(document.documentElement).overflowY !== 'hidden'`));
   matrix.push({mode:mode.id,level,viewport:[width,height],refresh:true,serverResult:privateLedger?'correct+business accepted':'wrong rejected',flashlightDisplay});
  }
 }
 assert.equal(matrix.length,profiles.reduce((n,p)=>n+p.render_modes.length,0));
 const directHistorical=modes.find(mode=>mode.group==='historical').id;
 await nav('/play/text-recognition?level=hell&render_mode='+directHistorical+'&render_mode=r027&render_mode=relief&render_mode='+directHistorical+'&from=archive');
 await until('historical link entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 assert.deepEqual(await params(),[directHistorical]);
 assert.equal(await selected(),directHistorical);
 assert.equal(await evaluate('new URL(location.href).searchParams.get("from")'),'archive');
 await changeLevel('standard');
 assert.ok(await evaluate('!document.querySelector("#visual-settings").hidden&&!document.querySelector("#render-mode").disabled&&new URL(location.href).searchParams.get("render_mode")==="r027"&&!document.querySelector("iframe")'));
 await changeLevel('hell');
 assert.equal(await selected(),currentCandidate,'candidate selection must not leak back');
 // Display conditions are separate from the mode/profile matrix.
 const display=[];
 for(const [name,width,height,dpr,scale,reduced] of [['desktop',1280,800,1,1,false],['375',375,667,1,1,false],['narrow',320,568,1,1,false],['landscape',667,320,1,1,false],['high-dpr',375,667,3,1,false],['zoom',375,667,1,1.25,false],['reduced',375,667,1,1,true]]){
  await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:dpr,mobile:false});
  await call('Emulation.setPageScaleFactor',{pageScaleFactor:1});
  await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:reduced?'reduce':'no-preference'}]});
  await nav('/play/text-recognition?render_mode='+currentCandidate+'&level=hell');
  await until('display entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
  assert.equal(await selected(),currentCandidate);
  assert.ok(await evaluate(`(()=>{const a=document.querySelector('#preview-mode'),b=document.querySelector('#render-mode');return b.offsetWidth>0&&a.offsetWidth===b.offsetWidth&&a.offsetLeft===b.offsetLeft&&b.offsetHeight===a.offsetHeight&&document.documentElement.scrollWidth<=innerWidth})()`));
  if(name==='375'||name==='narrow')await shot('selection-'+name+'.png');
  await evaluate('document.querySelector(".epocha-entry").focus()');
  await call('Input.dispatchKeyEvent',{type:'keyDown',key:' ',code:'Space',windowsVirtualKeyCode:32});
  await call('Input.dispatchKeyEvent',{type:'keyUp',key:' ',code:'Space',windowsVirtualKeyCode:32});
  await until('display ready '+name,()=>exists('#sample[data-ready]'));
  await until('modal actually opened '+name,()=>evaluate('!!document.querySelector("dialog[open]")'));
  await call('Emulation.setPageScaleFactor',{pageScaleFactor:scale});
  await until('actual zoom '+name,()=>evaluate(`Math.abs(visualViewport.scale-${scale})<.01`));
  if(name==='desktop'){
    transitions.push(await evaluate(`(async()=>{const m=document.querySelector('dialog[open]'),trace=[];for(let i=0;i<12;i++){trace.push({time:performance.now(),opacity:Number(getComputedStyle(m).opacity),animations:m.getAnimations().map(a=>({state:a.playState,duration:a.effect.getTiming().duration}))});await new Promise(requestAnimationFrame)}return trace})()`));
    await writeFile(join(out,'transition-desktop-observed.png'),Buffer.from((await call('Page.captureScreenshot',{format:'png'})).data,'base64'));
  }
  await stable(true);
  assert.equal(await evaluate('new URL(document.querySelector("iframe").src).searchParams.get("render_mode")'),currentCandidate);
  assert.equal(await evaluate(lookup('#motion')+'.disabled'),true);
  const still=await pixels();await delay(220);assert.equal(await pixels(),still,currentCandidate+' must remain static: '+name);
  assert.ok(await evaluate(`(()=>{const m=document.querySelector('dialog[open]');return m.matches(':modal')&&getComputedStyle(m).backgroundColor==='rgb(255, 255, 255)'})()`));
  await checkDialog();
  await shot('final-'+name+'.png');
  await input('AAAAAA');await until('display error',()=>evaluate('!!'+lookup('#sample[data-ready]')+'&&'+lookup('#feedback')+'.textContent.includes("已换一题")'));
  await shot('error-'+name+'.png');
  await evaluate(lookup('#answer')+'.focus()');
  await call('Input.dispatchKeyEvent',{type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await call('Input.dispatchKeyEvent',{type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await until('focus restored',()=>evaluate('document.activeElement===document.querySelector(".epocha-entry")&&!document.querySelector("dialog[open]")'));
  display.push({name,mode:currentCandidate,presentation:'static',width,height,dpr,scale,reduced,modal:true,staticPixels:true,keyboardCancel:true,finalOpacity:1});
 }
 await call('Emulation.setPageScaleFactor',{pageScaleFactor:1});
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'no-preference'}]});
 // Historical animation remains a separate check from the current static candidate.
 await selectMode('r027','classic');
 await evaluate('document.querySelector(".epocha-entry").click()');
 await until('baseline motion',()=>exists('#sample[data-ready]'));
 const first=await pixels();await until('different animation frame',async()=>(await pixels())!==first);
 await evaluate(lookup('#motion')+'.click()');const paused=await pixels();await delay(440);assert.equal(await pixels(),paused);
 await evaluate(lookup('#motion')+'.click()');await until('resume',async()=>(await pixels())!==paused);
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});
 await delay(100);const still=await pixels();await delay(400);assert.equal(await pixels(),still);
 await input('AAAAAA');await until('wrong retry',()=>evaluate('!!'+lookup('#sample[data-ready]')+'&&'+lookup('#feedback')+'.textContent.includes("已换一题")'));
 if(!privateLedger){
  await closeText();
  await nav('/research');
  await until('research actual samples decoded',()=>evaluate('document.images.length>=3&&Array.from(document.images,i=>i.complete&&i.naturalWidth>0).every(Boolean)'));
  await until('measured research table',()=>evaluate('document.querySelectorAll("#metrics tbody tr").length>0'));
  await shot('research-public.png');
  await nav('/research/blind');
  await until('blind ready',()=>evaluate('!!document.querySelector("#consent")'));
  assert.equal(await evaluate('/relief|adaptive|r027|negative|classic|hell/.test(document.body.textContent)'),false);
  await evaluate('document.querySelector("#consent").click()');await until('blind enabled',()=>evaluate('!document.querySelector("#begin").disabled'));
  await evaluate('document.querySelector("#begin").click()');await until('anonymous image decoded',()=>evaluate('document.querySelector("#trial-image").complete&&document.querySelector("#trial-image").naturalWidth===264'));
  await shot('blind-public.png');
  await nav('/play/text-recognition?render_mode='+currentCandidate+'&level=hell');
  await until('public new entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
  await evaluate('document.querySelector(".epocha-entry").click()');
  await until('public reading checkpoint',()=>exists('#sample[data-ready]'));
  await stable(true);
  assert.equal(await evaluate('new URL(document.querySelector("iframe").src).searchParams.get("render_mode")'),currentCandidate);
  assert.equal(await evaluate(lookup('#motion')+'.disabled'),true);
  await writeFile(join(out,'public-prompt.png'),Buffer.from((await pixels()).split(',')[1],'base64'));
  if(!publicUI){
   console.log('PUBLIC_READING_CHECKPOINT='+join(out,'public-prompt.png'));
   const answer=await until('public reading input',()=>readFile(join(out,'public-answer.in'),'utf8').catch(()=>false),240000);
   await input(answer.trim());await until('public business accepted',()=>evaluate('document.querySelector("#hold-widget").dataset.verification==="accepted"'));
   await shot('public-verified.png');
  }
 }
 assert.ok(statuses.some(([p,s])=>p==='/api/redeem'&&s===400));
 assert.ok(statuses.some(([p,s])=>p==='/api/redeem'&&s===200));
 assert.ok(statuses.some(([p,s])=>p==='/api/demo/verify'&&s===200));
 assert.equal(exceptions.length,0);
 const report={platform:process.platform,base,currentCandidate,browser:await call('Browser.getVersion'),matrix,display,stability,transitions,entry:true,hold:true,materials:true,aliases:true,motion:true,historicalMotion:{mode:'r027',level:'classic',pause:true,resume:true,reduced:true},wrongAnswer:true,singleSelect:{keyboard:true,refresh:true,wrongRetry:true,levelReset:true,legacyLink:true},textRequests:requests,networkStatuses:statuses,privateFixture:!!privateLedger,humanTrials:'NOT_RUN',realMobile:'NOT_RUN'};
 if(publicUI){
  await writeFile(join(out,'public-ui.json'),JSON.stringify({...report,publicUI:'PASS',correctTextAnswer:'NOT_RUN'},null,2)+'\n');
  console.log('PASS Linux public UI: '+matrix.length+' catalog combinations, '+display.length+' display conditions, single-mode selection, refresh and wrong-answer retry. Correct text answer: NOT_RUN');
 }else{
  await writeFile(join(out,'result.json'),JSON.stringify({status:'PASS',...report},null,2)+'\n');
  console.log('PASS Linux browser: three original questions, archive, '+matrix.length+' catalog render/level combinations, '+currentCandidate+' static display conditions, single-mode dropdown, same mode on refresh and wrong answer, real redeem/business verification, classic r027 motion');
 }
}finally{ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150})}
