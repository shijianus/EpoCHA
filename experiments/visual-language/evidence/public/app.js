"use strict";
const definitions={negative:["正负空间","字形穿过明暗载体，在同一字内交换图与底的关系。"],deconstructed:["解构字形","斜向接缝把字拆为错位部件，以位置和异色保留部件关系。"],contour:["轮廓字形","全部六字由空心轮廓与分离的细描边构成，内部保留底色。"],fragmented:["分段字形","字形位置保持稳定，多条窄断带把连续笔画分为离散段。"],gestalt:["视觉补全","单一、可见的遮挡物穿过字面，读者需要连接两侧的结构。"],texture:["纹理字形","内外纹理由方向和密度形成字面，不用统一实心填充。"],r027:["R027 基准","未改动的 R027 渲染器重新生成；同答案逐档配对，展示第一帧。"]};
let manifest=[],mode="negative";
const requested=new URL(location.href).searchParams;
if(Object.hasOwn(definitions,requested.get('mode')))mode=requested.get('mode');
if(['classic','easy','standard','enhanced','hell'].includes(requested.get('level')))document.querySelector('#level').value=requested.get('level');
const $=s=>document.querySelector(s);
for(const [id,[name]] of Object.entries(definitions)){const b=document.createElement("button");b.textContent=name;b.dataset.mode=id;b.setAttribute("aria-pressed",String(id===mode));b.onclick=()=>{mode=id;render()};$("#modes").append(b)}
function render(){
 document.querySelectorAll("#modes button").forEach(b=>b.setAttribute("aria-pressed",String(b.dataset.mode===mode)));
 $("#mode-title").textContent=definitions[mode][0];$("#mode-detail").textContent=definitions[mode][1];
 const records=manifest.filter(r=>r.mode===mode&&r.level===$("#level").value);$("#samples").replaceChildren();
 for(const r of records){const card=document.createElement("article");card.className="card";const im=document.createElement("img");im.src=r.image;im.alt="六位字符样本 "+r.id;im.width=264;im.height=96;card.append(im);const label=document.createElement("div");label.className="id";const a=document.createElement("span");a.textContent=r.id;const b=document.createElement("span");b.textContent="264 × 96";label.append(a,b);card.append(label);
  if($("#paired").checked&&mode!=="r027"){const base=manifest.find(b=>b.mode==="r027"&&b.id===r.id),box=document.createElement("div");box.className="baseline";const small=document.createElement("small");small.textContent="R027 / 同答案";const img=document.createElement("img");img.src=base.image;img.alt="R027 配对基准 "+r.id;box.append(small,img);card.append(box)}
  $("#samples").append(card)
 }$("#status").textContent=records.length+" 张样本；模式按独立批次生成，无实心回退。"
}
$("#level").onchange=render;$("#paired").onchange=render;
fetch("manifest.json").then(r=>{if(!r.ok)throw Error("manifest");return r.json()}).then(data=>{manifest=data;render()}).catch(()=>{$("#status").textContent="样本加载失败，请稍后重试。"});
