import {mkdir,mkdtemp,readFile,writeFile} from 'node:fs/promises';
import {randomBytes,createHmac} from 'node:crypto';
import {createServer} from 'node:http';
import {spawn} from 'node:child_process';
import {strict as assert} from 'node:assert';

const root=new URL('../',import.meta.url);const taskDir=await mkdtemp(new URL('evidence/cross-origin-',root).pathname);const api='http://127.0.0.1:18510',app='http://127.0.0.1:18511';
const executable=(await readFile(new URL('service.executable',root),'utf8')).trim();const secret=randomBytes(32).toString('base64url');
const master=randomBytes(32);const derived=createHmac('sha256',master).update('epocha-api-v1/secret').digest();const secretDigest=createHmac('sha256',derived).update(secret).digest('base64url');
await writeFile(taskDir+'/config.json',JSON.stringify({master:master.toString('base64url'),base:api,demo_site:'qa',sites:[{site_key:'qa',secret_digest:secretDigest,origins:[app],accessible:false,types:['entry'],levels:['easy']}]}),{mode:0o600});
const result=[];const server=createServer((req,res)=>{if(req.url==='/init.js'){res.setHeader('Content-Type','text/javascript');res.end(`window.saved=null;window.widget=EpoCHA.mount('#slot',{siteKey:'qa',onSuccess(response){window.saved=response;document.querySelector('#status').textContent='verified'}});`)}else{res.setHeader('Content-Type','text/html');res.end(`<!doctype html><html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><script src="${api}/widget.js" defer></script><script src="/init.js" defer></script><body><h1>Independent embedding fixture</h1><div id="slot"></div><p id="status">pending</p></body></html>`)}});
await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(18511,'127.0.0.1',resolve)});
const child=spawn(executable,['-listen','127.0.0.1:18510','-config',taskDir+'/config.json','-db',taskDir+'/qa.db'],{stdio:['ignore','ignore','pipe']});let childLog='';child.stderr.on('data',c=>childLog+=c.toString());let ws,top,ctx;let serial=0;const pending=new Map();
function cmd(method,params={}){return new Promise((resolve,reject)=>{const id=++serial;const timer=setTimeout(()=>reject(Error(method+' timeout')),15000);pending.set(id,{resolve,reject,timer});ws.send(JSON.stringify({id,method,params}))})}
async function evaluate(expression,context=ctx){const r=await cmd('script.evaluate',{expression,target:{context},awaitPromise:true});if(r.type==='exception')throw Error(r.exceptionDetails.text);return r.result?.value}
async function until(expression,context=ctx){for(let i=0;i<150;i++){if(await evaluate(expression,context))return;await new Promise(r=>setTimeout(r,100))}throw Error('condition: '+expression)}
async function click(selector,context=ctx){const p=JSON.parse(await evaluate(`JSON.stringify((()=>{const e=document.querySelector(${JSON.stringify(selector)});e.scrollIntoView({block:'nearest'});const r=e.getBoundingClientRect();return{x:Math.round(r.x+r.width/2),y:Math.round(r.y+r.height/2)}})())`,context));await cmd('input.performActions',{context,actions:[{type:'pointer',id:'mouse',parameters:{pointerType:'mouse'},actions:[{type:'pointerMove',x:p.x,y:p.y},{type:'pointerDown',button:0},{type:'pointerUp',button:0}]}]})}
try{
  for(let i=0;i<100;i++){if(child.exitCode!==null)throw Error('isolated service failed');try{if((await fetch(api+'/healthz')).ok)break}catch{}await new Promise(r=>setTimeout(r,100));}
  ws=new WebSocket('ws://127.0.0.1:9223/session');await new Promise((resolve,reject)=>{ws.addEventListener('open',resolve,{once:true});ws.addEventListener('error',reject,{once:true})});ws.addEventListener('message',event=>{const p=JSON.parse(event.data);const t=pending.get(p.id);if(!t)return;pending.delete(p.id);clearTimeout(t.timer);if(p.type==='error')t.reject(Error(p.error));else t.resolve(p.result)});
  const session=await cmd('session.new',{capabilities:{alwaysMatch:{}}});({context:top}=await cmd('browsingContext.create',{type:'tab'}));ctx=top;
  await cmd('script.addPreloadScript',{functionDeclaration:"()=>{const original=window.fetch;window.fetch=async(...args)=>{if(String(args[0])==='/api/challenge')await new Promise(r=>setTimeout(r,1400));return original(...args)}}"});
  await cmd('browsingContext.navigate',{context:top,url:app,wait:'complete'});await until("!!window.widget",top);await click('.epocha-entry',top);
  for(let i=0;i<100;i++){const tree=await cmd('browsingContext.getTree',{root:top,maxDepth:1});const sub=tree.contexts[0].children?.[0];if(sub?.url.startsWith(api+'/frame')){ctx=sub.context;break}await new Promise(r=>setTimeout(r,100))}
  assert.notEqual(ctx,top);assert.equal(await evaluate("document.querySelector('iframe').hidden&&!document.querySelector('dialog')",top),true);result.push('cross-origin hidden iframe loaded without popup');
  await evaluate("(()=>{const f=document.querySelector('iframe');const channel=new URL(f.src).searchParams.get('channel');window.postMessage({channel,action:'success',response:'forged',expires:Math.floor(Date.now()/1000)+120},location.origin)})()",top);
  assert.equal(await evaluate('widget.getResponse()',top),'');result.push('forged postMessage rejected');
  ctx=top;await until("window.saved!==null",top);const response=await evaluate('window.saved',top);
  const verify=async s=>(await fetch(api+'/siteverify',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({secret:s,response})})).json();assert.equal((await verify('incorrect')).success,false);assert.equal((await verify(secret)).success,true);assert.equal((await verify(secret)).success,false);result.push('external business verify, wrong secret and replay');
  await evaluate('widget.reset()',top);assert.equal(await evaluate('widget.getResponse()',top),'');result.push('reset clears response');
  await evaluate('widget.destroy()',top);assert.equal(await evaluate("document.querySelector('.epocha-embed')===null",top),true);result.push('destroy removes component');
  const disallowed=await fetch(api+'/api/challenge',{method:'POST',headers:{Origin:api,'Content-Type':'application/json'},body:JSON.stringify({site_key:'qa',origin:app,level:'easy',type:'entry',mode:'accessible'})});assert.equal(disallowed.status,400);result.push('application can disable accessible route');
  const wrongOrigin=await fetch(api+'/api/challenge',{method:'POST',headers:{Origin:api,'Content-Type':'application/json'},body:JSON.stringify({site_key:'qa',origin:'https://unregistered.example',level:'easy',type:'entry',mode:'visual'})});assert.equal(wrongOrigin.status,400);result.push('unregistered application rejected');
  await writeFile(taskDir+'/results.json',JSON.stringify({status:'PASS',checks:result,browser:session.capabilities.browserName,origins:[api,app]},null,2));console.log(JSON.stringify({status:'PASS',checks:result.length,scope:'cross-origin SDK and server verification'}));
}finally{
  if(ws?.readyState===WebSocket.OPEN){try{if(top)await cmd('browsingContext.close',{context:top});await cmd('session.end')}finally{ws.close()}}
  child.kill('SIGTERM');await new Promise(resolve=>server.close(resolve));await writeFile(taskDir+'/service.log',childLog);
}
import './linux-only.mjs';
