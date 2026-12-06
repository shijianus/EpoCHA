import {mkdir,writeFile} from 'node:fs/promises';
import {strict as assert} from 'node:assert';

const base=process.env.PREVIEW_URL;
assert(base?.startsWith('https://'),'PREVIEW_URL must be the public HTTPS URL');
const out=new URL('../evidence/',import.meta.url);
await mkdir(out,{recursive:true});
const ws=new WebSocket('ws://127.0.0.1:9223/session');
await new Promise((resolve,reject)=>{ws.addEventListener('open',resolve,{once:true});ws.addEventListener('error',reject,{once:true});});
let id=0;const pending=new Map();
ws.addEventListener('message',event=>{const p=JSON.parse(event.data);const q=pending.get(p.id);if(!q)return;pending.delete(p.id);clearTimeout(q.timer);if(p.type==='error')q.reject(Error(p.error+': '+p.message));else q.resolve(p.result);});
function cmd(method,params={}){return new Promise((resolve,reject)=>{const n=++id;const timer=setTimeout(()=>{pending.delete(n);reject(Error(method+' timeout'));},20000);pending.set(n,{resolve,reject,timer});ws.send(JSON.stringify({id:n,method,params}));});}
const results=[];
let context;
async function evaluate(expression){const r=await cmd('script.evaluate',{expression,target:{context},awaitPromise:true});if(r.type==='exception')throw Error(JSON.stringify(r.exceptionDetails));return r.result?.value;}
async function value(expression){return JSON.parse(await evaluate(`JSON.stringify(${expression})`));}
async function check(name,expression){assert.equal(await evaluate(expression),true,name);results.push({name,status:'PASS'});}
async function until(expression){for(let i=0;i<40;i++){if(await evaluate(expression))return;await new Promise(r=>setTimeout(r,80));}throw Error('condition timeout: '+expression);}
async function click(id){const r=await value(`(()=>{const e=document.getElementById(${JSON.stringify(id)});e.scrollIntoView({block:'nearest'});const r=e.getBoundingClientRect();return {x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})()`);await cmd('input.performActions',{context,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:[{type:'pointerMove',x:r.x,y:r.y,duration:0},{type:'pointerDown',button:0},{type:'pointerUp',button:0}]}]});}
async function pointerHold(duration){const r=await value(`(()=>{const r=document.getElementById('hold').getBoundingClientRect();return {x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})()`);await cmd('input.performActions',{context,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:[{type:'pointerMove',x:r.x,y:r.y,duration:0},{type:'pointerDown',button:0},{type:'pause',duration},{type:'pointerUp',button:0}]}]});}
async function keyHold(key,duration=0){await cmd('input.performActions',{context,actions:[{type:'key',id:'keyboard',actions:[{type:'keyDown',value:key},{type:'pause',duration},{type:'keyUp',value:key}]}]});}
async function shot(name){const r=await cmd('browsingContext.captureScreenshot',{context,origin:'document'});await writeFile(new URL(name+'.png',out),Buffer.from(r.data,'base64'));}
try{
  const session=await cmd('session.new',{capabilities:{alwaysMatch:{}}});
  ({context}=await cmd('browsingContext.create',{type:'tab'}));
  for(const width of [1280,375]){
    await cmd('browsingContext.setViewport',{context,viewport:{width,height:width===375?667:900},devicePixelRatio:1});
    await cmd('browsingContext.navigate',{context,url:base,wait:'complete'});
    await check(`${width} correct build`,"document.querySelector('meta[name=application-name]').content==='epocha-foundation-20261129'");
    await shot(`firefox-${width}-entry`);
    await click('entry');
    await until("document.getElementById('challenge').getAnimations().length===0");
    await check(`${width} opened and focused`,"!document.getElementById('challenge').hidden&&document.activeElement.id==='hold'");
    await check(`${width} confirm disabled`,"document.getElementById('verify').disabled");
    await check(`${width} no horizontal overflow`,"document.documentElement.scrollWidth<=innerWidth");
    await check(`${width} controls at least 44px`,"[...document.querySelectorAll('button')].filter(e=>e.getClientRects().length).every(e=>{const r=e.getBoundingClientRect();return r.width>=44&&r.height>=44})");
    if(width===375)await check('375 confirm visible without scrolling',"document.getElementById('verify').getBoundingClientRect().bottom<=innerHeight");
    await shot(`firefox-${width}-panel`);
    await pointerHold(120);
    await check(`${width} early release cancelled`,"document.getElementById('stage').dataset.state==='ready'&&document.getElementById('verify').disabled");
    await pointerHold(1400);
    await check(`${width} full pointer hold selected`,"document.getElementById('stage').dataset.state==='selected'&&!document.getElementById('verify').disabled");
    await shot(`firefox-${width}-selected`);
    await click('verify');
    await check(`${width} completion`,"!document.getElementById('completed').hidden&&document.getElementById('challenge').hidden");
    await shot(`firefox-${width}-complete`);
    await click('again');
    await keyHold(' ',1400);
    await check(`${width} keyboard hold`,"!document.getElementById('verify').disabled");
    await click('reset');
    await check(`${width} reset`,"document.getElementById('verify').disabled");
    await keyHold('\uE00C');
    await check(`${width} Escape and focus return`,"document.getElementById('challenge').hidden&&document.activeElement.id==='entry'");
    await click('theme');await click('language');await click('entry');
    await until("document.getElementById('challenge').getAnimations().length===0");
    await check(`${width} English and dark`,"document.documentElement.lang==='en'&&document.documentElement.dataset.theme==='dark'&&document.querySelector('h1').textContent==='Hello, human.'");
    await check(`${width} no stored data`,"localStorage.length===0&&sessionStorage.length===0&&document.cookie===''");
    await shot(`firefox-${width}-dark-en`);
  }
  await writeFile(new URL('browser-check.json',out),JSON.stringify({url:base,browser:session.capabilities,results,physicalMobile:'NOT_RUN',screenReader:'NOT_RUN'},null,2));
  console.log(JSON.stringify({browser:session.capabilities.browserName,version:session.capabilities.browserVersion,checks:results.length,result:'PASS'}));
}catch(error){await writeFile(new URL('browser-failure.json',out),JSON.stringify({error:String(error),results},null,2));throw error;}
finally{try{if(context)await cmd('browsingContext.close',{context});await cmd('session.end');}finally{ws.close();}}
import './linux-only.mjs';
