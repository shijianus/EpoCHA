"use strict";
(async () => {
  const slot = document.getElementById("hold-widget");
  const status = document.getElementById("result");
  const retry = document.getElementById("retry");
  let instance;
  let generation = 0;

  function clearResult() {
    generation++;
    delete slot.dataset.verification;
    status.textContent = "";
    retry.hidden = true;
  }

  function showError(message) {
    instance?.destroy();
    status.textContent = message;
    slot.dataset.verification = "failed";
    retry.hidden = false;
    retry.focus();
  }

  async function verify(response, {deadlineAt}) {
    const run = ++generation;
    const controller = new AbortController();
    const remaining = deadlineAt - (performance.timeOrigin + performance.now());
    if (!(remaining > 0)) { showError("Verification timed out. Please try again."); return; }
    const timer = setTimeout(() => {
      controller.abort();
      if (run === generation) {
        generation++;
        showError("Verification timed out. Please try again.");
      }
    }, remaining);
    try {
      const reply = await fetch("/api/demo/verify", {
        method: "POST",
        signal: controller.signal,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ response })
      });
      const result = await reply.json();
      if (run !== generation) return;
      if (performance.timeOrigin + performance.now() >= deadlineAt) { showError("Verification timed out. Please try again."); return; }
      if (!reply.ok || result.success !== true) {
        showError("Verification was declined. Please try again.");
        return;
      }
      slot.dataset.verification = "accepted";
    } catch {
      if (run === generation) showError("Could not confirm verification. Please try again.");
    } finally {
      clearTimeout(timer);
    }
  }

  retry.addEventListener("click", () => location.reload());
  try {
    const reply = await fetch("/api/catalog");
    if (!reply.ok) throw Error();
    const catalog = await reply.json();
    instance = EpoCHA.mountHold(slot, {
      siteKey: catalog.demo_site,
      onSuccess: verify,
      onExpire: clearResult,
      onCancel() { location.assign("/play"); }
    });
  } catch {
    showError("Could not load verification. Please try again.");
  }
})();
