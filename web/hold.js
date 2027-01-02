"use strict";
(() => {
  const base = new URL(document.currentScript.src).origin;
  for (const path of ["/embed.css", "/hold-host.css"]) {
    if ([...document.querySelectorAll('link[rel="stylesheet"]')].some(link => link.href === base + path)) continue;
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = base + path;
    document.head.append(link);
  }

  // Each question owns its frame. The checkbox, focus and result lifecycle
  // belong to the host, so every question returns to the original entry.
  function mountQuestion(container, options, framePath) {
    if (typeof container === "string") container = document.querySelector(container);
    if (!(container instanceof HTMLElement) || typeof options.siteKey !== "string" ||
        !options.siteKey || options.siteKey.length > 80) throw new TypeError("EpoCHA requires a container and siteKey");
    const root = document.createElement("div");
    root.className = "epocha-embed epocanvas-host";
    const entry = document.createElement("button");
    entry.type = "button";
    entry.className = "epocha-entry";
    entry.setAttribute("role", "checkbox");
    entry.setAttribute("aria-haspopup", "dialog");
    entry.innerHTML = '<span class="epocha-box" aria-hidden="true"><span class="epocha-checkbox"></span><span class="epocha-spinner"><span class="epocha-spinner-arc"><span class="epocha-spinner-cover"></span></span></span><svg class="epocha-tick" viewBox="0 0 32 32" focusable="false"><path d="M3 17 L12 26 L29 7" pathLength="1"/></svg></span><span class="epocha-entry-label" lang="en">I\'m not a robot</span><span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 80 74" focusable="false">  <!-- E + C monogram: open challenge ring and middle bar -->  <g transform="translate(16 2)">    <path d="M36 10 A19 19 0 1 0 36 38 M5 24 H14.5" fill="none" stroke="#275AC8" stroke-width="6" stroke-linecap="round"/>    <!-- Human head and check-shaped body -->    <circle cx="28" cy="15.5" r="3.8" fill="#007D98"/>    <path d="M23 25 L29 32 L43 18" fill="none" stroke="#007D98" stroke-width="5.5" stroke-linecap="round" stroke-linejoin="round"/>  </g>  <!-- Custom geometric EpoCHA wordmark; no font dependency -->  <g transform="translate(4 55)" fill="none" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round">    <path d="M8 0 H0 V12 H8 M0 6 H6.5 M12 16 V3.5 M12 7.8 C12 2.1 20.5 2.1 20.5 7.8 S12 13.5 12 7.8" stroke="#17324F"/>    <ellipse cx="27.5" cy="7.8" rx="4.2" ry="4.3" stroke="#17324F"/>    <path d="M44 1.4 C40.2 -2.2 35.3 0.9 35.3 6 S40.2 14.2 44 10.6 M48.5 0 V12 M57.5 0 V12 M48.5 6 H57.5 M62 12 L67 0 L72 12 M64 7.7 H70" stroke="#275AC8"/>  </g></svg></span>';
    const status = document.createElement("span");
    status.className = "epocha-status";
    status.setAttribute("role", "status");
    status.id = "ec-status-" + crypto.randomUUID();
    entry.setAttribute("aria-describedby", status.id);
    const dialog = document.createElement("dialog");
    dialog.className = "ec-question-dialog";
    const textDialog = framePath === "/text-recognition-frame";
    const viewport = window.visualViewport || window;
    function fitVisibleViewport() {
      const width = viewport.width ?? document.documentElement.clientWidth;
      const height = viewport.height ?? document.documentElement.clientHeight;
      // Leave room for the controls below the picture even on narrow screens.
      const area = width * height / 3;
      const boxHeight = Math.max(1, Math.floor(Math.min(456, height - 24, Math.sqrt(area * 4 / 3))));
      const boxWidth = Math.max(1, Math.floor(Math.min(400, width - 24, area / boxHeight)));
      dialog.style.width = boxWidth + "px";
      dialog.style.height = boxHeight + "px";
      dialog.style.left = (viewport.offsetLeft || 0) + width / 2 + "px";
      dialog.style.top = (viewport.offsetTop || 0) + height / 2 + "px";
    }
    if (textDialog) dialog.classList.add("ec-text-dialog");
    fitVisibleViewport();
    viewport.addEventListener("resize", fitVisibleViewport);
    viewport.addEventListener("scroll", fitVisibleViewport);
    dialog.id = "ec-dialog-" + crypto.randomUUID();
    dialog.setAttribute("aria-label", "EpoCHA human verification");
    entry.setAttribute("aria-controls", dialog.id);
    const dismiss = document.createElement("button");
    dismiss.type = "button";
    dismiss.className = "ec-dismiss";
    dismiss.setAttribute("aria-label", "Close verification");
    dismiss.innerHTML = '<svg aria-hidden="true" viewBox="0 0 20 20"><path d="m5 5 10 10M15 5 5 15"/></svg>';
    dialog.append(dismiss);
    root.append(entry, status, dialog);
    container.append(root);

    let frame, channel, response = "", expires = 0, timer, controller, destroyed = false, confirming = false;
    function state(value, text = "") {
      entry.dataset.state = value;
      entry.setAttribute("aria-checked", String(value === "verified"));
      entry.setAttribute("aria-expanded", String(dialog.open));
      entry.setAttribute("aria-busy", String(value === "loading"));
      entry.setAttribute("aria-disabled", String(value === "loading" || value === "verified"));
      status.classList.toggle("epocha-status-visible", value === "error" || value === "expired");
      status.textContent = text;
    }
    function close() {
      controller?.abort();
      controller = null;
      clearTimeout(timer);
      confirming = false;
      channel = null;
      for (const animation of dialog.getAnimations()) animation.cancel();
      frame?.remove();
      frame = null;
      if (textDialog) dialog.classList.remove("ec-flashlight-dialog");
      if (dialog.open) {
        dialog.close();
        entry.focus({preventScroll:true});
      }
    }
    function reset() {
      if (destroyed) return;
      close();
      response = "";
      expires = 0;
      state("idle");
      options.onExpire?.();
    }
    function cancel() {
      reset();
      options.onCancel?.();
    }
    function expire() {
      reset();
      state("expired", "Verification expired. Click to try again.");
    }
    function fail(code) {
      reset();
      state("error", textDialog && code === "verification-unavailable" ?
        "题面加载超时，请点击重试。" : "Couldn't confirm verification. Click to try again.");
      options.onError?.(code);
    }
    function open() {
      if (destroyed || frame || (response && Date.now() < expires)) return;
      reset();
      if (destroyed) return;
      channel = crypto.randomUUID();
      controller = new AbortController();
      frame = document.createElement("iframe");
      frame.className = "epocanvas-frame";
      frame.title = "Human verification challenge";
      frame.referrerPolicy = "origin";
      frame.height = "410";
      const url = new URL(base + framePath);
      url.search = new URLSearchParams({site:options.siteKey, origin:location.origin, channel,
        level:options.level || "easy", account:String(options.accountLabel || "").slice(0, 80)});
      if (textDialog) {
        for (const mode of options.renderModes) url.searchParams.append("render_mode", mode);
      }
      frame.src = url.href;
      dialog.append(frame);
      state("loading", "Preparing verification…");
      timer = setTimeout(() => fail("verification-unavailable"), textDialog ? 90000 : 20000);
    }
    function matches(event) {
      return frame && event.origin === base && event.source === frame.contentWindow && event.data?.channel === channel;
    }
    async function confirm(data) {
      if (confirming || !Number.isSafeInteger(data.deadlineAt) || typeof data.response !== "string" ||
          !data.response || data.response.length > 2048 || !Number.isSafeInteger(data.expires) ||
          data.expires*1000 <= Date.now() || data.expires*1000 > Date.now()+180000) return;
      confirming = true;
      const run = channel;
      const remaining = () => data.deadlineAt - (performance.timeOrigin + performance.now());
      const info = {expires:data.expires, assurance:data.assurance, deadlineAt:data.deadlineAt};
      clearTimeout(timer);
      timer = setTimeout(() => fail("confirmation-failed"), Math.max(0, Math.min(6000, remaining())));
      try {
        if (options.confirm && await options.confirm(data.response, info, controller.signal) !== true) throw Error();
      } catch {
        if (channel === run) fail("confirmation-failed");
        return;
      }
      if (channel !== run) return;
      if (remaining() <= 0) { fail("confirmation-failed"); return; }
      frame.contentWindow.postMessage({channel, action:"confirmed"}, base);
      clearTimeout(timer);
      const feedbackMS = Math.min(440, Math.max(0, remaining()-65));
      if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
        dialog.animate([{opacity:1}, {opacity:1, offset:0.7}, {opacity:0}], {duration:feedbackMS, fill:"forwards"});
      }
      timer = setTimeout(() => {
        if (channel !== run) return;
        if (Date.now() >= data.expires*1000) { expire(); return; }
        if (remaining() <= 0) { fail("confirmation-failed"); return; }
        close();
        response = data.response;
        expires = data.expires*1000;
        state("verified", "Verification complete.");
        timer = setTimeout(expire, Math.max(0, expires-Date.now()));
        options.onSuccess?.(response, info);
      }, feedbackMS);
    }
    function receive(event) {
      if (destroyed || !matches(event)) return;
      const data = event.data;
      if (data.action === "flashlight" && textDialog && options.level === "hell" &&
          (!options.renderModes.length || options.renderModes.includes("flashlight"))) {
        dialog.classList.toggle("ec-flashlight-dialog", data.active === true);
      } else if (data.action === "present" && !dialog.open) {
        clearTimeout(timer);
        fitVisibleViewport();
        dialog.showModal();
        state("loading", "Complete the verification in the dialog.");
        timer = setTimeout(() => fail("verification-unavailable"), 180000);
      } else if (data.action === "cancel") cancel();
      else if (data.action === "error") options.onError?.("verification-unavailable");
      else if (data.action === "success") void confirm(data);
    }
    entry.addEventListener("click", open);
    entry.addEventListener("keydown", event => {
      if (event.key === "Escape" && frame && !dialog.open) {event.preventDefault(); cancel();}
    });
    dismiss.addEventListener("click", cancel);
    dialog.addEventListener("cancel", event => {event.preventDefault(); cancel();});
    window.addEventListener("message", receive);
    state("idle");
    return {open, reset, getResponse() {
      if (response && Date.now() >= expires) expire();
      return response;
    }, destroy() {
      destroyed = true;
      close();
      response = "";
      window.removeEventListener("message", receive);
      viewport.removeEventListener("resize", fitVisibleViewport);
      viewport.removeEventListener("scroll", fitVisibleViewport);
      root.remove();
    }};
  }

  const api = window.EpoCHA || (window.EpoCHA = {});
  api.mountHold = (container, options = {}) => mountQuestion(container, options, "/hold-frame");
  const hellModes = new Set(["adaptive-negative", "relief", "adaptive", "negative", "deconstructed", "contour", "fragmented", "gestalt", "texture", "slide", "flashlight"]);
  api.mountTextRecognition = (container, options = {}) => {
    const {renderMode, renderModes} = options;
    const level = options.level || "easy";
    if (renderModes !== undefined && (renderMode !== undefined || !Array.isArray(renderModes) || !renderModes.length || renderModes.length > hellModes.size)) {
      throw new TypeError("EpoCHA requires either renderMode or a non-empty renderModes array");
    }
    const modes = renderModes ?? (renderMode === undefined ? [] : [renderMode]);
    for (const mode of modes) {
      if (level === "hell" ? !hellModes.has(mode) : mode !== "r027" && mode !== "texture") {
        throw new TypeError("EpoCHA render mode is unavailable at this level");
      }
    }
    return mountQuestion(container, {...options, level, renderModes:[...new Set(modes)]}, "/text-recognition-frame");
  };
  api.mountLetters = api.mountVeiledLetters = api.mountTextRecognition;
  const mount = api.mount;
  if (mount) api.mount = (container, options = {}) => {
    if (!options.mode || options.mode === "visual") {
      if (["text-recognition", "letters", "letters-veil"].includes(options.type)) return api.mountTextRecognition(container, options);
      if (options.type === "hold") return api.mountHold(container, options);
    }
    return mount(container, options);
  };
})();
