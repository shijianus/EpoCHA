"use strict";
(()=>{
  const $=id=>document.getElementById(id);const params=new URLSearchParams(location.search);const origin=params.get("origin"),channel=params.get("channel");
  const config={site_key:params.get("site"),origin,level:params.get("level")||"easy",type:params.get("type")||"entry",mode:params.get("mode")||"visual"};
  const inline=params.get("inline")==="1"&&config.type==="entry"&&config.mode==="visual";
  let q=null,answers=[],pow="",generation=0,controller=null,heartbeat=0,holding=false,complete=false,expiry=0,busy=false,pulseBusy=false;
  const post=(action,extra={})=>{if(origin&&channel)parent.postMessage({channel,action,...extra},origin)};
  new ResizeObserver(()=>post("resize",{height:document.body.offsetHeight})).observe(document.body);
  async function api(path,body){const r=await fetch(path,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body),signal:controller.signal,credentials:"omit"});const data=await r.json();if(!r.ok)throw Error(r.status===429?"操作较频繁，请稍后重试。":r.status===403?"当前应用不允许这次请求。":"这次未能完成，请换一题重试。");return data;}
  function status(s){$("message").textContent=s;}
  function enabled(){if(!q)return;const answered=q.rows?answers.length===q.rows&&answers.every(x=>Number.isInteger(x)):q.type==="hold"?complete:true;$("submit").disabled=busy||!pow||!answered;}
  async function work(spec,run){const enc=new TextEncoder();for(let n=0;n<10000000;n++){if(run!==generation)return;const h=new Uint8Array(await crypto.subtle.digest("SHA-256",enc.encode(spec.nonce+":"+n)));let bits=spec.bits,ok=true;for(const v of h){if(bits>=8){if(v!==0){ok=false;break}bits-=8}else{if(bits&&v>>(8-bits)!==0)ok=false;break}}if(ok){pow=String(n);enabled();return}if(n%128===0)await new Promise(resolve=>setTimeout(resolve,0));}throw Error("浏览器准备超时，请重试。");}
  function cleanup(){clearInterval(heartbeat);clearTimeout(expiry);heartbeat=0;holding=false;complete=false;pulseBusy=false;controller?.abort();controller=new AbortController();}
  async function pulse(){if(!q||pulseBusy||complete)return;pulseBusy=true;const run=generation;try{const r=await api("/api/hold",{challenge:q.challenge,origin,down:holding});if(run!==generation)return;$("hold-progress").value=r.progress;$("hold-progress").setAttribute("aria-valuenow",String(Math.round(r.progress)));if(r.complete){complete=true;holding=false;clearInterval(heartbeat);const b=$("hold-button");b.setAttribute("aria-pressed","false");b.textContent="已完成，可以松手";status("进度已满，不必急着松手。点击「验证」继续。");enabled();}}catch(error){if(error.name!=="AbortError"){holding=false;clearInterval(heartbeat);status(error.message);}}finally{if(run===generation)pulseBusy=false}}
  function setHold(down){if(complete)return;holding=down;$("hold-button")?.setAttribute("aria-pressed",String(down));pulse();}
  function render(){
    $("instruction").textContent=q.instruction;$("step").textContent="EpoCHA · "+({easy:"轻量环境",standard:"标准环境",enhanced:"增强环境"}[q.level]);const task=$("task");task.replaceChildren();task.hidden=false;
    if(q.type==="entry"){const div=document.createElement("div");div.className="entry-task";div.innerHTML='<div class="simple-check" aria-hidden="true">✓</div><p>准备好了。<br>点击下方「验证」继续。</p>';task.append(div);}
    else if(q.type==="hold"){
      const div=document.createElement("div");div.className="hold-task";div.innerHTML='<button id="hold-button" class="hold-button" aria-pressed="false">按住，直到进度走完</button><div class="progress-track"><progress id="hold-progress" max="100" value="0" aria-label="验证进度"></progress></div><p>速度会变化，中途松手会回退。<br>到满格后就完成，不需要立即松手。<br>也可以聚焦按钮后按住空格键。</p>';task.append(div);const b=$("hold-button");
      b.addEventListener("pointerdown",event=>{if(!event.isPrimary||event.button!==0)return;event.preventDefault();b.focus();b.setPointerCapture(event.pointerId);setHold(true)});
      for(const name of ["pointerup","pointercancel","lostpointercapture"])b.addEventListener(name,()=>setHold(false));
      b.addEventListener("keydown",event=>{if([" ","Enter"].includes(event.key)){event.preventDefault();if(!event.repeat)setHold(true)}});b.addEventListener("keyup",event=>{if([" ","Enter"].includes(event.key)){event.preventDefault();setHold(false)}});b.addEventListener("blur",()=>setHold(false));heartbeat=setInterval(pulse,250);pulse();
    }else{
      for(let row=0;row<q.rows;row++){
        const box=document.createElement("section");box.className="row-answer";const label=document.createElement("p");label.textContent="第 "+(row+1)+" 行 · "+(q.hints?.[row]||"请选择一项");box.append(label);
        if(q.image){const canvas=document.createElement("canvas");canvas.width=480;canvas.height=190;canvas.className="row-image";canvas.setAttribute("role","img");canvas.setAttribute("aria-label","第 "+(row+1)+" 行视觉题，无法看图可切换文字辅助方式");const image=new Image();image.onload=()=>canvas.getContext("2d").drawImage(image,0,row*190,480,190,0,0,480,190);image.src="data:"+q.mime+";base64,"+q.image;box.append(canvas);}
        const choices=document.createElement("div");choices.className="choices";choices.setAttribute("role","group");choices.setAttribute("aria-label","第 "+(row+1)+" 行选项");
        for(let i=0;i<6;i++){const b=document.createElement("button");b.className="choice";b.type="button";b.textContent=q.text?.[row]?.[i]??String.fromCharCode(65+i);b.setAttribute("aria-pressed","false");b.addEventListener("click",()=>{answers[row]=i;[...choices.children].forEach((el,j)=>el.setAttribute("aria-pressed",String(i===j)));enabled()});choices.append(b);}box.append(choices);task.append(box);
      }
    }
  }
  async function load(){const run=++generation;cleanup();q=null;pow="";answers=[];busy=false;$("submit").disabled=true;$("task").hidden=true;$("loading").hidden=false;$("ways").hidden=true;status("");try{const result=await api("/api/challenge",config);if(run!==generation)return;q=result;answers=Array(q.rows).fill(null);render();$("loading").hidden=true;status(q.mode==="accessible"?"使用 Tab 逐项移动，空格选择；无需看图、听声音或精准计时。":"可以随时换题或选择其他方式。");expiry=setTimeout(()=>{++generation;cleanup();q=null;$("submit").disabled=true;status("本题已过期，请点击左下方更换题目。")},Math.max(0,q.expires*1000-Date.now()));work(q.pow,run).catch(error=>{if(run===generation)status(error.message)});setTimeout(()=>$("task").querySelector("button")?.focus(),0);}catch(error){if(run!==generation||error.name==="AbortError")return;$("loading").hidden=true;$("instruction").textContent="暂时无法开始验证";status(error.message+" 也可以返回后稍后再试。");}}
  $("submit").addEventListener("click",async()=>{if($("submit").disabled||!q)return;busy=true;enabled();const run=generation;try{const r=await api("/api/redeem",{challenge:q.challenge,origin,proof:pow,answer:q.rows?answers.join(","):"continue"});if(run!==generation)return;cleanup();post("success",r)}catch(error){if(run===generation){busy=false;$("submit").disabled=true;status(error.message+" 点击更换题目重新开始。");}}});
  $("refresh").addEventListener("click",load);$("close").addEventListener("click",()=>{++generation;cleanup();post("close")});$("access").addEventListener("click",()=>{$("ways").hidden=!$("ways").hidden;post("resize",{height:document.body.offsetHeight})});
  for(const mode of ["visual","accessible"])$(mode).addEventListener("click",()=>{config.mode=mode;load()});
  window.addEventListener("blur",()=>{if(q?.type==="hold")setHold(false)});document.addEventListener("visibilitychange",()=>{if(document.hidden&&q?.type==="hold")setHold(false)});window.addEventListener("pagehide",()=>{++generation;cleanup()});document.addEventListener("keydown",event=>{if(event.key==="Escape"){event.preventDefault();++generation;cleanup();post("close")}});
  async function inlineEntry(){
    const run=++generation;cleanup();
    try{
      q=await api("/api/challenge",config);if(run!==generation)return;
      if(q.type!=="entry"||q.mode!=="visual")throw Error("Unexpected challenge");
      expiry=setTimeout(()=>{++generation;cleanup();post("error")},Math.max(0,q.expires*1000-Date.now()));
      await work(q.pow,run);if(run!==generation)return;
      const result=await api("/api/redeem",{challenge:q.challenge,origin,proof:pow,answer:"continue"});
      if(run!==generation)return;cleanup();post("success",result);
    }catch(error){if(run===generation&&error.name!=="AbortError"){cleanup();post("error")}}
  }
  if(!origin||!channel||window.parent===window){$("instruction").textContent="请从应用打开验证组件";$("loading").hidden=true;return;}
  if(inline){document.body.hidden=true;inlineEntry()}else load();
})();
