import '../linux-only.mjs';
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {readFile,writeFile,mkdtemp,rm} from 'node:fs/promises';
import {once} from 'node:events';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';

const [base,out]=process.argv.slice(2);
const profile=await mkdtemp(join(tmpdir(),'epocha-texture-gl-'));
const browser=spawn('chromium',['--headless','--no-sandbox','--disable-dev-shm-usage','--enable-unsafe-swiftshader','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
const exited=once(browser,'exit');let ws;
try {
  let port;
  for(let i=0;i<100&&!port;i++){port=await readFile(join(profile,'DevToolsActivePort'),'utf8').catch(()=>null);if(!port)await delay(100)}
  assert.ok(port);
  const tabs=await fetch('http://127.0.0.1:'+port.split('\n')[0]+'/json/list').then(r=>r.json());
  ws=new WebSocket(tabs.find(t=>t.type==='page').webSocketDebuggerUrl);await once(ws,'open');
  let seq=0;const pending=new Map();
  ws.addEventListener('message',({data})=>{const m=JSON.parse(data);if(m.id&&pending.has(m.id)){const p=pending.get(m.id);pending.delete(m.id);m.error?p.reject(Error(m.error.message)):p.resolve(m.result)}});
  const call=(method,params={})=>new Promise((resolve,reject)=>{const id=++seq;pending.set(id,{resolve,reject});ws.send(JSON.stringify({id,method,params}))});
  const evaluate=async expression=>{const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value};
  await call('Page.enable');
  await call('Page.navigate',{url:base+'/fixture'});
  for(let i=0;i<100;i++){if(await evaluate('!!globalThis.fixtureReady'))break;await delay(50)}
  const report={platform:process.platform,browser:await call('Browser.getVersion'),levels:{},human_readability:'NOT_RUN',real_mobile:'NOT_RUN'};
  for(const level of ['classic','easy','standard','enhanced','hell']){
    const capture=await evaluate(`(async()=>{
      const canvas=document.querySelector('canvas'), image=new Image();
      image.src='/atlas?level=${level}';await image.decode();
      const player=texturePlayback.mount(canvas,image), gl=canvas.getContext('webgl');
      const attributes=gl.getContextAttributes(), frames=[], times=[];
      let first,previous=-1,callbacks=0,decoded=0;
      await new Promise(resolve=>{
        function tick(now){
          if(first===undefined)first=now;
          const elapsed=now-first,index=texturePlayback.frameAt(elapsed);
          player.paint(elapsed,false);callbacks++;
          if(index!==previous&&frames.length<31){
            const rgba=new Uint8Array(264*96*4);gl.readPixels(0,0,264,96,gl.RGBA,gl.UNSIGNED_BYTE,rgba);
            const bytes=new Uint8Array(264*96);for(let y=0;y<96;y++)for(let x=0;x<264;x++)bytes[y*264+x]=rgba[((95-y)*264+x)*4];
            frames.push({index,bytes:Array.from(bytes)});times.push(elapsed);previous=index;
          }
          if(elapsed<2400)requestAnimationFrame(tick);else{decoded=elapsed;resolve()}
        }requestAnimationFrame(tick);
      });
      player.paint(0,true);
      const hidden=new Uint8Array(264*96*4);gl.readPixels(0,0,264,96,gl.RGBA,gl.UNSIGNED_BYTE,hidden);
      const pausedHidden=hidden.every(v=>v===0);
      player.dispose();
      return {attributes,frames,times,pausedHidden,callbackFPS:callbacks/decoded*1000,renderer:gl.getParameter(gl.RENDERER)};
    })()`);
    assert.equal(capture.attributes.preserveDrawingBuffer,false);
    assert.equal(capture.pausedHidden,true);
    assert.equal(capture.frames.length,31);
    assert.deepEqual(capture.frames.map(f=>f.index),Array.from({length:31},(_,i)=>i),'no dropped output frames in sampled interval');
    capture.distinctFrameFPS=30000/(capture.times.at(-1)-capture.times[0]);
    assert.ok(capture.callbackFPS>=30&&capture.callbackFPS<=75,'actual callback FPS');
    const atlasJSON=await fetch(base+'/pixels?level='+level).then(r=>r.json());
    for(const frame of capture.frames){
      assert.equal(Buffer.compare(Buffer.from(frame.bytes),Buffer.from(atlasJSON[frame.index],"base64")),0,'shader output must exactly match server composited pixels');
    }
    await writeFile(join(out,level+'-browser-frames.bin'),Buffer.concat(capture.frames.map(f=>Buffer.from(f.bytes))));
    report.levels[level]={...capture,frames:capture.frames.map(f=>({index:f.index}))};
  }
  await writeFile(join(out,'webgl.json'),JSON.stringify(report,null,2)+'\n');
  console.log('PASS real Linux WebGL: five levels, 31 frames/level equal to server pixels, buffer discarded, pause hidden, callback FPS measured. Human readability NOT_RUN.');
} finally {
  ws?.close();if(browser.exitCode===null)browser.kill('SIGTERM');await exited;
  await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:150});
}
