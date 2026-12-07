import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { readFile, mkdtemp, writeFile, rm } from "node:fs/promises";
import { once } from "node:events";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";

assert.equal(process.platform, "linux", "Linux browser execution required");
const [base, evidence] = process.argv.slice(2);
const profile = await mkdtemp(join(tmpdir(), "epocha-text-recognition-20261207-"));
const chromium = spawn("chromium", [
  "--headless", "--no-sandbox", "--disable-dev-shm-usage",
  "--remote-debugging-port=0", "--user-data-dir=" + profile, "about:blank"
], {stdio: "ignore"});
const chromiumExit = once(chromium, "exit");
let ws;

async function until(description, operation, timeout = 15000) {
  const cutoff = Date.now() + timeout;
  do {
    const value = await operation();
    if (value) return value;
    await delay(70);
  } while (Date.now() < cutoff);
  throw Error("Timed out: " + description);
}

try {
  const settings = await until("DevTools port", () => readFile(join(profile, "DevToolsActivePort"), "utf8").catch(() => false));
  const port = settings.split("\n")[0];
  const targets = await fetch("http://127.0.0.1:" + port + "/json/list").then(r => r.json());
  ws = new WebSocket(targets.find(t => t.type === "page").webSocketDebuggerUrl);
  await once(ws, "open");
  let sequence = 0;
  const listeners = new Map();
  const statuses = [];
  ws.addEventListener("message", ({data}) => {
    const m = JSON.parse(data);
    if (m.method === "Network.responseReceived") {
      const url = new URL(m.params.response.url);
      if (url.origin === base && url.pathname.startsWith("/api/")) statuses.push([url.pathname, m.params.response.status]);
    }
    if (m.id && listeners.has(m.id)) {
      const {resolve,reject} = listeners.get(m.id);
      listeners.delete(m.id);
      if (m.error) reject(Error(String(m.error.message)));
      else resolve(m.result);
    }
  });
  const call = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++sequence;
    listeners.set(id,{resolve,reject});
    ws.send(JSON.stringify({id,method,params}));
  });
  const evaluate = async expression => {
    const r = await call("Runtime.evaluate", {expression, returnByValue: true});
    if (r.exceptionDetails) throw Error(r.exceptionDetails.exception?.description || r.exceptionDetails.text);
    return r.result.value;
  };
  const frame = "(document.querySelector('iframe')?.contentDocument)";
  const lookup = selector => frame + "?.querySelector(" + JSON.stringify(selector) + ")";
  const exists = selector => evaluate("!!" + lookup(selector));
  const viewport = (width, height) => call("Emulation.setDeviceMetricsOverride",{width,height,deviceScaleFactor:1,mobile:false});
  const key = async (name, code, number) => {
    for (const type of ["keyDown","keyUp"]) {
      await call("Input.dispatchKeyEvent",{type,key:name,code,windowsVirtualKeyCode:number,nativeVirtualKeyCode:number,...(name==="Enter" && type==="keyDown" ? {text:"\r",unmodifiedText:"\r"} : {})});
    }
  };
  const enter = () => key("Enter","Enter",13);
  const screenshot = async (file, canvasOnly = false) => {
    const data = canvasOnly ?
      (await evaluate(lookup("#sample") + ".toDataURL().split(',')[1]")) :
      (await call("Page.captureScreenshot",{format:"png"})).data;
    await writeFile(join(evidence,file),Buffer.from(data,"base64"));
  };

  await call("Network.enable");
  await call("Page.enable");
  await call("Emulation.setEmulatedMedia",{features:[{name:"prefers-reduced-motion",value:"reduce"}]});
  await viewport(375,667);
  const nav = await call("Page.navigate",{url:base + "/play/text-recognition"});
  assert.equal(nav.errorText,undefined);
  await until("verification entry",() => evaluate("!!document.querySelector('.epocha-entry')"));
  assert.equal(await evaluate("document.title"),"二维扰字 · EpoCHA");
  assert.equal(await evaluate("EpoCHA.mountTextRecognition === EpoCHA.mountLetters && EpoCHA.mountLetters === EpoCHA.mountVeiledLetters"),true);
  assert.equal(await evaluate("Array.from(document.querySelector('#preview-mode').options, option=>option.value).join(',')"),"classic,easy,standard,enhanced,hell");
  for (const level of ["classic","easy","standard","enhanced","hell"]) {
    await viewport(375,667);
    await evaluate("(() => { const select = document.getElementById('preview-mode'); select.value = " +
      JSON.stringify(level) + "; select.dispatchEvent(new Event('change')); document.querySelector('.epocha-entry').focus(); })()");
    await evaluate("document.querySelector('.epocha-entry').click()");
    await until("canvas " + level,()=>exists("#sample[data-ready]")).catch(async error => { console.log(await evaluate("({ title:document.title, frame:!!document.querySelector('iframe'), frameTitle:document.querySelector('iframe')?.contentDocument?.title, status:[...document.querySelectorAll('[role=status]')].map(x=>x.textContent) })"), statuses); throw error; });
    await until("visible modal " + level,()=>evaluate("document.querySelector('dialog')?.open === true"));
    assert.equal(await evaluate(lookup("#answer") + ".autocapitalize"),"none");
    const geometry = frame + " && [" +
      ["#sample","#answer","#submit","#motion","#refresh"].map(lookup).join(",") +
      "].every(e => { const r=e.getBoundingClientRect(), w=e.ownerDocument.defaultView; " +
      "return r.left >= 0 && r.right <= w.innerWidth+1 && r.top >= 0 && r.bottom <= w.innerHeight+1 && r.height >= 44; })";
    assert.equal(await evaluate(geometry),true);
    await viewport(667,320);
    await until("landscape layout",() => evaluate(geometry));
    await evaluate(lookup("#answer") + ".focus()");
    await until("focused answer " + level,()=>evaluate("document.activeElement === document.querySelector('iframe') && " + frame + ".activeElement?.id === 'answer'"));
    await key("Escape","Escape",27);
    await until("focus restored " + level,()=>evaluate("!document.querySelector('iframe') && document.activeElement.matches('.epocha-entry')"));
    console.log("PASS viewport and focus " + level);
  }
  console.log("PASS five levels and portrait / landscape layouts on Linux");
  await viewport(375,667);
  await evaluate("(() => { const select=document.getElementById('preview-mode'); select.value='hell'; select.dispatchEvent(new Event('change')); document.querySelector('.epocha-entry').focus(); })()");
  await enter();
  await until("hell canvas",()=>exists("#sample[data-ready]"));
  const pixels = () => evaluate(lookup("#sample") + ".toDataURL()");
  const first = await pixels();
  await delay(450);
  assert.equal(await pixels(),first);
  await evaluate(lookup("#motion") + ".click()");
  await until("motion frames",async () => (await pixels()) !== first);
  await evaluate(lookup("#motion") + ".click()");
  const paused = await pixels();
  await delay(450);
  assert.equal(await pixels(),paused);
  assert.equal(await evaluate(lookup('#sample')+".getContext('2d').filter"),'none');
  assert.equal(await evaluate("(() => { let e="+lookup('#sample')+"; for (;e;e=e.parentElement) { if (getComputedStyle(e).filter !== 'none') return false; } return true; })()"),true);
  await evaluate(lookup("#refresh") + ".click()");
  await until("refreshed canvas",()=>exists("#sample[data-ready]"));
  assert.notEqual(await pixels(),paused);
  await evaluate(lookup("#answer") + ".focus()");
  await call("Input.insertText",{text:"aaaaa"});
  assert.equal(await evaluate(lookup("#submit") + ".disabled"),true);
  await call("Input.insertText",{text:"a"});
  await until("wrong answer ready",()=>exists("#submit:enabled"));
  await enter();
  await until("wrong answer consumed and a fresh canvas",()=>evaluate(
    "!!" + lookup("#sample[data-ready]") + " && " + lookup("#feedback") + ".textContent.includes('已换一题')"));
  assert.equal(await evaluate(lookup("#answer") + ".value"),"");
  await screenshot("browser-prompt.png",true);
  await evaluate(lookup("#motion") + ".click()");
  await delay(540);
  await evaluate(lookup("#motion") + ".click()");
  await screenshot("browser-prompt-alt.png",true);
  console.log("PASS reduced motion, resume, pause, refresh and wrong-answer retry on Linux");
  console.log("Reading checkpoint: browser-prompt.png");
  const attempts = [];
  for (let attempt=1; attempt<=3; attempt++) {
    await screenshot(`answer-${attempt}.png`,true);
    const answer=await until('read of image '+attempt,()=>readFile(join(evidence,`answer-${attempt}.in`),'utf8').catch(()=>false),190000);
    const input=answer.trim();
    assert.match(input,/^[a-zA-Z0-9]{6}$/);
    await evaluate(lookup('#answer')+'.focus()');
    await call('Input.insertText',{text:input});
    await until('answer ready',()=>exists('#submit:enabled'));
    await enter();
    const outcome=await until('verification result',()=>evaluate(
      "document.querySelector('#hold-widget').dataset.verification || ("+lookup('#feedback')+"?.textContent.includes('已换一题') ? 'retried' : '')"));
    attempts.push({attempt,outcome});
    console.log('ANSWER_ATTEMPT='+attempt+' OUTCOME='+outcome);
    if (outcome==='accepted') break;
    await until('fresh canvas after incorrect reading',()=>exists('#sample[data-ready]'));
  }
  assert.equal(attempts.at(-1).outcome,'accepted');
  assert.ok(statuses.some(([url,status])=>url==="/api/redeem" && status===400));
  assert.ok(statuses.some(([url,status])=>url==="/api/redeem" && status===200));
  assert.ok(statuses.some(([url,status])=>url==="/api/demo/verify" && status===200));
  await screenshot("browser-verified.png");
  await writeFile(join(evidence,"result.json"),JSON.stringify({platform:process.platform,arch:process.arch,node:process.version,url:base+"/play/text-recognition",userAgent:await evaluate("navigator.userAgent"),levels:["classic","easy","standard","enhanced","hell"],viewports:[[375,667],[667,320]],reducedMotion:true,pauseResume:true,refresh:true,wrongAnswerRejected:true,correctAnswerAccepted:true,networkStatuses:statuses,answerAttempts:attempts,completedAt:new Date().toISOString()},null,2)+"\n");
  console.log("PASS correct case preserved, redeem HTTP 200, business verification HTTP 200, entry accepted");
} finally {
  ws?.close();
  if (chromium.exitCode === null) chromium.kill();
  await chromiumExit;
  await rm(profile,{recursive:true,force:true,maxRetries:10,retryDelay:200});
}


