"use strict";
(() => {
  const $ = id => document.getElementById(id);
  const copy = {
    zh: {eyebrow:"从一个框开始",greeting:"你好，人类。",intro:"一个小动作，一次简单的确认。",lead:"完成下方的小动作",instruction:"按住圆环",example:"交互示意",keyboard:"也可以按住空格键",verify:"确认",done:"体验完成",again:"再试一次 ↗",boundary:"界面原型，不提供身份验证。",version:"基础框 / 01",entry:"我不是机器人",hold:"按住",holding:"继续按住",selected:"已完成",hint:"让圆环走完一圈",holdingHint:"继续按住，即将完成",selectedHint:"好了，点击下方「确认」",resetHint:"已重新开始",close:"关闭验证框",reset:"重新开始",holdAria:"按住圆环，或按住空格键",dark:"切换深色",light:"切换浅色",open:"验证框已展开",closed:"验证框已关闭"},
    en: {eyebrow:"A FRESH START",greeting:"Hello, human.",intro:"One small gesture. A simple confirmation.",lead:"Complete a small gesture",instruction:"Hold the circle",example:"INTERACTION PREVIEW",keyboard:"Or hold the space bar",verify:"Confirm",done:"Preview complete",again:"Try again ↗",boundary:"Interface prototype. No identity verification.",version:"FOUNDATION / 01",entry:"I'm not a robot",hold:"Hold",holding:"Keep holding",selected:"Ready",hint:"Fill the circle to continue",holdingHint:"Keep holding, almost there",selectedHint:"All set. Select Confirm below.",resetHint:"Started again",close:"Close the panel",reset:"Start again",holdAria:"Hold the circle, or hold the space bar",dark:"Use dark appearance",light:"Use light appearance",open:"Panel opened",closed:"Panel closed"}
  };
  let lang="zh", state="closed", frame=0, started=0, pointer=null, key=null;
  const c=()=>copy[lang];
  const announce = message => { $("live").textContent=message; };
  function stopClock(){ cancelAnimationFrame(frame); frame=0; }
  function paint(){
    const t=c();
    document.documentElement.lang=lang==="zh"?"zh-CN":"en";
    document.querySelectorAll("[data-copy]").forEach(el=>{el.textContent=t[el.dataset.copy];});
    $("language").textContent=lang==="zh"?"EN":"中文";
    $("language").setAttribute("aria-label",lang==="zh"?"Switch to English":"切换中文");
    $("theme").setAttribute("aria-label",t[document.documentElement.dataset.theme==="dark"?"light":"dark"]);
    $("entry-label").textContent=state==="complete"?t.done:t.entry;
    $("close").setAttribute("aria-label",t.close);
    $("reset").setAttribute("aria-label",t.reset);
    $("hold").setAttribute("aria-label",t.holdAria);
    $("hold-label").textContent=t[state==="selected"?"selected":state==="holding"?"holding":"hold"];
    $("hint").textContent=t[state==="selected"?"selectedHint":state==="holding"?"holdingHint":"hint"];
    $("stage").dataset.state=state;
    $("verify").disabled=state!=="selected";
    $("entry").classList.toggle("is-complete",state==="complete");
    const expanded=["ready","holding","selected"].includes(state);
    $("entry").setAttribute("aria-expanded",String(expanded));
    $("challenge").hidden=!expanded;
    $("completed").hidden=state!=="complete";
  }
  function reset(next="ready"){
    stopClock(); pointer=null; key=null; state=next;
    $("progress").setAttribute("stroke-dashoffset","100");
    paint();
  }
  function open(){ reset(); announce(c().open); $("hold").focus({preventScroll:true}); }
  function close(){ reset("closed"); announce(c().closed); $("entry").focus({preventScroll:true}); }
  function tick(now){
    if(state!=="holding")return;
    const fraction=Math.min(1,(now-started)/900);
    $("progress").setAttribute("stroke-dashoffset",String(100-fraction*100));
    if(fraction===1){state="selected";frame=0;paint();announce(c().selectedHint);return;}
    frame=requestAnimationFrame(tick);
  }
  function begin(){if(state!=="ready")return;state="holding";started=performance.now();paint();frame=requestAnimationFrame(tick);}
  function cancel(){if(state==="holding")reset();}
  $("entry").addEventListener("click",()=>{if(["closed","complete"].includes(state))open();else close();});
  $("close").addEventListener("click",close);
  $("reset").addEventListener("click",()=>{reset();announce(c().resetHint);$("hold").focus({preventScroll:true});});
  $("again").addEventListener("click",open);
  $("hold").addEventListener("pointerdown",event=>{
    if(!event.isPrimary||event.button!==0||state!=="ready")return;
    event.preventDefault(); pointer=event.pointerId;$("hold").focus({preventScroll:true});$("hold").setPointerCapture(pointer);begin();
  });
  for(const type of ["pointerup","pointercancel","lostpointercapture"]){
    $("hold").addEventListener(type,event=>{if(event.pointerId!==pointer)return;pointer=null;cancel();});
  }
  $("hold").addEventListener("keydown",event=>{if(![" ","Enter"].includes(event.key))return;event.preventDefault();if(event.repeat||key!==null||pointer!==null)return;key=event.key;begin();});
  $("hold").addEventListener("keyup",event=>{if(event.key!==key)return;event.preventDefault();key=null;cancel();});
  $("hold").addEventListener("blur",()=>{key=null;cancel();});
  window.addEventListener("blur",cancel);
  document.addEventListener("visibilitychange",()=>{if(document.hidden)cancel();});
  document.addEventListener("keydown",event=>{if(event.key==="Escape"&&!["closed","complete"].includes(state)){event.preventDefault();close();}});
  $("verify").addEventListener("click",()=>{if(state!=="selected")return;stopClock();pointer=null;key=null;state="complete";paint();announce(c().done);$("entry").focus({preventScroll:true});});
  $("theme").addEventListener("click",()=>{cancel();const dark=document.documentElement.dataset.theme!=="dark";document.documentElement.dataset.theme=dark?"dark":"light";$("theme").setAttribute("aria-pressed",String(dark));paint();});
  $("language").addEventListener("click",()=>{cancel();lang=lang==="zh"?"en":"zh";paint();});
  paint();
})();
