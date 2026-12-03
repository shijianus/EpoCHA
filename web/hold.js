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
    entry.innerHTML = '<span class="epocha-box" aria-hidden="true"><span class="epocha-checkbox"></span><span class="epocha-spinner"><span class="epocha-spinner-arc"><span class="epocha-spinner-cover"></span></span></span><svg class="epocha-tick" viewBox="0 0 32 32" focusable="false"><path d="M3 17 L12 26 L29 7" pathLength="1"/></svg></span><span class="epocha-entry-label" lang="en">I\'m not a robot</span><span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 48 48" focusable="false"><g stroke-linecap="round" stroke-linejoin="round"><path d="M16 7v4" stroke="#17447c" stroke-width="2"/><circle cx="16" cy="6" r="2" fill="#4a91e8"/><path d="M5 19h4v8H5q-2 0-2-2v-4q0-2 2-2Z" fill="#83b9f5"/><path d="M13 11h10v22H13q-5 0-5-5V16q0-5 5-5Z" fill="#236bd1"/><path d="M13 13h10v3H13q-2 0-2 2v-2q0-3 2-3Z" fill="#4a91e8"/><path d="M14 19h9v9h-9q-3 0-3-3v-3q0-3 3-3Z" fill="#17447c"/><path d="M15 22v3m6-3v3" stroke="#fff" stroke-width="1.8"/><path d="M13 36h10v9H8v-4q0-5 5-5Z" fill="#17447c"/><path d="M13 38h10v3H12q-1 0-1 1v-1q0-3 2-3Z" fill="#236bd1"/><path d="M26 30h7v7l-7 3Z" fill="#83b9f5"/><path d="M26 35h5c8 0 13 4 13 10H26Z" fill="#236bd1"/><path d="M33 37c5 1 8 4 9 8h-6c0-4-1-6-3-8Z" fill="#4a91e8"/><path d="M26 34c3 1 5 0 7-1v4c-2 3-4 4-7 4Z" fill="#dceeff"/><path d="M26 11c8-1 14 5 14 12 0 7-5 11-12 11h-2Z" fill="#83b9f5"/><path d="M26 13c6-1 11 4 11 10 0 6-4 9-11 9Z" fill="#dceeff"/><path d="M38 21c5-1 5 7 0 7Z" fill="#83b9f5"/><path d="M26 10c9-2 15 4 15 11v1h-4c-1-4-4-6-7-8-1 2-2 3-4 4Z" fill="#17447c"/><path d="M32 21h3" stroke="#17447c" stroke-width="1.3"/><path d="M33 24v1" stroke="#17447c" stroke-width="1.8"/><path d="M28 29q3 1 5-1" fill="none" stroke="#17447c" stroke-width="1.25"/></g></svg><small>EpoCanvas</small></span>';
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
