import {mkdir,readFile,writeFile} from 'node:fs/promises';
// Historical R002 bank harness. Its selector-based /play UI was rejected and is no longer served.
// Current R003 entry acceptance is check-entry.sh; do not count this historical suite as rerun.
import {createHmac,timingSafeEqual} from 'node:crypto';
import {execFileSync} from 'node:child_process';
import {strict as assert} from 'node:assert';

const base=process.env.PREVIEW_URL;
assert(base?.startsWith('https://'));
const out=new URL('../evidence/api-browser/',import.meta.url);await mkdir(out,{recursive:true});
const cfg=JSON.parse(await readFile(new URL('../private/config.json',import.meta.url),'utf8'));
const master=Buffer.from(cfg.master,'base64url');
const ws=new WebSocket('ws://127.0.0.1:9223/session');
await new Promise((resolve,reject)=>{ws.addEventListener('open',resolve,{once:true});ws.addEventListener('error',reject,{once:true})});
let serial=0;const pending=new Map();const results=[];const errors=[];
ws.addEventListener('message',event=>{const p=JSON.parse(event.data);if(p.method==='log.entryAdded'&&p.params.level==='error')errors.push(p.params.text);const t=pending.get(p.id);if(!t)return;pending.delete(p.id);clearTimeout(t.timer);if(p.type==='error')t.reject(Error(p.error+': '+p.message));else t.resolve(p.result)});
function cmd(method,params={}){return new Promise((resolve,reject)=>{const id=++serial;const timer=setTimeout(()=>{pending.delete(id);reject(Error(method+' timeout'))},30000);pending.set(id,{resolve,reject,timer});ws.send(JSON.stringify({id,method,params}))})}
let top,ctx;
async function evaluate(expression,context=ctx){const r=await cmd('script.evaluate',{expression,target:{context},awaitPromise:true});if(r.type==='exception')throw Error(r.exceptionDetails.text);return r.result?.value}
async function value(expression,context=ctx){return JSON.parse(await evaluate(`JSON.stringify(${expression})`,context))}
async function until(expression,context=ctx,ms=20000){const end=Date.now()+ms;while(Date.now()<end){if(await evaluate(expression,context))return;await new Promise(r=>setTimeout(r,100))}throw Error('Condition timeout: '+expression)}
async function check(name,expression,context=ctx){assert.equal(await evaluate(expression,context),true,name);results.push({name,status:'PASS'})}
async function click(selector,context=ctx){const p=await value(`(()=>{const e=document.querySelector(${JSON.stringify(selector)});e.scrollIntoView({block:'nearest'});const r=e.getBoundingClientRect();return {x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})()`,context);await cmd('input.performActions',{context,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:[{type:'pointerMove',x:p.x,y:p.y,duration:0},{type:'pointerDown',button:0},{type:'pointerUp',button:0}]}]})}
async function pointer(down,context=ctx){const p=await value(`(()=>{const r=document.getElementById('hold-button').getBoundingClientRect();return{x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})()`,context);await cmd('input.performActions',{context,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:down?[{type:'pointerMove',x:p.x,y:p.y,duration:0},{type:'pointerDown',button:0}]:[{type:'pointerUp',button:0}]}]})}
async function key(k,down=true){await cmd('input.performActions',{context:ctx,actions:[{type:'key',id:'keyboard',actions:[{type:down?'keyDown':'keyUp',value:k}]}]})}
async function shot(name){const r=await cmd('browsingContext.captureScreenshot',{context:top,origin:'viewport'});await writeFile(new URL(name+'.png',out),Buffer.from(r.data,'base64'))}
async function navigate(path){ctx=top;await cmd('browsingContext.navigate',{context:top,url:base+path,wait:'complete'});}
async function open(){await until("document.querySelector('.epocha-entry')!==null",top);await click('.epocha-entry',top);for(let i=0;i<100;i++){const tree=await cmd('browsingContext.getTree',{root:top,maxDepth:1});const child=tree.contexts[0].children?.[0];if(child?.url.startsWith(base+'/frame')){ctx=child.context;try{if(await evaluate("document.querySelector('#task')&&!document.querySelector('#task').hidden",ctx))return}catch{}}await new Promise(r=>setTimeout(r,100))}throw Error('iframe not ready')}
function answerFor(challenge){const c=JSON.parse(Buffer.from(challenge.challenge.split('.')[0],'base64url'));const digest=Buffer.from(execFileSync('python3',['-c','import sqlite3,sys; c=sqlite3.connect("file:"+sys.argv[1]+"?mode=ro",uri=True); r=c.execute("select verifier from challenges where id=?",(sys.argv[2],)).fetchone(); print(r[0].hex())',new URL('../data/api.db',import.meta.url).pathname,c.i],{encoding:'utf8'}).trim(),'hex');const key=createHmac('sha256',master).update('epocha-api-v1/answer').digest();let answer=null;for(let n=0;n<6**challenge.rows;n++){let v=n;const a=[];for(let j=0;j<challenge.rows;j++){a.push(v%6);v=Math.floor(v/6)}const h=createHmac('sha256',key).update(c.i+':'+a.join(',')).digest();if(timingSafeEqual(h,digest)){answer=a;break}}assert(answer,'test-only private verifier must match');return answer;}
async function completeBusiness(name){await until("!document.getElementById('submit').disabled");await click('#submit');ctx=top;await until("document.querySelector('.epocha-entry').classList.contains('epocha-verified')",top);await click('#business-submit',top);await until("document.getElementById('business-status').textContent.startsWith('提交成功')",top);results.push({name,status:'PASS'});}
try{
  const session=await cmd('session.new',{capabilities:{alwaysMatch:{}}});({context:top}=await cmd('browsingContext.create',{type:'tab'}));ctx=top;
  await cmd('session.subscribe',{events:['log.entryAdded'],contexts:[top]});
  await cmd('script.addPreloadScript',{functionDeclaration:"() => { const original=window.fetch; window.fetch=async(...args)=>{const r=await original(...args);if(String(args[0]).endsWith('/api/challenge')&&r.ok){window.__qaChallenge=await r.clone().json()}return r}; }",contexts:[top]});
  const catalog=await (await fetch(base+'/api/catalog')).json();
  for(const level of catalog.levels)assert(level.count>=11);
  for(const width of [1280,375]){
    await cmd('browsingContext.setViewport',{context:top,viewport:{width,height:width===375?667:900},devicePixelRatio:1});
    await navigate('/materials');await until("document.querySelectorAll('.question-card').length===13",top);await check(`${width} catalog correct counts`,"document.querySelectorAll('.level-tabs button').length===3",top);await check(`${width} catalog no overflow`,"document.documentElement.scrollWidth<=innerWidth",top);await shot(`${width}-catalog`);
    await navigate('/play');await open();await check(`${width} shared frame route`,"location.pathname==='/frame'");await shot(`${width}-entry`);await completeBusiness(`${width} entry API to siteverify`);
    await navigate('/play?type=hold');await open();await pointer(true);await until("document.getElementById('hold-progress').value>15");await pointer(false);const p=await evaluate("document.getElementById('hold-progress').value");await new Promise(r=>setTimeout(r,800));assert((await evaluate("document.getElementById('hold-progress').value"))<p,'release retreats');results.push({name:`${width} hold release retreats`,status:'PASS'});await pointer(true);await until("document.getElementById('hold-progress').value===100",ctx,22000);await new Promise(r=>setTimeout(r,1000));await pointer(false);await check(`${width} completed hold latches`,"document.getElementById('hold-progress').value===100");await shot(`${width}-hold-complete`);await completeBusiness(`${width} hold API to siteverify`);
    const levels=width===1280?['easy','standard','enhanced']:['easy'];
    for(const level of levels){for(const item of catalog.types.filter(t=>t.interaction==='choices')){
      await navigate('/play?'+new URLSearchParams({type:item.id,level}));await open();await check(`${width} ${level} ${item.id} rows`,`document.querySelectorAll('.row-answer').length===${catalog.levels.find(l=>l.id===level).rows}`);await check(`${width} ${level} ${item.id} no overflow`,"document.documentElement.scrollWidth<=innerWidth");
      let q=await value('window.__qaChallenge');assert(q,'instrumentation must observe issued DTO');const choices=answerFor(q);for(let r=0;r<choices.length;r++)await click(`.row-answer:nth-child(${r+1}) .choice:nth-child(${choices[r]+1})`);
      if(level==='easy')await shot(`${width}-${item.id}`);await completeBusiness(`${width} ${level} ${item.id} full API flow`);
    }}
    await navigate('/play?mode=accessible');await open();await check(`${width} accessible no visual requirement`,"document.querySelectorAll('canvas,img,audio').length===0");const q=await value('window.__qaChallenge');const choices=q.text.map(row=>row.indexOf(String(Math.max(...row.map(Number)))));for(let row=0;row<choices.length;row++){const sel=`.row-answer:nth-child(${row+1}) .choice:nth-child(${choices[row]+1})`;await evaluate(`document.querySelector(${JSON.stringify(sel)}).focus()`);await key(' ');await key(' ',false)}await shot(`${width}-accessible`);await completeBusiness(`${width} accessible keyboard full API flow`);
  }
  assert.equal(errors.length,0,'browser error log');await writeFile(new URL('results.json',out),JSON.stringify({browser:session.capabilities.browserName,version:session.capabilities.browserVersion,url:base,checks:results.length,results,errors,notes:['Private verifier used only in Linux test harness to operate correct visual choices. No public answer endpoint.','Human participants, assistive devices, physical mobile and AI attack evaluation NOT_RUN.']},null,2));console.log(JSON.stringify({result:'PASS',checks:results.length,browser:session.capabilities.browserName,version:session.capabilities.browserVersion}));
}catch(error){await writeFile(new URL('failure.json',out),JSON.stringify({error:String(error),results,errors},null,2));throw error;}
finally{try{if(top)await cmd('browsingContext.close',{context:top});await cmd('session.end')}finally{ws.close()}}
import './linux-only.mjs';
