import '../linux-only.mjs';
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,writeFile,mkdtemp,mkdir,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';

const [base,out,mode='disabled']=process.argv.slice(2);
assert.ok(base&&out);assert.equal(new URL(base).protocol,'https:');
assert.ok(['disabled','enabled','shader-failure','upload-failure'].includes(mode));
await mkdir(out,{recursive:true});
const profile=await mkdtemp(join(tmpdir(),'epocha-r0423-public-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage',
 ...(mode==='disabled'?['--disable-webgl']:['--enable-unsafe-swiftshader']),
 '--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
const report={platform:process.platform,candidate:'r042.3',mode,status:'FAIL',challengeStatuses:[],exceptions:[]};
async function until(label,fn,ms=30000){const end=Date.now()+ms;do{const value=await fn();if(value)return value;await delay(60)}while(Date.now()<end);throw Error('Timed out: '+label)}
try {
 const settings=await until('browser port',()=>readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>false));
 const tabs=await fetch('http://127.0.0.1:'+settings.split('\n')[0]+'/json/list').then(r=>r.json());
 ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
 let seq=0,lastChallengeRequest;const pending=new Map();
 ws.addEventListener('message',({data})=>{const m=JSON.parse(data);
  if(m.method==='Runtime.exceptionThrown')report.exceptions.push(m.params.exceptionDetails.text);
  if(m.method==='Network.responseReceived'&&m.params.response.url===base+'/api/challenge'){
   report.challengeStatuses.push(m.params.response.status);lastChallengeRequest=m.params.requestId;
  }
  if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}
 });
 const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
 const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value};
 const doc='document.querySelector("iframe")?.contentDocument';
 const element=s=>`${doc}?.querySelector(${JSON.stringify(s)})`;
 const state=()=>evaluate(`(()=>{const d=${doc},c=d?.querySelector('#sample');return {ready:c?.dataset.ready,backend:c?.dataset.playbackBackend,feedback:d?.querySelector('#feedback')?.textContent,inputDisabled:d?.querySelector('#answer')?.disabled}})()`);
 await call('Page.enable');await call('Runtime.enable');await call('Network.enable',{maxTotalBufferSize:30000000,maxResourceBufferSize:12000000});
 report.browser=await call('Browser.getVersion');
 if(mode==='shader-failure'||mode==='upload-failure')await call('Page.addScriptToEvaluateOnNewDocument',{source:mode==='shader-failure'
  ?'WebGLRenderingContext.prototype.getShaderParameter=function(){return false}'
  :'WebGLRenderingContext.prototype.texImage2D=function(){throw Error("injected upload failure")}'});
 await call('Page.navigate',{url:base+'/play/text-recognition?level=hell&render_mode=texture'});
 await until('entry',()=>evaluate('!!document.querySelector(".epocha-entry")'));
 await evaluate('document.querySelector(".epocha-entry").click()');
 await until('loaded or failed',async()=>{const s=await state();return s.ready||s.feedback?.includes('失败')});
 report.initial=await state();
 assert.equal(report.initial.ready,'true',JSON.stringify(report.initial));
 assert.equal(report.initial.inputDisabled,false);
 assert.equal(report.initial.backend,mode==='enabled'?'webgl':'2d');
 const response=await call('Network.getResponseBody',{requestId:lastChallengeRequest});
 const challenge=JSON.parse(response.base64Encoded?Buffer.from(response.body,'base64').toString():response.body);
 const images=[challenge.image,...challenge.texture_images],frameCount=challenge.texture_frames;
 assert.equal(frameCount,750);assert.equal(images.length,47);
 report.frameCount=frameCount;report.chunkCount=images.length;
 // Read public composited images only. Never write tokens or private answers.
 report.exactFrames=await evaluate(`(async()=>{
  const d=${doc},w=d.defaultView,images=[];
  for(const data of ${JSON.stringify(images)}){const image=new w.Image();image.src='data:image/png;base64,'+data;await image.decode();images.push(image)}
  const surface=d.createElement('canvas');surface.width=264;surface.height=96;
  const player=w.texturePlayback.mount(surface,images,${frameCount}),canvas=player.canvas,gl=canvas.getContext('webgl');
  const reference=d.createElement('canvas');reference.width=264;reference.height=96;
  const ctx=reference.getContext('2d');ctx.imageSmoothingEnabled=false;
  let matched=0;
  try{for(let index=0;index<${frameCount};index++){
   player.paint(index*1000/30+.01,false);
   ctx.clearRect(0,0,264,96);ctx.drawImage(images[Math.floor(index/16)],index%4*264,Math.floor(index%16/4)*96,264,96,0,0,264,96);
   const expected=ctx.getImageData(0,0,264,96).data;
   const actual=gl?new Uint8Array(expected.length):canvas.getContext('2d').getImageData(0,0,264,96).data;
   if(gl)gl.readPixels(0,0,264,96,gl.RGBA,gl.UNSIGNED_BYTE,actual);
   for(let y=0;y<96;y++)for(let x=0;x<264;x++)for(let channel=0;channel<4;channel++){
    if(actual[((gl?95-y:y)*264+x)*4+channel]!==expected[(y*264+x)*4+channel])throw Error('Frame pixel mismatch: '+index);
   }matched++;
  }
  player.paint(${frameCount}*1000/30+.01,false);
  const end=gl?new Uint8Array(264*96*4):canvas.getContext('2d').getImageData(0,0,264,96).data;
  if(gl)gl.readPixels(0,0,264,96,gl.RGBA,gl.UNSIGNED_BYTE,end);
  if(end.some((v,i)=>i%4===3&&v!==0))throw Error('Noncyclic playback did not clear at end');
  return matched}finally{player.dispose()}
 })()`);
 assert.equal(report.exactFrames,frameCount);report.endOfSequenceClears='PASS';
 const pixels=()=>evaluate(`(async()=>{const c=${element('#sample')},w=c.ownerDocument.defaultView;return await new Promise(resolve=>w.requestAnimationFrame(()=>{const gl=c.getContext('webgl');let bytes;if(gl){bytes=new Uint8Array(c.width*c.height*4);gl.readPixels(0,0,c.width,c.height,gl.RGBA,gl.UNSIGNED_BYTE,bytes)}else{bytes=c.getContext('2d').getImageData(0,0,c.width,c.height).data}resolve({visible:bytes.some((v,i)=>i%4===3&&v!==0),colors:Array.from(new Set(Array.from(bytes).filter((_,i)=>i%4===0))).sort((a,b)=>a-b),signature:Array.from(bytes).join(',')})}))})()`);
 const first=await pixels();await delay(120);const next=await pixels();
 assert.equal(first.visible,true);assert.deepEqual(first.colors,[131,205]);assert.notEqual(first.signature,next.signature);
 await evaluate(element('#motion')+'.click()');assert.equal((await pixels()).visible,false);
 await evaluate(element('#motion')+'.click()');assert.equal((await pixels()).visible,true);
 report.animation=report.pause=report.resume='PASS';
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});
 await until('reduced motion hides',async()=>!(await pixels()).visible);
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'no-preference'}]});
 await until('motion resumes',async()=>(await pixels()).visible);report.reducedMotion='PASS';
 await delay(2100);
 await evaluate(`globalThis.previousTextureCanvas=${element('#sample')};${element('#refresh')}.click()`);
 await until('replacement ready',async()=>{const s=await state();return s.ready&&report.challengeStatuses.length===2});
 assert.equal(await evaluate(element('#sample')+'!==globalThis.previousTextureCanvas'),true);
 assert.equal((await pixels()).visible,true);report.refresh='PASS';
 const shot=await call('Page.captureScreenshot',{format:'png'});await writeFile(join(out,mode+'.png'),Buffer.from(shot.data,'base64'));
 assert.deepEqual(report.challengeStatuses,[200,200]);assert.deepEqual(report.exceptions,[]);
 report.status='PASS';console.log(JSON.stringify(report));
} catch(error) {report.error=error.message;console.error(error);process.exitCode=1}
finally {
 await writeFile(join(out,mode+'.json'),JSON.stringify(report,null,2)+'\n');
 ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;
 await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150});
}
