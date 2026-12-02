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
  let motion, fullTimer = 0, duration = 0, retreatFrom = 0;
  let forwardCurve = [0, 1];
  const retreatDuration = 3125; // At 32 percentage points/sec, a full bar takes 3125ms.
  let serverFull = false, deadline = 0, deadlineTimer = 0;
  const timeLimit = 5650;
  const timeoutMessage = "Verification timed out. Please try again.";

  function visibleFraction() {
    const t = motion?.effect.getComputedTiming().progress ?? 0;
    if (!down) return retreatFrom * (1 - t);
    const last = forwardCurve.length - 1;
    const step = Math.min(last - 1, Math.floor(t * last));
    return forwardCurve[step] + (t * last - step) * (forwardCurve[step + 1] - forwardCurve[step]);
  }

  function edge(fraction) {
    return {clipPath: "inset(0 " + 100 * (1 - fraction) + "% 0 0)"};
  }

  function startMotion(fraction, now) {
    motion?.cancel();
    motion = null;
    clearTimeout(fullTimer);
    if (!down) {
      retreatFrom = fraction;
      if (fraction > 0) {
        motion = fill.animate([edge(fraction), edge(0)], {duration: fraction * retreatDuration, fill: "both"});
        motion.startTime = now;
      }
      return;
    }
    const steps = reduceMotion() ? 1 : 32;
    forwardCurve = Array.from({length: steps + 1}, (_, i) => {
      const u = i / steps;
      return steps === 1 ? u : u - 0.30 * Math.sin(2 * Math.PI * u) / (2 * Math.PI);
    });
    // Resume at the phase that draws the same edge as the last retreat frame.
    const upper = Math.max(1, forwardCurve.findIndex(x => x >= fraction));
    const lower = upper - 1;
    const blend = (fraction - forwardCurve[lower]) / (forwardCurve[upper] - forwardCurve[lower]);
    const elapsed = duration * (lower + blend) / steps;
    motion = fill.animate(forwardCurve.map(edge), {duration, fill: "both"});
    motion.startTime = now - elapsed;
    const run = generation;
    fullTimer = setTimeout(() => {
      if (run === generation && down) latch(run);
    }, Math.max(0, Math.ceil(now + duration - elapsed - performance.now())));
  }
  const post=(action,data={})=>{if(valid)parent.postMessage({channel,action,...data},origin);};
  let presented = false;
  async function present() {
    if (presented) return;
    presented = true;
    await Promise.all([...document.images].map(image => image.decode().catch(() => {})));
    await document.fonts.ready;
    requestAnimationFrame(() => post("present"));
  }
  function state(s,message="") {
    card.dataset.state=s;
    $("feedback").textContent=message;
    button.setAttribute("aria-pressed",String(down));
    if (["ready","error","expired"].includes(s)) void present();
  }
  function stop(){
    clearTimeout(fullTimer);
    motion?.cancel();
    motion=null;
    retreatFrom=0;
    clearTimeout(deadlineTimer);
    deadline=0;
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
    clearTimeout(fullTimer);
    motion?.cancel();
    complete=true;
    down=false;
    button.disabled=true;
    const tickDuration=reduceMotion()?0:400;
    const dotsDuration=reduceMotion()?0:280;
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
    if (!serverFull) pulse();
  }

  function showResult(run,result){
    if(run!==generation)return;
    const remaining=result.expires*1000-Date.now();
    if(remaining<=0){fail("Verification expired.",true);return;}
    if (performance.now() >= deadline) { fail(timeoutMessage); return; }
    const deadlineAt = Math.round(performance.timeOrigin + deadline);
    stop();
    state("checking");
    $("instruction").textContent="Checking…";
    post("success",{...result,deadlineAt});
    expiry=setTimeout(()=>fail("Verification expired.",true),remaining);
  }

  async function finish(run){
    if(run!==generation||!complete||!serverFull||!proof||redeeming)return;
    if(performance.now()>=deadline){fail(timeoutMessage);return;}
    redeeming=true;
    try{
      const result=await api("/api/redeem",{challenge:question.challenge,origin,proof,answer:"continue"});
      if(run!==generation)return;
      if(typeof result.response!=="string"||!Number.isInteger(result.expires))throw Error("Verification is unavailable. Please try again.");
      resultTimer=setTimeout(()=>showResult(run,result),Math.max(0,presentAfter-performance.now()));
    }catch(error){if(run===generation&&error.name!=="AbortError")fail(error.message);}
  }
  async function pulse(){
    clearTimeout(timer);if(!question||serverFull)return;
    if(inFlight){queued=true;return;}
    const run=generation, finalSample=complete;
    inFlight=true;queued=false;
    try{
      const result=await api("/api/hold",{challenge:question.challenge,origin,down});
      if(run!==generation)return;
      if(!Number.isFinite(result.progress)||result.progress<0||result.progress>100||result.complete!==(result.progress===100))throw Error("Verification is unavailable. Please try again.");
      report(result.progress);
      if(result.complete){serverFull=true;finish(run);}
      else if(finalSample){fail("The server could not confirm the hold. Please try again.");}
      else if(!down&&!complete){state(value>0?"paused":"ready");}
    }catch(error){if(run===generation&&error.name!=="AbortError")fail(error.message);}
    finally{
      if(run===generation){inFlight=false;if(!serverFull&&question){if(queued){queued=false;pulse()}else if(down||complete||value>0)timer=setTimeout(pulse,160);}}
    }
  }
  function hold(pressed){
    if(!question||complete||redeeming||pressed===down)return;
    const now = performance.now();
    const fraction = visibleFraction();
    if (down && fraction >= 1) { latch(generation); return; }
    down = pressed;
    clearTimeout(deadlineTimer);
    deadline = pressed ? now + timeLimit : 0;
    if (pressed) deadlineTimer = setTimeout(() => fail(timeoutMessage), timeLimit);
    startMotion(fraction, now);
    if(pressed){state("holding");$("announcement").textContent="Keep holding until verification is complete.";}
    else{state(value>0?"paused":"ready");$("button-label").textContent="Press and hold";$("announcement").textContent="Progress is returning to the start. Hold again to continue.";}
    pulse();
  }
  function release(){pointer=null;heldKey=null;hold(false);}
  async function load(){
    const run=++generation;stop();controller=new AbortController();question=null;proof="";complete=false;redeeming=false;value=0;announced=0;
    serverFull=false;duration=0;report(0);post("reset");state("loading","Preparing verification…");button.disabled=true;button.setAttribute("aria-label","Press and hold");$("button-label").textContent="Press and hold";$("instruction").textContent="Press and hold until the bar is full.";$("announcement").textContent="";
    try{
      const result=await api("/api/challenge",config);if(run!==generation)return;
      if(result.type!=="hold"||result.mode!=="visual")throw Error("Verification is unavailable. Please try again.");
      if (!Number.isInteger(result.hold_ms) || result.hold_ms < 2800 || result.hold_ms > 4000) throw Error("Please refresh verification.");
      duration=result.hold_ms;
      question=result;
      expiry=setTimeout(()=>fail("Verification expired. Please try again.",true),Math.max(0,result.expires*1000-Date.now()));
      await work(result.pow,run);
      if(run!==generation)return;
      button.disabled=false;state("ready");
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
  function updateMotion() {
    if (!question || complete) return;
    startMotion(visibleFraction(), performance.now());
  }
  $("reduce-motion").addEventListener("change",()=>{
    card.dataset.reduced=String($("reduce-motion").checked);
    updateMotion();
  });
  motionPreference.addEventListener("change",updateMotion);
  document.addEventListener("keydown",event=>{if(event.key==="Escape"&&!$("help").open){event.preventDefault();cancel();}});
  window.addEventListener("message", event => {
    if (event.source !== parent || event.origin !== origin || event.data?.channel !== channel) return;
    if (event.data.action === "confirmed" && complete && redeeming) {
      clearTimeout(dotsTimer);
      state("verified");
      $("instruction").textContent = "Verification complete.";
      button.setAttribute("aria-label","Verification complete");
      $("announcement").textContent = "Verification complete.";
    }
  });
  window.addEventListener("pagehide",()=>{++generation;stop();});
  try{valid=!!channel&&channel.length<100&&new URL(origin).origin===origin&&["https:","http:"].includes(new URL(origin).protocol)&&parent!==window;}catch{}
  if(!valid){button.disabled=true;state("error","Open this verification from your application.");return;}
  const accountLabel=(params.get("account")||"").trim().slice(0,80);
  $("account").textContent=accountLabel;
  $("account").hidden=!accountLabel;
  load();
})();
