"use strict";
(()=>{
  const $=id=>document.getElementById(id),params=new URLSearchParams(location.search);
  const origin=params.get("origin"),channel=params.get("channel"),button=$("hold-button"),card=$("card");
  const config={site_key:params.get("site"),origin,level:params.get("level")||"easy",type:"hold",mode:"visual"};
  let valid=false,generation=0,controller,question,proof="",timer=0,expiry=0,inFlight=false,queued=false,down=false,complete=false,redeeming=false,pointer=null,heldKey=null,value=0,announced=0;
  let dotsTimer=0, resultTimer=0, presentAfter=0;
  const motionPreference=matchMedia("(prefers-reduced-motion: reduce)");
  const reduceMotion=()=>card.dataset.reduced==="true"||motionPreference.matches;
  const fill = $("fill");
  const nominalRate = {easy:25,standard:18,enhanced:13}[config.level] || 25;
  const clamp = (n, min, max) => Math.max(min, Math.min(max, n));
  let displayed = 0, rate = nominalRate, velocity = nominalRate;
  let frameId = 0, lastFrame = 0, anchorTime = 0, anchorValue = 0;
  let lastSample = null, inputVersion = 0;

  function draw(position) {
    displayed = position;
    fill.style.setProperty("--remaining", (100 - position) + "%");
  }

  function animate(now) {
    frameId = 0;
    if (reduceMotion()) { draw(value); return; }
    const seconds = clamp((now - lastFrame) / 1000, 0, .08);
    lastFrame = now;
    const age = Math.max(0, (now - anchorTime) / 1000);
    if (down) {
      // The server treats a heartbeat gap over 1.5s as a disconnect.
      if (age >= 1.5) return;
      const target = anchorValue + age * rate;
      const requested = clamp(rate + (target - displayed) * 3, nominalRate * .28, nominalRate * 1.85);
      velocity += (requested - velocity) * -Math.expm1(-seconds / .11);
      // Ease into the last few percent until the server confirms completion.
      const edge = clamp((100 - displayed) / 4, 0, 1);
      draw(Math.min(99.99, displayed + velocity * edge * seconds));
    } else {
      draw(Math.max(0, displayed - 32 * seconds));
      if (displayed === 0) return;
    }
    frameId = requestAnimationFrame(animate);
  }

  function startMotion() {
    if (reduceMotion()) { draw(value); return; }
    if (frameId || (!down && displayed === 0)) return;
    lastFrame = performance.now();
    frameId = requestAnimationFrame(animate);
  }

  function observeProgress(next, started, version) {
    const received = performance.now();
    // Approximate when the server measured this sample, between send and receipt.
    const measured = (started + received) / 2;
    if (down && version === inputVersion) {
      if (lastSample && next > lastSample.value) {
        const elapsed = (measured - lastSample.time) / 1000;
        if (elapsed > .04 && elapsed < 1.5) {
          rate = clamp((next - lastSample.value) / elapsed, nominalRate * .5, nominalRate * 1.55);
        }
      }
      lastSample = {value:next, time:measured};
      anchorTime = measured;
      anchorValue = next;
    }
    if (next === 100 || reduceMotion()) draw(next);
    else startMotion();
  }
  const post=(action,data={})=>{if(valid)parent.postMessage({channel,action,...data},origin);};
  function state(s,message="") {card.dataset.state=s;$("feedback").textContent=message;button.setAttribute("aria-pressed",String(down));}
  function stop(){
    cancelAnimationFrame(frameId);
    frameId=0;
    lastSample=null;
    clearTimeout(timer);
    clearTimeout(expiry);
    clearTimeout(dotsTimer);
    clearTimeout(resultTimer);
    controller?.abort();
    down=false;pointer=null;heldKey=null;inFlight=false;queued=false;
    button.setAttribute("aria-pressed","false");
  }
  function fail(message,expired=false){
    ++generation;
    stop();
    question=null;
    draw(0);
    report(0);
    state(expired?"expired":"error",message);
    $("instruction").textContent="Please try again.";
    button.disabled=false;
    $("button-label").textContent="Try again";
    button.setAttribute("aria-label","Try verification again");
    post(expired?"reset":"error");
  }
  async function api(path,body){
    const response=await fetch(path,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body),credentials:"omit",signal:controller.signal});
    if(!response.ok)throw Error(response.status===429?"Please wait a moment, then try again.":"Verification is unavailable. Please try again.");
    return response.json();
  }
  function report(next){
    value=next;$("progress").setAttribute("aria-valuenow",String(Math.round(next)));
    const step=Math.floor(next/25);if(down&&step>announced&&step<4){announced=step;$("announcement").textContent="Keep holding. "+step*25+" percent complete.";}
  }
  async function work(spec,run){
    const enc=new TextEncoder();
    for(let n=0;n<10000000;n++){
      if(run!==generation)return;
      const hash=new Uint8Array(await crypto.subtle.digest("SHA-256",enc.encode(spec.nonce+":"+n)));
      let bits=spec.bits,ok=true;
      for(const byte of hash){if(bits>=8){if(byte!==0){ok=false;break}bits-=8}else{if(bits&&byte>>(8-bits)!==0)ok=false;break}}
      if(ok){if(run===generation){proof=String(n);finish(run)}return;}
      if(n%128===0)await new Promise(resolve=>setTimeout(resolve,0));
    }
    throw Error("Preparation took too long. Please try again.");
  }
  function latch(run){
    cancelAnimationFrame(frameId);
    frameId=0;
    complete=true;
    down=false;
    button.disabled=true;
    const tickDuration=reduceMotion()?0:700;
    const dotsDuration=reduceMotion()?0:480;
    presentAfter=performance.now()+tickDuration+dotsDuration;
    $("instruction").textContent="You can release the button.";
    state("latched");
    $("announcement").textContent="Hold complete. You can let go.";
    dotsTimer=setTimeout(()=>{
      if(run!==generation)return;
      state("checking");
      $("instruction").textContent="Checking…";
      $("announcement").textContent="Checking verification.";
    },tickDuration);
    finish(run);
  }

  function showResult(run,result){
    if(run!==generation)return;
    const remaining=result.expires*1000-Date.now();
    if(remaining<=0){fail("Verification expired.",true);return;}
    stop();
    state("verified");
    $("instruction").textContent="Verification complete.";
    button.setAttribute("aria-label","Verification complete");
    $("announcement").textContent="Verification complete.";
    post("success",result);
    expiry=setTimeout(()=>fail("Verification expired.",true),remaining);
  }

  async function finish(run){
    if(run!==generation||!complete||!proof||redeeming)return;
    redeeming=true;
    try{
      const result=await api("/api/redeem",{challenge:question.challenge,origin,proof,answer:"continue"});
      if(run!==generation)return;
      if(typeof result.response!=="string"||!Number.isInteger(result.expires))throw Error("Verification is unavailable. Please try again.");
      resultTimer=setTimeout(()=>showResult(run,result),Math.max(0,presentAfter-performance.now()));
    }catch(error){if(run===generation&&error.name!=="AbortError")fail(error.message);}
  }
  async function pulse(){
    clearTimeout(timer);if(!question||complete)return;
    if(inFlight){queued=true;return;}
    const run=generation, started=performance.now(), version=inputVersion;
    inFlight=true;queued=false;
    try{
      const result=await api("/api/hold",{challenge:question.challenge,origin,down});
      if(run!==generation)return;
      if(!Number.isFinite(result.progress)||result.progress<0||result.progress>100||result.complete!==(result.progress===100))throw Error("Verification is unavailable. Please try again.");
      report(result.progress);
      observeProgress(result.progress,started,version);
      if(result.complete){latch(run);}
      else if(!down&&value>0){state("paused");}
      else if(!down&&value===0){state("ready");$("button-label").textContent="Press and hold";}
    }catch(error){if(run===generation&&error.name!=="AbortError")fail(error.message);}
    finally{
      if(run===generation){inFlight=false;if(!complete&&question){if(queued){queued=false;pulse()}else if(down||value>0)timer=setTimeout(pulse,200);}}
    }
  }
  function hold(pressed){
    if(!question||complete||redeeming||pressed===down)return;
    down=pressed;
    inputVersion++;
    lastSample=null;
    anchorTime=performance.now();
    anchorValue=displayed;
    velocity=rate;
    startMotion();
    if(pressed){state("holding");$("announcement").textContent="Keep holding until verification is complete.";}
    else{state(value>0?"paused":"ready");$("button-label").textContent="Press and hold";$("announcement").textContent="Paused. Hold again to continue.";}
    pulse();
  }
  function release(){pointer=null;heldKey=null;hold(false);}
  async function load(){
    const run=++generation;stop();controller=new AbortController();question=null;proof="";complete=false;redeeming=false;value=0;announced=0;
    rate=nominalRate;draw(0);report(0);post("reset");state("loading","Preparing verification…");button.disabled=true;button.setAttribute("aria-label","Press and hold");$("button-label").textContent="Press and hold";$("instruction").textContent="Press and hold until the bar is full.";$("announcement").textContent="";
    try{
      const result=await api("/api/challenge",config);if(run!==generation)return;
      if(result.type!=="hold"||result.mode!=="visual")throw Error("Verification is unavailable. Please try again.");
      question=result;button.disabled=false;state("ready");
      expiry=setTimeout(()=>fail("Verification expired. Please try again.",true),Math.max(0,result.expires*1000-Date.now()));
      work(result.pow,run).catch(error=>{if(run===generation&&error.name!=="AbortError")fail(error.message);});
    }catch(error){if(run===generation&&error.name!=="AbortError")fail(error.message);}
  }
  button.addEventListener("pointerdown",event=>{
    if(!event.isPrimary||event.button!==0||pointer!==null||heldKey!==null||!question||complete)return;
    event.preventDefault();button.focus();pointer=event.pointerId;button.setPointerCapture(pointer);hold(true);
  });
  for(const name of ["pointerup","pointercancel","lostpointercapture"])button.addEventListener(name,event=>{if(event.pointerId===pointer)release();});
  button.addEventListener("keydown",event=>{
    if(![" ","Enter"].includes(event.key))return;event.preventDefault();
    if(!event.repeat&&!question){load();return;}
    if(!event.repeat&&heldKey===null&&pointer===null){heldKey=event.key;hold(true);}
  });
  button.addEventListener("keyup",event=>{if([" ","Enter"].includes(event.key)){event.preventDefault();if(event.key===heldKey)release();}});
  button.addEventListener("click",()=>{if(!question)load();});
  button.addEventListener("blur",release);window.addEventListener("blur",release);
  document.addEventListener("visibilitychange",()=>{if(document.hidden)release();});
  function cancel(){++generation;stop();question=null;button.disabled=true;post("cancel");}
  $("back").addEventListener("click",cancel);
  $("access").addEventListener("click",()=>{release();$("help").showModal();});
  $("help-close").addEventListener("click",()=>$("help").close());
  $("help").addEventListener("close",()=>$("access").focus());
  $("reduce-motion").checked=motionPreference.matches;
  $("reduce-motion").addEventListener("change",()=>{card.dataset.reduced=String($("reduce-motion").checked);if(!complete)startMotion();});
  document.addEventListener("keydown",event=>{if(event.key==="Escape"&&!$("help").open){event.preventDefault();cancel();}});
  window.addEventListener("message",event=>{if(event.source===parent&&event.origin===origin&&event.data?.channel===channel&&event.data.action==="expired")fail("Verification expired. Please try again.",true);});
  window.addEventListener("pagehide",()=>{++generation;stop();});
  try{valid=!!channel&&channel.length<100&&new URL(origin).origin===origin&&["https:","http:"].includes(new URL(origin).protocol)&&parent!==window;}catch{}
  if(!valid){button.disabled=true;state("error","Open this verification from your application.");return;}
  const accountLabel=(params.get("account")||"").trim().slice(0,80);
  $("account").textContent=accountLabel;
  $("account").hidden=!accountLabel;
  new ResizeObserver(()=>post("resize",{height:document.body.offsetHeight})).observe(document.body);
  load();
})();
