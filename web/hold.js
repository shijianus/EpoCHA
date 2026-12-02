"use strict";
(()=>{
  const base=new URL(document.currentScript.src).origin;
  const css=document.createElement("link");css.rel="stylesheet";css.href=base+"/hold-host.css";document.head.append(css);
  const api=window.EpoCHA||(window.EpoCHA={});
  api.mountHold=function(container,options={}){
    if(typeof container==="string")container=document.querySelector(container);
    if(!(container instanceof HTMLElement)||typeof options.siteKey!=="string"||!options.siteKey||options.siteKey.length>80)throw new TypeError("EpoCHA requires a container and siteKey");
    const root=document.createElement("div");root.className="epocanvas-host";container.append(root);
    let frame=null,channel="",response="",expires=0,timer=0,destroyed=false;
    function discard(){clearTimeout(timer);timer=0;response="";expires=0;channel="";frame?.remove();frame=null}
    function open(){
      if(destroyed)return;discard();options.onExpire?.();if(destroyed)return;
      channel="epocanvas-"+crypto.randomUUID();frame=document.createElement("iframe");frame.className="epocanvas-frame";frame.title="EpoCanvas press and hold verification";frame.referrerPolicy="origin";frame.height="374";
      const url=new URL(base+"/hold-frame");url.search=new URLSearchParams({site:options.siteKey,origin:location.origin,channel,level:options.level||"easy",account:String(options.accountLabel||"").slice(0,80)});frame.src=url.href;root.append(frame);
    }
    function expire(){response="";expires=0;clearTimeout(timer);frame?.contentWindow?.postMessage({channel,action:"expired"},base);options.onExpire?.()}
    function receive(event){
      if(destroyed||!frame||event.source!==frame.contentWindow||event.origin!==base||event.data?.channel!==channel)return;
      const data=event.data;
      if(data.action==="resize"&&Number.isFinite(data.height)){frame.height=String(Math.min(1600,Math.max(240,Math.ceil(data.height))));return}
      if(data.action==="cancel"){discard();options.onExpire?.();options.onCancel?.();return}
      if(data.action==="reset"){response="";expires=0;clearTimeout(timer);options.onExpire?.();return}
      if(data.action==="error"){response="";expires=0;clearTimeout(timer);options.onExpire?.();options.onError?.("verification-unavailable");return}
      if(data.action!=="success"||response||typeof data.response!=="string"||data.response.length<1||data.response.length>2048||!Number.isInteger(data.expires)||data.expires*1000<=Date.now()||data.expires*1000>Date.now()+180000)return;
      response=data.response;expires=data.expires*1000;timer=setTimeout(expire,expires-Date.now());options.onSuccess?.(response,{expires:data.expires,assurance:data.assurance,deadlineAt:data.deadlineAt});
    }
    window.addEventListener("message",receive);open();
    return {open,reset:open,getResponse(){if(destroyed)return "";if(response&&Date.now()>=expires)expire();return response},destroy(){if(destroyed)return;destroyed=true;discard();window.removeEventListener("message",receive);root.remove()}};
  };
})();
