"use strict";
(()=>{
  const api=new URL(document.currentScript.src).origin;
  const style=document.createElement("link");style.rel="stylesheet";style.href=api+"/embed.css";document.head.append(style);
  let sequence=0;
  window.EpoCHA={mount(container,options={}){
    if(typeof container==="string")container=document.querySelector(container);
    if(!(container instanceof HTMLElement)||!options.siteKey)throw new TypeError("EpoCHA requires a container and siteKey");
    const root=document.createElement("div");root.className="epocha-embed";
    const entry=document.createElement("button");entry.type="button";entry.className="epocha-entry";entry.innerHTML='<span class="epocha-box" aria-hidden="true"></span><span class="epocha-entry-label">我不是机器人</span><span class="epocha-brand" aria-hidden="true">E<small>EpoCHA</small></span>';
    const dialog=document.createElement("dialog");dialog.className="epocha-dialog";dialog.setAttribute("aria-label","EpoCHA 验证");root.append(entry,dialog);container.append(root);
    const channel="epocha-"+(++sequence)+"-"+crypto.randomUUID();let frame=null,token="",tokenExpires=0,timer=0,destroyed=false;
    function clear(){token="";tokenExpires=0;clearTimeout(timer);entry.classList.remove("epocha-verified");entry.querySelector(".epocha-entry-label").textContent="我不是机器人";options.onExpire?.();}
    function close(){if(dialog.open)dialog.close();if(frame){frame.remove();frame=null}entry.focus();}
    function open(){if(destroyed)return;clear();if(frame)frame.remove();frame=document.createElement("iframe");frame.title="EpoCHA 验证任务";frame.referrerPolicy="origin";const u=new URL(api+"/frame");u.search=new URLSearchParams({site:options.siteKey,origin:location.origin,level:options.level||"easy",type:options.type||"entry",mode:options.mode||"visual",channel}).toString();frame.src=u.href;dialog.append(frame);if(!dialog.open)dialog.showModal();}
    function receive(event){if(destroyed||event.origin!==api||event.source!==frame?.contentWindow||event.data?.channel!==channel)return;const data=event.data;if(data.action==="close"){close();return}if(data.action==="resize"&&Number.isFinite(data.height)){frame.height=String(Math.min(2400,Math.max(280,data.height+1)));return}if(data.action==="success"&&typeof data.response==="string"&&data.response.length<2048&&Number.isInteger(data.expires)){if(data.expires*1000<=Date.now())return;token=data.response;tokenExpires=data.expires*1000;entry.classList.add("epocha-verified");entry.querySelector(".epocha-entry-label").textContent="验证已完成";timer=setTimeout(clear,Math.max(0,data.expires*1000-Date.now()));close();options.onSuccess?.(token,{assurance:data.assurance,expires:data.expires});}}
    entry.addEventListener("click",open);dialog.addEventListener("cancel",event=>{event.preventDefault();close()});window.addEventListener("message",receive);
    return {open,reset(){clear();close()},getResponse(){if(token&&Date.now()>=tokenExpires)clear();return token},destroy(){if(destroyed)return;destroyed=true;clearTimeout(timer);window.removeEventListener("message",receive);close();root.remove()}};
  }};
})();
