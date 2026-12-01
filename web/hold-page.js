"use strict";
(async()=>{
  const $=id=>document.getElementById(id);let token="",instance=null,version=0;
  try{
    const r=await fetch("/api/catalog");if(!r.ok)throw Error();const catalog=await r.json();
    instance=EpoCHA.mountHold($("hold-widget"),{siteKey:catalog.demo_site,accountLabel:"EpoCanvas",onSuccess(response){token=response;$("verify").disabled=false},onExpire(){version++;token="";$("verify").disabled=true;$("result").textContent=""},onCancel(){location.assign("/play")}});
  }catch{$("result").textContent="Unable to load verification. Please refresh to retry."}
  $("retry").addEventListener("click",()=>instance?.reset());
  $("verify").addEventListener("click",async()=>{
    if(!token||!instance.getResponse())return;const run=version,response=token;token="";$("verify").disabled=true;
    try{const r=await fetch("/api/demo/verify",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({response})});const result=await r.json();if(run!==version)return;$("result").textContent=result.success?"Verified by the server. This result has been used once.":"Verification expired. Please try again."}catch{if(run===version)$("result").textContent="Connection interrupted. Please try again."}
  });
})();
