import './linux-only.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';
function fixture() {
 const frames=[];let clears=0;
 const ctx={createImageData:(w,h)=>({data:new Uint8ClampedArray(w*h*4)}),putImageData(image){frames.push(image.data.slice())},clearRect(){clears++}};
 const canvas={width:264,height:96,getContext(type){assert.equal(type,'2d');return ctx}};
 const context=vm.createContext({Uint8Array,DataView,TextDecoder});
 vm.runInContext(readFileSync(new URL('./web/texture-playback.js',import.meta.url),'utf8'),context);
 return {canvas,ctx,frames,playback:context.texturePlayback,clears:()=>clears};
}
test('Texture bitset: MSB order, exact RGB hard 2x2 pixels, 30FPS, loop, hidden and dispose',()=>{
 const f=fixture(),bits=new Uint8Array(60*792);bits[0]=128;bits[792]=64;
 const p=f.playback.mount(f.canvas,bits,60);
 p.paint(0,false);assert.deepEqual([...f.frames[0].slice(0,12)],[226,224,216,255,226,224,216,255,80,88,96,255]);
 assert.deepEqual([...f.frames[0].slice(264*4,264*4+8)],[226,224,216,255,226,224,216,255]);
 p.paint(10,false);assert.equal(f.frames.length,1);
 p.paint(34,false);assert.equal(f.frames.length,2);assert.equal(f.frames.at(-1)[0],80);
 p.paint(2000,false);assert.equal(f.frames.at(-1)[0],226);
 p.paint(0,true);assert.equal(f.clears(),1);
 p.paint(0,false);assert.equal(f.frames.length,4);
 p.dispose();p.dispose();p.paint(34,false);assert.equal(f.clears(),2);assert.equal(f.frames.length,4);
 assert.equal(f.ctx.imageSmoothingEnabled,false);
});
test('Texture rejects malformed/truncated bitstreams and dimensions',()=>{
 const f=fixture();assert.throws(()=>f.playback.decode(new Uint8Array(4)));
 const meta=new TextEncoder().encode(JSON.stringify({render_mode:'texture',renderer_version:'r042.5',texture_frames:60,mime:f.playback.mime}));
 const bytes=new Uint8Array(12+meta.length+60*792);bytes.set(new TextEncoder().encode('EPTX01\r\n'));
 new DataView(bytes.buffer).setUint32(8,meta.length,true);bytes.set(meta,12);
 assert.equal(f.playback.decode(bytes).texture_bits.length,60*792);
 assert.throws(()=>f.playback.decode(bytes.subarray(0,bytes.length-1)));
 new DataView(bytes.buffer).setUint32(8,9000,true);assert.throws(()=>f.playback.decode(bytes));
 assert.throws(()=>f.playback.mount(f.canvas,new Uint8Array(10),60));
 assert.throws(()=>f.playback.mount({...f.canvas,width:320},new Uint8Array(60*792),60));
 assert.throws(()=>f.playback.mount({...f.canvas,getContext:()=>null},new Uint8Array(60*792),60),/Texture drawing unavailable/);
});
