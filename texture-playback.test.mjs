import './linux-only.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';

test('Texture WebGL: real shader contract, no interpolation, hidden pause, cleanup',()=>{
 const calls=[];
 const gl=new Proxy({getShaderParameter:()=>true,getProgramParameter:()=>true,getAttribLocation:()=>0,getUniformLocation:()=>({}),getError:()=>0,NO_ERROR:0},{get(o,k){if(k in o)return o[k];if(k.toUpperCase()===k)return k;return (...args)=>{calls.push([k,...args]);return {}}}});
 const canvas={width:264,height:96,getContext(type,options){assert.equal(type,'webgl');assert.equal(options.preserveDrawingBuffer,false);assert.equal(options.antialias,false);return gl}};
 const context=vm.createContext({Float32Array});
 vm.runInContext(readFileSync(new URL('./web/texture-playback.js',import.meta.url),'utf8'),context);
 const playback=context.texturePlayback;
 assert.equal(playback.version,'r042.3');
 assert.equal(playback.frameAt(1000),30);assert.equal(playback.frameAt(2000),60);
 const player=playback.mount(canvas,{});
 player.paint(34,false);assert.equal(calls.filter(c=>c[0]==='drawArrays').length,1);
 player.paint(35,true);assert.equal(calls.filter(c=>c[0]==='drawArrays').length,1);
 assert.ok(calls.some(c=>c[0]==='clear'));
 player.dispose();player.dispose();player.paint(67,false);
 assert.equal(calls.filter(c=>c[0]==='deleteTexture').length,1);
 assert.equal(calls.filter(c=>c[0]==='drawArrays').length,1);
 assert.equal(player.canvas,canvas);assert.equal(player.backend,'webgl');
});

for (const failure of ['unavailable','context-throws','shader','upload']) {
 test('Texture Canvas 2D compatibility after WebGL '+failure,()=>{
  const calls=[],atlas={naturalWidth:1056,naturalHeight:1440};
  const ctx={clearRect(...args){calls.push(['clear',...args])},drawImage(...args){calls.push(['draw',...args])}};
  const replacement={width:264,height:96,getContext(type){assert.equal(type,'2d');return ctx}};
  const gl=new Proxy({getShaderParameter:()=>failure!=='shader',getProgramParameter:()=>true,getAttribLocation:()=>0,getUniformLocation:()=>({}),getError:()=>failure==='upload'?1285:0,NO_ERROR:0},{get(o,k){if(k in o)return o[k];if(k.toUpperCase()===k)return k;return ()=>({})}});
  let replaced=0;
  const canvas={width:264,height:96,getContext(type){assert.equal(type,'webgl');if(failure==='context-throws')throw Error('disabled');return failure==='unavailable'?null:gl},cloneNode(){return replacement},replaceWith(node){assert.equal(node,replacement);replaced++}};
  const context=vm.createContext({Float32Array});
  vm.runInContext(readFileSync(new URL('./web/texture-playback.js',import.meta.url),'utf8'),context);
  const player=context.texturePlayback.mount(canvas,atlas);
  assert.equal(player.canvas,replacement);assert.equal(replaced,1);assert.equal(player.backend,'2d');
  assert.equal(ctx.imageSmoothingEnabled,false);
  for (const [ms,index] of [[0,0],[34,1],[1999,59]]) {
   player.paint(ms,false);
   assert.deepEqual(calls.at(-1),['draw',atlas,index%4*264,Math.floor(index/4)*96,264,96,0,0,264,96]);
  }
  const count=calls.filter(c=>c[0]==='draw').length;
	player.paint(2000,false);assert.equal(calls.at(-1)[0],'clear');
  player.paint(35,true);assert.equal(calls.at(-1)[0],'clear');
  player.dispose();player.dispose();player.paint(67,false);
  assert.equal(calls.filter(c=>c[0]==='draw').length,count);
  assert.equal(calls.at(-1)[0],'clear');
 });
}

test('Texture explains failure when neither drawing backend is available',()=>{
 const canvas={getContext:()=>null,cloneNode(){return this},replaceWith(){}};
 const context=vm.createContext({Float32Array});
 vm.runInContext(readFileSync(new URL('./web/texture-playback.js',import.meta.url),'utf8'),context);
 assert.throws(()=>context.texturePlayback.mount(canvas,{}),/Texture drawing unavailable/);
});

test('Texture switches independent chunks and clears instead of looping',()=>{
 const calls=[],chunks=[{},{}];
 const ctx={clearRect(){calls.push('clear')},drawImage(image){calls.push(image)}};
 const replacement={width:264,height:96,getContext:()=>ctx};
 const canvas={getContext:()=>null,cloneNode:()=>replacement,replaceWith(){}};
 const context=vm.createContext({Float32Array});
 vm.runInContext(readFileSync(new URL('./web/texture-playback.js',import.meta.url),'utf8'),context);
 const player=context.texturePlayback.mount(canvas,chunks,32);
 player.paint(0,false);assert.equal(calls.at(-1),chunks[0]);
 player.paint(534,false);assert.equal(calls.at(-1),chunks[1]);
 player.paint(1067,false);assert.equal(calls.at(-1),'clear');
});
