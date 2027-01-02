"use strict";
(() => {
  const byID = id => document.getElementById(id);
  const params = new URLSearchParams(location.search);
  const origin = params.get("origin"), channel = params.get("channel");
  const input = byID("answer"), submit = byID("submit"), refresh = byID("refresh");
  let canvas = byID("sample"), ctx, texturePlayer;
  const instruction = byID("instruction");
  const kind = "text-recognition";
  const level = params.get("level") || "easy";
  const modes = [...new Set(params.getAll("render_mode"))];
  if (level !== "hell" && !modes.length) modes.push("r027");
  function validMode(mode) {
    if (level !== "hell") return mode === "r027" || mode === "texture";
    return ["adaptive-negative", "relief", "adaptive", "negative", "deconstructed", "contour", "fragmented", "gestalt", "texture", "slide", "flashlight"].includes(mode);
  }
  let nextMode = 0, loadingTexture = modes[0] === "texture";
  const motion = byID("motion"), preference = matchMedia("(prefers-reduced-motion: reduce)");
  const feedback = byID("feedback");
  const account = byID("account");
  account.textContent = (params.get("account") || "").trim().slice(0, 80);
  account.hidden = !account.textContent;

  let controller, question, atlas, frame = 0, clock, expiry, loadingTimer, proof = "";
  let paused = preference.matches, busy = false, presented = false;
  let slow = preference.matches, elapsed = 0, lastTick, animation;
  let texturePaused = preference.matches, refreshAvailableAt = 0;
  let expanded = false, lamp;
  function searchLayout(active) {
    if (expanded === active) return;
    expanded = active;
    document.documentElement.classList.toggle("ec-flashlight", active);
    post("flashlight", {active});
  }
  const scanning = () => question?.render_mode === "adaptive";
  const texturing = () => question?.render_mode === "texture";
  function post(action, data = {}) { parent.postMessage({channel, action, ...data}, origin); }
  function present() {
    if (presented) return;
    presented = true;
    post("present");
  }
  function paint() {
    if (texturing()) {
      texturePlayer?.paint(elapsed, texturePaused || document.hidden);
      return;
    }
    const current = question?.presentation === "static" ? 0 : frame;
    ctx.drawImage(atlas, current % 4 * canvas.width, Math.floor(current / 4) * canvas.height,
      canvas.width, canvas.height, 0, 0, canvas.width, canvas.height);
  }
  function paintScan() {
    coldScan.paint(ctx, atlas, elapsed, preference.matches);
  }
  function tick(now) {
    if (texturing()) {
      if (lastTick !== undefined) elapsed += Math.min(now - lastTick, 100);
      lastTick = now;
      paint();
      animation = requestAnimationFrame(tick);
      return;
    }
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
    if (texturing()) {
      motion.disabled = false;
      motion.textContent = texturePaused ? "播放动态噪点" : "暂停动态（隐藏）";
      canvas.setAttribute("aria-label", texturePaused ? "动态题面已暂停并隐藏" : "从左到右输入六位大写字母或数字，不区分大小写");
      paint();
      if (!texturePaused && !document.hidden) animation = requestAnimationFrame(tick);
      return;
    }
    motion.disabled = question.presentation === "static";
    if (motion.disabled) {
      motion.textContent = "静态实验模式";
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
    const format = /^[34679ACDEFGHJKMNPQRTUVWXY]{6}$/i;
    submit.disabled = busy || !proof || !format.test(input.value);
  }
  function clear() {
    controller?.abort();
    lamp = null;
    clearTimeout(expiry);
    clearTimeout(loadingTimer);
    stopPlayback();
    texturePlayer?.dispose();
    texturePlayer = undefined;
    question = atlas = null;
    elapsed = frame = 0;
    texturePaused = preference.matches;
    motion.textContent = loadingTexture ? (texturePaused ? "播放动态噪点" : "暂停动态（隐藏）") : "动画速度";
    if (loadingTexture) instruction.textContent = "从左到右输入六位大写字母或数字（不区分大小写）。";
    proof = "";
    busy = false;
    input.value = "";
    input.disabled = motion.disabled = submit.disabled = true;
    refresh.disabled = false;
    delete canvas.dataset.ready;
    delete canvas.dataset.renderMode;
    delete canvas.dataset.playbackBackend;
    ctx?.clearRect(0, 0, canvas.width, canvas.height);
  }
  function unavailable(message) {
    clear();
    searchLayout(false);
    feedback.textContent = message;
    present();
  }
  // Private preview gateways require their own cookie. The query parameter
  // alone cannot establish the embedding page's identity.
  let credentials = "omit";
  if (origin === location.origin) {
    try {
      if (parent.location.origin === origin && parent.location.pathname === "/play/text-recognition") {
        credentials = "same-origin";
      }
    } catch { /* Cross-origin parents cannot be inspected. */ }
  }
  async function api(path, body, signal) {
    const reply = await fetch(path, {method:"POST", credentials, signal,
      headers:{"Content-Type":"application/json"}, body:JSON.stringify(body)});
    if (!reply.ok) throw Error(String(reply.status));
    if (reply.headers.get("Content-Type") === "application/vnd.epocha.texture-bitset") {
      const reader = reply.body.getReader(), chunks = []; let size = 0;
      for (;;) {
        const {done,value} = await reader.read(); if (done) break;
        size += value.byteLength;
        if (size > 90000) { await reader.cancel(); throw Error("oversize"); }
        chunks.push(value);
      }
      if (signal.aborted) throw new DOMException("Aborted", "AbortError");
      const raw = new Uint8Array(size); let offset = 0;
      for (const chunk of chunks) { raw.set(chunk,offset); offset += chunk.byteLength; }
      return texturePlayback.decode(raw);
    }
    if (path === "/api/challenge" && reply.body?.getReader) {
      const reader = reply.body.getReader(), decoder = new TextDecoder();
      let text = "", bytes = 0, progress = 0;
      for (;;) {
        const {done, value} = await reader.read();
        if (done) break;
        bytes += value.byteLength;
        if (bytes > 6*1024*1024) { await reader.cancel(); throw Error("oversize"); }
        text += decoder.decode(value, {stream:true});
        if (signal.aborted) throw new DOMException("Aborted", "AbortError");
        if (bytes-progress >= 65536) {
          feedback.textContent = `正在下载题面… ${Math.ceil(bytes/1024)} KB`;
          progress = bytes;
        }
      }
      return JSON.parse(text + decoder.decode());
    }
    return reply.json();
  }
  async function load(message = "", replace = "") {
    const requested = modes[nextMode];
    loadingTexture = requested === "texture" || (requested === undefined && level === "hell");
    clear();
    controller = new AbortController();
    const {signal} = controller;
    refresh.disabled = true;
    feedback.textContent = message || "正在准备题面…";
    present();
    loadingTimer = setTimeout(() => unavailable("题面加载超时，请点击换题重试。"), 85000);
    try {
      if (modes.length) nextMode = (nextMode + 1) % modes.length;
      // Without a selection the site's authorization, not the demo catalog, decides the hell default.
      const q = await api("/api/challenge", {type:kind, mode:"visual", site_key:params.get("site"),
        origin, level, render_mode:requested, prepare:true,
        ...(replace ? {replace_challenge:replace} : {})}, signal);
      if (signal.aborted) return;
      if (q.type !== kind || q.mode !== "visual" || q.level !== level ||
          q.case_sensitive === true ||
          typeof q.challenge !== "string" || !q.challenge ||
          (q.render_mode === "texture" ? q.mime !== texturePlayback.mime :
            q.mime !== "image/png" || typeof q.image !== "string" || q.image.length > 87384) || !Number.isSafeInteger(q.expires) || q.expires * 1000 <= Date.now()) throw Error();
      if (!validMode(q.render_mode) || (requested !== undefined && q.render_mode !== requested)) throw Error();
      const searching = q.render_mode === "flashlight";
      const sliding = q.render_mode === "slide";
      const texture = q.render_mode === "texture";
      if (texture && (q.requires_activation !== true || !(q.texture_bits instanceof Uint8Array) ||
          q.texture_bits.length !== texturePlayback.frameBytes*60 || q.texture_frames !== 60 ||
          q.image !== undefined || q.texture_images !== undefined)) throw Error("bitset");
      const still = q.render_mode !== "r027" && q.render_mode !== "adaptive" && !texture;
      if (q.presentation !== (searching || sliding ? "interactive" : still ? "static" : "animated")) throw Error();
      if (searching && q.renderer_version !== "r040.1") throw Error();
      if (sliding && q.renderer_version !== "r039.1") throw Error();
      if (texture && q.renderer_version !== texturePlayback.version) throw Error();
      let image;
      if (!texture) {
        image = new Image();
        feedback.textContent = "正在解码题面…";
        image.src = "data:image/png;base64," + q.image;
        await image.decode();
        const width = searching ? 672 : (sliding ? 2 : still ? 1 : 4) * canvas.width;
        const height = searching ? 336 : (still ? 1 : 3) * canvas.height;
        if (image.naturalWidth !== width || image.naturalHeight !== height) throw Error();
      }
      if (signal.aborted) return;
      const flashlight = searching ? await import("/flashlight.js") : null;
      const slide = sliding ? await import("/slide-reveal.js") : null;
      if (signal.aborted) return;
      if (texture) {
        feedback.textContent = "题面已就绪，正在启动…";
        const active = await api("/api/challenge/activate", {challenge:q.challenge, origin}, signal);
        if (signal.aborted) return;
        if (typeof active.challenge !== "string" || !active.challenge || active.challenge.length > 2048 ||
            !Number.isSafeInteger(active.expires) || active.expires*1000 <= Date.now()) throw Error("activation");
        q.challenge = active.challenge;
        q.expires = active.expires;
      }
      clearTimeout(loadingTimer);
      searchLayout(searching);
      const contextType = "2d";
      if (canvas.dataset.context && (canvas.dataset.context !== contextType || contextType === "webgl")) {
        const replacement = canvas.cloneNode(false); canvas.replaceWith(replacement); canvas = replacement;
      }
      canvas.dataset.context = contextType;
      if (texture) {
        ctx = undefined; texturePlayer = texturePlayback.mount(canvas, q.texture_bits, q.texture_frames);
        canvas = texturePlayer.canvas;
        canvas.dataset.context = texturePlayer.backend;
        canvas.dataset.playbackBackend = texturePlayer.backend;
        if (texturePlayer.backend === "webgl") {
          canvas.addEventListener("webglcontextlost", () => unavailable("绘图连接中断，请换一题。"), {once:true, signal});
        }
      } else { ctx = canvas.getContext("2d"); if (!ctx) throw Error(); }
      question = q;
      refreshAvailableAt = Date.now() + 2000;
      let focus = input;
      if (flashlight) {
        instruction.textContent = q.instruction;
        lamp = flashlight.mountFlashlight(ctx, image, motion, signal);
        focus = canvas;
      } else if (slide) {
        focus = slide.mountSlide(ctx, image, motion, signal);
        instruction.textContent = q.instruction;
        canvas.setAttribute("aria-label", "左右拖动或用下方滑块逐段显字，停下后重新遮住");
      } else {
        atlas = texture ? q.texture_bits : image;
        instruction.textContent = q.instruction;
        canvas.setAttribute("aria-label", texture ? "从左到右输入六位大写字母或数字，不区分大小写" :
          scanning() ? "从左到右循环显影的六位大写字母或数字，可放慢速度" : "六位大写字母或数字，不区分大小写");
        if (scanning()) paintScan(); else paint();
      }
      input.autocapitalize = "none";
      canvas.dataset.renderMode = q.render_mode;
      canvas.dataset.ready = "true";
      playback();
      input.disabled = refresh.disabled = false;
      focus.focus({preventScroll:true});
      feedback.textContent = message || (texturing() && texturePaused ? "题图已按减少动态偏好隐藏，可点击播放动态噪点。" : "");
      expiry = setTimeout(() => unavailable("题目已过期，请换一题。"), q.expires * 1000 - Date.now());
      present();
      const solution = await solveQuestionProof(q.pow, signal);
      if (!signal.aborted) { proof = solution; enabled(); }
    } catch (error) {
      if (!signal.aborted) unavailable(error.message === "Texture drawing unavailable" ?
        "浏览器无法绘制动态题面，请启用图形功能或更换浏览器。" :
        ["400", "403", "429", "500", "502", "503", "504"].includes(error.message) ?
          "暂时无法生成题目，请点击换题重试。" : "题面加载失败，请点击换题重试。");
    }
  }
  byID("letters-form").addEventListener("submit", async event => {
    event.preventDefault();
    if (!question || submit.disabled || busy) return;
    const {signal} = controller;
    busy = submit.disabled = input.disabled = refresh.disabled = true;
    lamp?.stop();
    if (question.render_mode === "slide") byID("slide-range").disabled = true;
    feedback.textContent = "正在核验…";
    input.setAttribute("aria-invalid", "false");
    try {
      const r = await api("/api/redeem", {challenge:question.challenge, origin, proof, answer:input.value}, signal);
      if (signal.aborted) return;
      clearTimeout(expiry);
      stopPlayback();
      texturePlayer?.dispose(); texturePlayer = undefined;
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
  input.addEventListener("compositionend", enabled);
  input.addEventListener("paste", () => queueMicrotask(enabled));
  refresh.addEventListener("click", () => {
    if (texturing() && Date.now() < refreshAvailableAt) { feedback.textContent = "请稍候再换一题。"; return; }
    load("", question?.expires * 1000 > Date.now() ? question.challenge : "");
  });
  motion.addEventListener("click", () => {
    if (texturing()) {
      texturePaused = !texturePaused;
      if (feedback.textContent.startsWith("题图已按减少动态偏好隐藏")) feedback.textContent = "";
      playback();
      return;
    }
    if (scanning()) slow = !slow; else paused = !paused;
    playback();
  });
  preference.addEventListener("change", () => {
    if (texturing()) { texturePaused = preference.matches; playback(); return; }
    slow = paused = preference.matches;
    if (paused && atlas && !scanning()) { frame = 0; paint(); }
    playback();
  });
  document.addEventListener("visibilitychange", playback);
  window.addEventListener("pagehide", clear, {once:true});
  let valid = false;
  try { valid = parent !== window && !!channel && channel.length < 100 && new URL(origin).origin === origin &&
    ["http:", "https:"].includes(new URL(origin).protocol); } catch {}
  if (!valid || !modes.every(validMode)) { refresh.disabled = true; feedback.textContent = "请从验证入口打开题目。"; return; }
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
