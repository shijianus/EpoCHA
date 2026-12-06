// Run against a Linux Firefox BiDi session. Read each screenshot and type its
// letters on stdin. The check uses only public UI and normal verification.
import assert from "node:assert/strict";
import {mkdir, writeFile} from "node:fs/promises";
import {join} from "node:path";
import {createInterface} from "node:readline/promises";
import {setTimeout as delay} from "node:timers/promises";

const base = new URL(process.env.PREVIEW_URL).origin;
const kind = process.env.LETTERS_VARIANT || "letters";
assert.ok(["letters", "letters-veil"].includes(kind), "unknown letters variant");
const mixed = kind === "letters-veil";
const out = process.env.EVIDENCE_DIR;
await mkdir(out, {recursive:true});
const reader = createInterface({input:process.stdin, output:process.stdout});
const ws = new WebSocket(process.env.BIDI_URL || "ws://127.0.0.1:9223/session");
await new Promise((resolve,reject) => {
  ws.addEventListener("open",resolve,{once:true});
  ws.addEventListener("error",reject,{once:true});
});
let sequence = 0, top, frame;
const pending = new Map();
ws.addEventListener("message", event => {
  const m = JSON.parse(event.data), call = pending.get(m.id);
  if (!call) return;
  pending.delete(m.id);
  clearTimeout(call.timer);
  if (m.type === "error") call.reject(Error(m.error + ": " + m.message));
  else call.resolve(m.result);
});
function cmd(method, params = {}) {
  return new Promise((resolve,reject) => {
    const id = ++sequence;
    const timer = setTimeout(() => { pending.delete(id); reject(Error(method + " timed out")); },15000);
    pending.set(id,{resolve,reject,timer});
    ws.send(JSON.stringify({id,method,params}));
  });
}
async function evaluate(expression, context = frame) {
  const r = await cmd("script.evaluate",{expression,target:{context},awaitPromise:true});
  if (r.type === "exception") throw Error(r.exceptionDetails.text);
  return r.result.value;
}
async function until(expression, context = frame) {
  const deadline = Date.now()+25000;
  do {
    if (await evaluate(expression,context)) return;
    await delay(70);
  } while (Date.now()<deadline);
  throw Error("Timed out waiting for " + expression);
}
async function keys(value) {
  const actions = [...value].flatMap(key => [{type:"keyDown",value:key},{type:"keyUp",value:key}]);
  await cmd("input.performActions",{context:top,actions:[{id:"keyboard",type:"key",actions}]});
}
async function open() {
  await evaluate("document.querySelector('.epocha-entry').focus()",top);
  await keys("\uE007");
  await until("!!document.querySelector('dialog[open]')",top);
  const tree = await cmd("browsingContext.getTree",{root:top});
  frame = tree.contexts[0].children.find(c => new URL(c.url).pathname === "/" + kind + "-frame").context;
  await until("!!document.querySelector('#sample[data-ready]')");
}
async function shot(name) {
  await evaluate("Promise.all([...document.querySelectorAll('dialog[open]')].flatMap(d=>d.getAnimations()).map(a=>a.finished.catch(()=>{})))",top);
  await evaluate("new Promise(done=>requestAnimationFrame(()=>requestAnimationFrame(done)))",top);
  const path = join(out,name + ".png");
  const r = await cmd("browsingContext.captureScreenshot",{context:top});
  await writeFile(path,Buffer.from(r.data,"base64"));
  console.log(path);
}
async function readLetters(name) {
  await shot(name);
  const strip = await evaluate(`(async()=>{
    const source=document.getElementById("sample");
    const strip=document.createElement("canvas");
    strip.width=source.width; strip.height=source.height*3;
    const brush=strip.getContext("2d");
    for(let i=0;i<3;i++) {
      brush.drawImage(source,0,i*source.height);
      await new Promise(done=>setTimeout(done,350));
    }
    return strip.toDataURL("image/png").split(",")[1];
  })()`);
  await writeFile(join(out,name+"-phases.png"),Buffer.from(strip,"base64"));
  const answer = (await reader.question("Read the six characters from the screenshot: ")).trim();
  assert.match(answer, mixed ? /^[A-Za-z0-9]{6}$/ : /^[A-Za-z]{6}$/);
  return mixed ? answer : answer.toLowerCase();
}
async function submit(answer) {
  await evaluate("document.getElementById('answer').focus()");
  await keys(answer);
  await until("!document.getElementById('submit').disabled");
  await keys("\uE007");
}
try {
  await cmd("session.new",{capabilities:{alwaysMatch:{}}});
  top = (await cmd("browsingContext.create",{type:"tab"})).context;
  await cmd("browsingContext.navigate",{context:top,url:base+"/library",wait:"complete"});
  const link = JSON.stringify(`a[href="/play/${kind}"]`);
  await until(`!!document.querySelector(${link})`,top);
  await evaluate(`document.querySelector(${link}).click()`,top);
  await until("!!document.querySelector('.epocha-entry')",top);
  await open();
  assert.equal(await evaluate("document.getElementById('answer').autocapitalize"), mixed ? "none" : "characters");
  await until("!document.getElementById('motion').disabled");
  const snapshot = "document.getElementById('sample').toDataURL()";
  if (await evaluate("matchMedia('(prefers-reduced-motion:reduce)').matches")) {
    const initial = await evaluate(snapshot);
    await delay(350);
    assert.equal(await evaluate(snapshot),initial,"reduced motion must start still");
    await evaluate("document.getElementById('motion').click()");
  }
  const moving = await evaluate(snapshot);
  await delay(350);
  assert.notEqual(await evaluate(snapshot),moving);
  await evaluate("document.getElementById('motion').click()");
  const still = await evaluate(snapshot);
  await delay(350);
  assert.equal(await evaluate(snapshot),still);
  for (const [width,height] of [[1280,800],[320,480],[360,640],[414,896],[568,320],[667,320],[320,320],[375,667]]) {
    await cmd("browsingContext.setViewport",{context:top,viewport:{width,height},devicePixelRatio:1});
    await until("document.documentElement.scrollWidth<=innerWidth && document.documentElement.scrollHeight<=innerHeight");
    assert.equal(await evaluate(`(()=>{
      const rect=id=>document.getElementById(id).getBoundingClientRect();
      const boxes=["sample","answer","submit","motion","refresh"].map(rect);
      return boxes.every(r=>r.width>=44 && r.height>=44 && r.top>=0 && r.bottom<=innerHeight+1 &&
        r.left>=0 && r.right<=innerWidth+1) && (rect("sample").bottom<=rect("answer").top || rect("sample").right<=rect("answer").left) &&
        rect("answer").right<=rect("submit").left && rect("submit").bottom<=rect("refresh").top;
    })()`),true,"control geometry at "+width+"x"+height);
    assert.equal(await evaluate(snapshot),still,"resizing changed paused challenge");
  }
  await evaluate("document.getElementById('refresh').click()");
  await until("!!document.querySelector('#sample[data-ready]')");
  assert.notEqual(await evaluate(snapshot),still);
  await evaluate("document.getElementById('answer').focus()");
  await keys("12ab");
  assert.equal(await evaluate("document.getElementById('submit').disabled"),true);
  await keys("\uE00C"); // Escape
  await until("!document.querySelector('iframe') && document.activeElement.matches('.epocha-entry')",top);
  await open();
  const first = await readLetters("before-retry");
  await submit((first[0]==="a"?"b":"a")+first.slice(1));
  await until("!!document.querySelector('#sample[data-ready]') && document.getElementById('feedback').textContent.includes('已换一题') && document.getElementById('answer').value===''");
  await submit(await readLetters("new-challenge"));
  await until("document.querySelector('.epocha-entry').getAttribute('aria-checked')==='true' && document.querySelector('#hold-widget').dataset.verification==='accepted' && !document.querySelector('iframe')",top);
  await shot("verified");
  console.log("PASS Linux Firefox: library, motion, pause, eight viewports, refresh, keyboard, cancel, wrong answer, fresh challenge, redeem and business verification.");
} finally {
  reader.close();
  if (top) await cmd("browsingContext.close",{context:top}).catch(()=>{});
  await cmd("session.end").catch(()=>{});
  ws.close();
}
import './linux-only.mjs';
