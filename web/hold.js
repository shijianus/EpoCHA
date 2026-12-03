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
    entry.innerHTML = '<span class="epocha-box" aria-hidden="true"><span class="epocha-checkbox"></span><span class="epocha-spinner"><span class="epocha-spinner-arc"><span class="epocha-spinner-cover"></span></span></span><svg class="epocha-tick" viewBox="0 0 32 32" focusable="false"><path d="M3 17 L12 26 L29 7" pathLength="1"/></svg></span><span class="epocha-entry-label" lang="en">I\'m not a robot</span><span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 48 48" focusable="false"><g stroke-linecap="round" stroke-linejoin="round"><path d="M4 37v-5c0-4.5 4.5-7.5 10-7.5 3.4 0 6.1.8 8 2.5" fill="none" stroke="#1769d2" stroke-width="3.5"/><path d="M11 23v4q3 2 6 0v-4" fill="#d8e8ff" stroke="#1769d2" stroke-width="1.6"/><path d="M7 13a7 7 0 0 1 14 0v4a7 7 0 0 1-14 0Z" fill="#d8e8ff" stroke="#1769d2" stroke-width="1.8"/><path d="M6 14v-1a8 8 0 0 1 16 0v1c-4 0-6-2-8-5-1 3-4 5-8 5Z" fill="#1769d2"/><path d="M11 17h.01M17 17h.01" fill="none" stroke="#1769d2" stroke-width="2"/><path d="M12 21q2 1.5 4 0" fill="none" stroke="#1769d2" stroke-width="1.2"/><path d="M35 3v4" fill="none" stroke="#1769d2" stroke-width="3"/><rect x="27" y="7" width="16" height="14" rx="4" fill="#1769d2"/><path d="M32 13v2m6-2v2" stroke="#fff" stroke-width="2.2"/><path d="m22 33 7 7 13-14" fill="none" stroke="#1769d2" stroke-width="4"/></g></svg><small>EpoCanvas</small></span>';
    const status = document.createElement("span");
    status.className = "epocha-status";
    status.setAttribute("role", "status");
    status.id = "ec-status-" + crypto.randomUUID();
    entry.setAttribute("aria-describedby", status.id);
    const dialog = document.createElement("dialog");
    dialog.className = "ec-question-dialog";
    dialog.id = "ec-dialog-" + crypto.randomUUID();
    dialog.setAttribute("aria-label", "EpoCanvas human verification");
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
      state("error", "Couldn't confirm verification. Click to try again.");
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
      frame.src = url.href;
      dialog.append(frame);
      state("loading", "Preparing verification…");
      timer = setTimeout(() => fail("verification-unavailable"), 20000);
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
      if (data.action === "present" && !dialog.open) {
        clearTimeout(timer);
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
      root.remove();
    }};
  }

  const api = window.EpoCHA || (window.EpoCHA = {});
  api.mountHold = (container, options = {}) => mountQuestion(container, options, "/hold-frame");
  const mount = api.mount;
  if (mount) api.mount = (container, options = {}) =>
    options.type === "hold" && (!options.mode || options.mode === "visual")
      ? api.mountHold(container, options) : mount(container, options);
})();
