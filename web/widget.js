"use strict";
(()=>{
  const api=new URL(document.currentScript.src).origin;
  const style=document.createElement("link");style.rel="stylesheet";style.href=api+"/embed.css";document.head.append(style);
  window.EpoCHA={mount(container,options={}){
    if(typeof container==="string")container=document.querySelector(container);
    if(!(container instanceof HTMLElement)||!options.siteKey)throw new TypeError("EpoCHA requires a container and siteKey");
    const inline=(!options.type||options.type==="entry")&&options.mode!=="accessible";
    const root=document.createElement("div");root.className="epocha-embed";
    const entry=document.createElement("button");entry.type="button";entry.className="epocha-entry";entry.setAttribute("role","checkbox");entry.setAttribute("aria-checked","false");entry.setAttribute("aria-label","I'm not a robot");
    entry.innerHTML='<span class="epocha-box" aria-hidden="true"></span><span class="epocha-entry-label" lang="en">I\'m not a robot</span><span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 32 32" focusable="false"><path fill="#4984d4" d="M29 3v12H17l4-4a8 8 0 0 0-13 5H2A14 14 0 0 1 25 6z"/><path fill="#b6b6b6" d="M3 29V17h12l-4 4a8 8 0 0 0 13-5h6A14 14 0 0 1 7 26z"/></svg><small>EpoCHA</small></span>';
    const status=document.createElement("span");status.className="epocha-status";status.id="epocha-status-"+crypto.randomUUID();status.setAttribute("role","status");status.setAttribute("aria-live","polite");entry.setAttribute("aria-describedby",status.id);
    root.append(entry,status);container.append(root);
    let dialog=null;if(!inline){dialog=document.createElement("dialog");dialog.className="epocha-dialog";dialog.setAttribute("aria-label","EpoCHA 验证");root.append(dialog);dialog.addEventListener("cancel",event=>{event.preventDefault();close();setState("idle")})}
    let frame=null,channel="",token="",tokenExpires=0,expiryTimer=0,requestTimer=0,destroyed=false,state="idle";
    function setState(next,message=""){
      state=next;entry.dataset.state=next;entry.classList.toggle("epocha-verified",next==="verified");
      entry.setAttribute("aria-checked",String(next==="verified"));entry.setAttribute("aria-busy",String(next==="loading"));entry.setAttribute("aria-disabled",String(next==="loading"||next==="verified"));
      status.textContent=message;status.classList.toggle("epocha-status-visible",next==="error"||next==="expired");
    }
    function clearToken(){token="";tokenExpires=0;clearTimeout(expiryTimer);expiryTimer=0;}
    function close(){clearTimeout(requestTimer);requestTimer=0;if(dialog?.open)dialog.close();if(frame){frame.remove();frame=null}channel="";}
    function expire(){clearToken();close();setState("expired","Verification expired. Click to try again.");options.onExpire?.();}
    function fail(){close();setState("error","Couldn't verify. Click to try again.");}
    function open(){
      if(destroyed||state==="loading"||state==="verified"&&token&&Date.now()<tokenExpires)return;
      clearToken();close();setState("loading","Verifying…");options.onExpire?.();
      if(destroyed||state!=="loading")return;
      channel="epocha-"+crypto.randomUUID();frame=document.createElement("iframe");frame.title="EpoCHA verification";frame.referrerPolicy="origin";
      const u=new URL(api+"/frame");u.search=new URLSearchParams({site:options.siteKey,origin:location.origin,level:options.level||"easy",type:options.type||"entry",mode:options.mode||"visual",channel,inline:inline?"1":"0"}).toString();frame.src=u.href;
      if(inline){frame.hidden=true;frame.tabIndex=-1;frame.setAttribute("aria-hidden","true");root.append(frame)}else{dialog.append(frame);dialog.showModal()}
      requestTimer=setTimeout(fail,inline?30000:180000);
    }
    function receive(event){
      if(destroyed||!frame||event.origin!==api||event.source!==frame.contentWindow||event.data?.channel!==channel)return;
      const data=event.data;
      if(data.action==="close"){close();setState("idle");return}
      if(data.action==="error"){fail();return}
      if(data.action==="resize"&&!inline&&Number.isFinite(data.height)){frame.height=String(Math.min(2400,Math.max(280,data.height+1)));return}
      if(data.action==="success"&&typeof data.response==="string"&&data.response.length>0&&data.response.length<2048&&Number.isInteger(data.expires)){
        if(data.expires*1000<=Date.now()||data.expires*1000>Date.now()+180000){fail();return}
        token=data.response;tokenExpires=data.expires*1000;close();setState("verified","Verification complete.");
        expiryTimer=setTimeout(expire,Math.max(0,tokenExpires-Date.now()));options.onSuccess?.(token,{assurance:data.assurance,expires:data.expires});
      }
    }
    setState("idle");entry.addEventListener("click",open);window.addEventListener("message",receive);
    return {open,reset(){if(destroyed)return;clearToken();close();setState("idle");options.onExpire?.()},getResponse(){if(destroyed)return "";if(token&&Date.now()>=tokenExpires)expire();return token},destroy(){if(destroyed)return;destroyed=true;clearToken();close();window.removeEventListener("message",receive);entry.removeEventListener("click",open);root.remove()}};
  }};
})();
