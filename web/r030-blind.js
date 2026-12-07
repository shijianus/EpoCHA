"use strict";
const $=s=>document.querySelector(s);
let sessions=[],trials=[],responses=[],index=0,start=0,participant="",busy=false,hiddenAt=0,hiddenMS=0;
const random=n=>{const bound=Math.floor(4294967296/n)*n;let v;do{v=crypto.getRandomValues(new Uint32Array(1))[0]}while(v>=bound);return v%n};
$("#consent").onchange=()=>{$("#begin").disabled=!$("#consent").checked||!sessions.length};
fetch('blind-manifest.json').then(r=>{if(!r.ok)throw Error('manifest');return r.json()}).then(r=>{sessions=r.sessions;$("#begin").disabled=!$("#consent").checked}).catch(()=>{$("#trial-status").textContent="题面加载失败，请稍后重试。"});
$("#begin").onclick=async()=>{
 if(!$("#consent").checked||!sessions.length)return;
 trials=[...sessions[random(sessions.length)]];participant=crypto.randomUUID();responses=[];index=0;
 $("#welcome").hidden=true;$("#study").hidden=false;await show()
};
async function show(){
 busy=true;$("#next").disabled=true;$("#skip").disabled=true;$("#trial-status").textContent="";$("#answer").value="";
 if(index===trials.length){$("#study").hidden=true;$("#trial-status").textContent="本轮已完成，请导出记录交给组织者。";$("#export").hidden=false;return}
 $("#progress").textContent=`第 ${index+1} / ${trials.length} 题`;
 const im=$("#trial-image");im.src=trials[index].image;
 try{await im.decode();start=performance.now();hiddenMS=0;hiddenAt=document.hidden?start:0;busy=false;$("#next").disabled=false;$("#skip").disabled=false;$("#answer").focus()}
 catch{$("#trial-status").textContent="图片加载失败，本轮暂时停止。请联系组织者。"}
}
document.addEventListener('visibilitychange',()=>{if(busy)return;if(document.hidden){hiddenAt=performance.now()}else if(hiddenAt){hiddenMS+=performance.now()-hiddenAt;hiddenAt=0}});
async function record(skipped){
 if(busy)return;const answer=$("#answer").value;
 if(!skipped&&!/^[A-Za-z0-9]{6}$/.test(answer)){$("#trial-status").textContent="请输入六位英文字母或数字，或选择跳过。";return}
 busy=true;const now=performance.now(),r=$("#trial-image").getBoundingClientRect();
 responses.push({image:trials[index].image,answer:skipped?"":answer,skipped,duration_ms:now-start,hidden_ms:hiddenMS+(hiddenAt?now-hiddenAt:0),viewport:[innerWidth,innerHeight],display:[r.width,r.height],dpr:devicePixelRatio});index++;await show()
}
$("#next").onclick=()=>record(false);$("#skip").onclick=()=>record(true);$("#answer").onkeydown=e=>{if(e.key==='Enter'){e.preventDefault();record(false)}};
$("#export").onclick=()=>{const data={participant,study:'R030-independent-still-reading',completed:responses.length===trials.length,agent_generated:false,self_reported_no_preview:$("#consent").checked,user_agent:navigator.userAgent,responses};const url=URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:'application/json'})),a=document.createElement('a');a.href=url;a.download='epocha-reading-'+participant+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000)};
