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
    entry.innerHTML='<span class="epocha-box" aria-hidden="true"><span class="epocha-checkbox"></span><span class="epocha-spinner"><span class="epocha-spinner-arc"><span class="epocha-spinner-cover"></span></span></span><svg class="epocha-tick" viewBox="0 0 32 32" focusable="false"><path d="M3 17 L12 26 L29 7" pathLength="1"/></svg></span><span class="epocha-entry-label" lang="en">I\'m not a robot</span><span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 80 74" focusable="false">  <!-- E + C monogram: open challenge ring and middle bar -->  <g transform="translate(16 2)">    <path d="M36 10 A19 19 0 1 0 36 38 M5 24 H14.5" fill="none" stroke="#275AC8" stroke-width="6" stroke-linecap="round"/>    <!-- Human head and check-shaped body -->    <circle cx="28" cy="15.5" r="3.8" fill="#007D98"/>    <path d="M23 25 L29 32 L43 18" fill="none" stroke="#007D98" stroke-width="5.5" stroke-linecap="round" stroke-linejoin="round"/>  </g>  <!-- Custom geometric EpoCHA wordmark; no font dependency -->  <g transform="translate(4 55)" fill="none" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round">    <path d="M8 0 H0 V12 H8 M0 6 H6.5 M12 16 V3.5 M12 7.8 C12 2.1 20.5 2.1 20.5 7.8 S12 13.5 12 7.8" stroke="#17324F"/>    <ellipse cx="27.5" cy="7.8" rx="4.2" ry="4.3" stroke="#17324F"/>    <path d="M44 1.4 C40.2 -2.2 35.3 0.9 35.3 6 S40.2 14.2 44 10.6 M48.5 0 V12 M57.5 0 V12 M48.5 6 H57.5 M62 12 L67 0 L72 12 M64 7.7 H70" stroke="#275AC8"/>  </g></svg></span>';
    const status=document.createElement("span");status.className="epocha-status";status.id="epocha-status-"+crypto.randomUUID();status.setAttribute("role","status");status.setAttribute("aria-live","polite");entry.setAttribute("aria-describedby",status.id);
    root.append(entry,status);container.append(root);
    let dialog=null;if(!inline){dialog=document.createElement("dialog");dialog.className="epocha-dialog";dialog.setAttribute("aria-label","EpoCHA 验证");root.append(dialog);dialog.addEventListener("cancel",event=>{event.preventDefault();close();setState("idle")})}
    let frame=null,channel="",token="",tokenExpires=0,expiryTimer=0,requestTimer=0,presentationTimer=0,pendingResponse=null,startedAt=0,destroyed=false,state="idle";
    function setState(next,message=""){
      state=next;entry.dataset.state=next;entry.classList.toggle("epocha-verified",next==="verified");
      if(next==="loading")for(const animation of entry.getAnimations({subtree:true})){animation.currentTime=0;animation.play()}
      entry.setAttribute("aria-checked",String(next==="verified"));entry.setAttribute("aria-busy",String(next==="loading"));entry.setAttribute("aria-disabled",String(next==="loading"||next==="verified"));
      status.textContent=message;status.classList.toggle("epocha-status-visible",next==="error"||next==="expired");
    }
    function clearToken(){token="";tokenExpires=0;clearTimeout(expiryTimer);expiryTimer=0;clearTimeout(presentationTimer);presentationTimer=0;pendingResponse=null;}
    function close(){clearTimeout(requestTimer);requestTimer=0;if(dialog?.open)dialog.close();if(frame){frame.remove();frame=null}channel="";}
    function expire(){clearToken();close();setState("expired","Verification expired. Click to try again.");options.onExpire?.();}
    function fail(){clearToken();close();setState("error","Couldn't verify. Click to try again.");}
    function open(){
      if(destroyed||state==="loading"||state==="verified"&&token&&Date.now()<tokenExpires)return;
      clearToken();close();startedAt=performance.now();setState("loading","Verifying…");options.onExpire?.();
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
        close();pendingResponse=data;
        // Preserve the observed motion even when the API is fast, without granting success before it.
        const minimum=inline&&!matchMedia('(prefers-reduced-motion: reduce)').matches?800:0;
        presentationTimer=setTimeout(()=>{
          presentationTimer=0;const result=pendingResponse;pendingResponse=null;
          if(destroyed||state!=="loading"||!result)return;
          if(result.expires*1000<=Date.now()){expire();return}
          token=result.response;tokenExpires=result.expires*1000;setState("verified","Verification complete.");
          expiryTimer=setTimeout(expire,Math.max(0,tokenExpires-Date.now()));options.onSuccess?.(token,{assurance:result.assurance,expires:result.expires});
        },Math.max(0,minimum-(performance.now()-startedAt)));
      }
    }
    setState("idle");entry.addEventListener("click",open);window.addEventListener("message",receive);
    return {open,reset(){if(destroyed)return;clearToken();close();setState("idle");options.onExpire?.()},getResponse(){if(destroyed)return "";if(token&&Date.now()>=tokenExpires)expire();return token},destroy(){if(destroyed)return;destroyed=true;clearToken();close();window.removeEventListener("message",receive);entry.removeEventListener("click",open);root.remove()}};
  }};
})();
