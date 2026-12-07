"use strict";
(() => {
  const byID = id => document.getElementById(id);
  const params = new URLSearchParams(location.search);
  const origin = params.get("origin"), channel = params.get("channel");
  const input = byID("answer"), submit = byID("submit"), refresh = byID("refresh");
  const canvas = byID("sample"), ctx = canvas.getContext("2d");
  const instruction = byID("instruction");
  const kind = "text-recognition";
  const motion = byID("motion"), preference = matchMedia("(prefers-reduced-motion: reduce)");
  const feedback = byID("feedback");
  const account = byID("account");
  account.textContent = (params.get("account") || "").trim().slice(0, 80);
  account.hidden = !account.textContent;

  let controller, question, atlas, frame = 0, clock, expiry, proof = "";
  let paused = preference.matches, busy = false, presented = false;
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
  function playback() {
    clearInterval(clock);
    if (question?.presentation === "static") {
      motion.textContent = "静态实验模式";
      motion.disabled = true;
      return;
    }
    motion.textContent = paused ? "播放动画" : "暂停动画";
    if (atlas && !paused && !document.hidden) {
      clock = setInterval(() => { frame = (frame + 1) % 12; paint(); }, 180);
    }
  }
  function enabled() {
    const format = question?.case_sensitive === true ? /^[A-Za-z0-9]{6}$/ : /^[A-Za-z]{6}$/;
    submit.disabled = busy || !proof || !format.test(input.value);
  }
  function clear() {
    controller?.abort();
    clearTimeout(expiry);
    clearInterval(clock);
    question = atlas = null;
    frame = 0;
    proof = "";
    busy = false;
    input.value = "";
    input.disabled = motion.disabled = submit.disabled = true;
    refresh.disabled = false;
    delete canvas.dataset.ready;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
  }
  function unavailable(message) {
    clear();
    feedback.textContent = message;
    present();
  }
  async function api(path, body, signal) {
    const reply = await fetch(path, {method:"POST", credentials:"omit", signal,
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
      const q = await api("/api/challenge", {type:kind, mode:"visual", site_key:params.get("site"),
        origin, level:params.get("level") || "easy", render_mode:params.get("render_mode") || "r027",
        ...(replace ? {replace_challenge:replace} : {})}, signal);
      if (signal.aborted) return;
      if (q.type !== kind || q.case_sensitive !== true || q.mime !== "image/png" || typeof q.image !== "string" ||
          q.image.length > 87384 || !Number.isSafeInteger(q.expires) || q.expires * 1000 <= Date.now()) throw Error();
      const image = new Image();
      image.src = "data:image/png;base64," + q.image;
      await image.decode();
      if (signal.aborted) return;
      const still = q.presentation === "static";
      if (q.presentation && !["static", "animated"].includes(q.presentation)) throw Error();
      if (q.render_mode && q.render_mode !== (params.get("render_mode") || "r027")) throw Error();
      if (image.naturalWidth !== (still ? 1 : 4) * canvas.width || image.naturalHeight !== (still ? 1 : 3) * canvas.height) throw Error();
      atlas = image;
      question = q;
      instruction.textContent = "从左到右输入六位字符，区分大小写。";
      input.autocapitalize = "none";
      canvas.setAttribute("aria-label", "六位大小写字母与数字");
      paint();
      canvas.dataset.ready = "true";
      playback();
      input.focus({preventScroll:true});
      input.disabled = refresh.disabled = false;
      motion.disabled = still;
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
      clearInterval(clock);
      atlas = null;
      motion.disabled = true;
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
  motion.addEventListener("click", () => { paused = !paused; playback(); });
  preference.addEventListener("change", () => {
    paused = preference.matches;
    if (paused && atlas) { frame = 0; paint(); }
    playback();
  });
  document.addEventListener("visibilitychange", playback);
  window.addEventListener("pagehide", clear, {once:true});
  let valid = false;
  try { valid = parent !== window && !!channel && channel.length < 100 && new URL(origin).origin === origin &&
    ["http:", "https:"].includes(new URL(origin).protocol); } catch {}
  if (!valid) { refresh.disabled = true; feedback.textContent = "请从验证入口打开题目。"; return; }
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
