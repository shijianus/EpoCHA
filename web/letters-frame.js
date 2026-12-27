"use strict";
(() => {
  const byID = id => document.getElementById(id);
  const params = new URLSearchParams(location.search);
  const origin = params.get("origin"), channel = params.get("channel");
  const input = byID("answer"), submit = byID("submit"), refresh = byID("refresh");
  const canvas = byID("sample"), ctx = canvas.getContext("2d");
  const instruction = byID("instruction");
  const depth = location.pathname === "/depth-letters-frame";
  const kind = depth ? "depth-letters" : "text-recognition";
  const level = params.get("level") || (depth ? "standard" : "easy");
  const modes = [...new Set(params.getAll("render_mode"))];
  if (!depth && level !== "hell" && !modes.length) modes.push("r027");
  function validMode(mode) {
    if (level !== "hell") return mode === "r027";
    return ["adaptive-negative", "relief", "adaptive", "negative", "deconstructed", "contour", "fragmented", "gestalt", "texture"].includes(mode);
  }
  let nextMode = 0;
  const motion = byID("motion"), preference = matchMedia("(prefers-reduced-motion: reduce)");
  const feedback = byID("feedback");
  const account = byID("account");
  account.textContent = (params.get("account") || "").trim().slice(0, 80);
  account.hidden = !account.textContent;

  let controller, question, atlas, frame = 0, clock, expiry, proof = "";
  let paused = preference.matches, busy = false, presented = false;
  let slow = preference.matches, elapsed = 0, lastTick, animation;
  const scanning = () => question?.render_mode === "adaptive";
  function post(action, data = {}) { parent.postMessage({channel, action, ...data}, origin); }
  function present() {
    if (presented) return;
    presented = true;
    requestAnimationFrame(() => post("present"));
  }
  function paint() {
    const current = question?.presentation === "static" ? 0 : frame;
    ctx.drawImage(atlas, current % 4 * canvas.width, Math.floor(current / 4) * canvas.height,
      canvas.width, canvas.height, 0, 0, canvas.width, canvas.height);
  }
  function paintScan() {
    coldScan.paint(ctx, atlas, elapsed, preference.matches);
  }
  function tick(now) {
    if (lastTick !== undefined) elapsed = (elapsed + (now - lastTick) * (slow ? .5 : 1)) % coldScan.period;
    lastTick = now;
    paintScan();
    animation = requestAnimationFrame(tick);
  }
  function stopPlayback() {
    clearInterval(clock);
    if (animation !== undefined) cancelAnimationFrame(animation);
    animation = lastTick = undefined;
  }
  function playback() {
    stopPlayback();
    if (!atlas) return;
    motion.disabled = question.presentation === "static";
    if (motion.disabled) {
      motion.textContent = "静态实验模式";
      return;
    }
    if (depth) {
      motion.textContent = paused ? "播放" : "暂停";
      if (!paused && !document.hidden) clock = setInterval(() => depthLetters.advance(atlas), 50);
      return;
    }
    if (scanning()) {
      motion.textContent = slow ? "恢复速度（1×）" : "放慢速度（0.5×）";
      if (!document.hidden) animation = requestAnimationFrame(tick);
      return;
    }
    motion.textContent = paused ? "播放动画" : "暂停动画";
    if (!paused && !document.hidden) {
      clock = setInterval(() => { frame = (frame + 1) % 12; paint(); }, 180);
    }
  }
  function enabled() {
    const format = depth ? /^[A-HJ-NP-Za-hj-np-z2-9]{4}$/ : question?.case_sensitive === true ? /^[A-Za-z0-9]{6}$/ : /^[A-Za-z]{6}$/;
    submit.disabled = busy || !proof || !format.test(input.value);
  }
  function clear() {
    controller?.abort();
    clearTimeout(expiry);
    stopPlayback();
    question = atlas = null;
    elapsed = frame = 0;
    motion.textContent = depth ? "播放" : "动画速度";
    if (depth) depthLetters.slider.disabled = true;
    proof = "";
    busy = false;
    input.value = "";
    input.disabled = motion.disabled = submit.disabled = true;
    refresh.disabled = false;
    delete canvas.dataset.ready;
    delete canvas.dataset.renderMode;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
  }
  function unavailable(message) {
    clear();
    feedback.textContent = message;
    present();
  }
  // Private preview gateways require their own cookie. The query parameter
  // alone cannot establish the embedding page's identity.
  let credentials = "omit";
  if (origin === location.origin) {
    try {
      if (parent.location.origin === origin && parent.location.pathname === "/play/" + kind) {
        credentials = "same-origin";
      }
    } catch { /* Cross-origin parents cannot be inspected. */ }
  }
  async function api(path, body, signal) {
    const reply = await fetch(path, {method:"POST", credentials, signal,
      headers:{"Content-Type":"application/json"}, body:JSON.stringify(body)});
    if (!reply.ok) throw Error(String(reply.status));
    return reply.json();
  }
  async function load(message = "", replace = "") {
    clear();
    controller = new AbortController();
    const {signal} = controller;
    refresh.disabled = true;
    feedback.textContent = message || "正在准备题面…";
    try {
      const requested = modes[nextMode];
      if (modes.length) nextMode = (nextMode + 1) % modes.length;
      // Without a selection the site's authorization, not the demo catalog, decides the hell default.
      const q = await api("/api/challenge", {type:kind, mode:"visual", site_key:params.get("site"),
        origin, level, render_mode:requested, ...(replace ? {replace_challenge:replace} : {})}, signal);
      if (signal.aborted) return;
      if (q.type !== kind || q.mode !== "visual" || q.level !== level || q.mime !== "image/png" ||
          typeof q.challenge !== "string" || !q.challenge || !Number.isSafeInteger(q.expires) || q.expires * 1000 <= Date.now()) throw Error();
      if (depth) {
        const views = await depthLetters.decode(q);
        if (signal.aborted) return;
        if (q.expires * 1000 <= Date.now()) throw Error();
        atlas = views;
        question = q;
        depthLetters.start(views);
      } else {
        if (q.case_sensitive !== true || typeof q.image !== "string" || q.image.length > 87384) throw Error();
        if (!validMode(q.render_mode) || (requested !== undefined && q.render_mode !== requested)) throw Error();
        const still = q.render_mode !== "r027" && q.render_mode !== "adaptive";
        if (q.presentation !== (still ? "static" : "animated")) throw Error();
        const image = new Image();
        image.src = "data:image/png;base64," + q.image;
        await image.decode();
        if (signal.aborted) return;
        if (image.naturalWidth !== (still ? 1 : 4) * canvas.width || image.naturalHeight !== (still ? 1 : 3) * canvas.height) throw Error();
        atlas = image;
        question = q;
        instruction.textContent = scanning() ? "随光带依次输入六位，区分大小写。" : "从左到右输入六位字符，区分大小写。";
        input.autocapitalize = "none";
        canvas.setAttribute("aria-label", scanning() ? "从左到右循环显影的六位大小写字母与数字，可放慢速度" : "六位大小写字母与数字");
        if (scanning()) paintScan(); else paint();
        canvas.dataset.renderMode = q.render_mode;
      }
      canvas.dataset.ready = "true";
      playback();
      input.disabled = refresh.disabled = false;
      input.focus({preventScroll:true});
      feedback.textContent = message;
      expiry = setTimeout(() => unavailable("题目已过期，请换一题。"), q.expires * 1000 - Date.now());
      present();
      const solution = await solveQuestionProof(q.pow, signal);
      if (!signal.aborted) { proof = solution; enabled(); }
    } catch {
      if (!signal.aborted) unavailable("加载失败，请换一题重试。");
    }
  }
  byID("letters-form").addEventListener("submit", async event => {
    event.preventDefault();
    if (!question || submit.disabled || busy) return;
    const {signal} = controller;
    busy = submit.disabled = input.disabled = refresh.disabled = true;
    feedback.textContent = "正在核验…";
    input.setAttribute("aria-invalid", "false");
    try {
      const r = await api("/api/redeem", {challenge:question.challenge, origin, proof, answer:input.value}, signal);
      if (signal.aborted) return;
      clearTimeout(expiry);
      stopPlayback();
      atlas = null;
      motion.disabled = true;
      if (depth) depthLetters.slider.disabled = true;
      post("success", {response:r.response, expires:r.expires, assurance:r.assurance, deadlineAt:Date.now() + 6000});
    } catch (error) {
      if (signal.aborted) return;
      if (error.message === "400") {
        await load("核验未通过，已换一题。");
        input.setAttribute("aria-invalid", "true");
      } else {
        unavailable("核验连接失败，请换一题。");
      }
    }
  });
  input.addEventListener("input", () => { input.setAttribute("aria-invalid", "false"); enabled(); });
  refresh.addEventListener("click", () => load("", question?.expires * 1000 > Date.now() ? question.challenge : ""));
  motion.addEventListener("click", () => {
    if (scanning()) slow = !slow; else paused = !paused;
    playback();
  });
  if (depth) {
    depthLetters.slider.addEventListener("input", () => {
      if (!atlas) return;
      paused = true;
      playback();
      depthLetters.draw(atlas, depthLetters.slider.valueAsNumber);
    });
  }
  preference.addEventListener("change", () => {
    slow = paused = preference.matches;
    if (!depth && paused && atlas && !scanning()) { frame = 0; paint(); }
    playback();
  });
  document.addEventListener("visibilitychange", playback);
  window.addEventListener("pagehide", clear, {once:true});
  let valid = false;
  try { valid = parent !== window && !!channel && channel.length < 100 && new URL(origin).origin === origin &&
    ["http:", "https:"].includes(new URL(origin).protocol); } catch {}
  if (!valid || (depth ? level !== "standard" || modes.length : !modes.every(validMode))) { refresh.disabled = true; feedback.textContent = "请从验证入口打开题目。"; return; }
  document.addEventListener("keydown", event => {
    if (event.key === "Escape") { event.preventDefault(); clear(); post("cancel"); }
  });
  window.addEventListener("message", event => {
    if (event.source === parent && event.origin === origin && event.data?.channel === channel && event.data.action === "confirmed") {
      feedback.textContent = "验证通过。";
    }
  });
  load();
})();
