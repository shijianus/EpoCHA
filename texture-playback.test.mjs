import './linux-only.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';

test('Texture WebGL: real shader contract, no interpolation, hidden pause, cleanup',()=>{
 const calls=[];
 const gl=new Proxy({getShaderParameter:()=>true,getProgramParameter:()=>true,getAttribLocation:()=>0,getUniformLocation:()=>({})},{get(o,k){if(k in o)return o[k];if(k.toUpperCase()===k)return k;return (...args)=>{calls.push([k,...args]);return {}}}});
 const canvas={width:264,height:96,getContext(type,options){assert.equal(type,'webgl');assert.equal(options.preserveDrawingBuffer,false);assert.equal(options.antialias,false);return gl}};
 const context=vm.createContext({Float32Array});
 vm.runInContext(readFileSync(new URL('./web/texture-playback.js',import.meta.url),'utf8'),context);
 const playback=context.texturePlayback;
 assert.equal(playback.version,'r042.1');
 assert.equal(playback.frameAt(1000),30);assert.equal(playback.frameAt(2000),0);
 const player=playback.mount(canvas,{});
 player.paint(34,false);assert.equal(calls.filter(c=>c[0]==='drawArrays').length,1);
 player.paint(35,true);assert.equal(calls.filter(c=>c[0]==='drawArrays').length,1);
 assert.ok(calls.some(c=>c[0]==='clear'));
 player.dispose();player.dispose();player.paint(67,false);
 assert.equal(calls.filter(c=>c[0]==='deleteTexture').length,1);
 assert.equal(calls.filter(c=>c[0]==='drawArrays').length,1);
 assert.throws(()=>playback.mount({getContext:()=>null},{}));
});
