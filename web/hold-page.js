"use strict";
(async () => {
  const slot = document.getElementById("hold-widget");
  const status = document.getElementById("result");
  const retry = document.getElementById("retry");
  retry.addEventListener("click", () => location.reload());
  try {
    const reply = await fetch("/api/catalog");
    if (!reply.ok) throw Error();
    const catalog = await reply.json();
    const mounts = {"text-recognition": EpoCHA.mountTextRecognition, hold: EpoCHA.mountHold};
    const mount = mounts[document.body.dataset.question] || EpoCHA.mountHold;
    const preview = document.getElementById("preview-mode");
    const requestedLevel = new URLSearchParams(location.search).get("level");
    if (preview && Array.from(preview.options).some(option => option.value === requestedLevel)) preview.value = requestedLevel;
    const options = {
      siteKey: catalog.demo_site,
      async confirm(response, info, signal) {
        const reply = await fetch("/api/demo/verify", {method:"POST", signal,
          headers:{"Content-Type":"application/json"}, body:JSON.stringify({response})});
        return reply.ok && (await reply.json()).success === true;
      },
      onExpire() { delete slot.dataset.verification; },
      onSuccess() { slot.dataset.verification = "accepted"; },
      onError(code) { if (code === "confirmation-failed") slot.dataset.verification = "failed"; }
    };
    let widget;
    function show() {
      widget?.destroy();
      delete slot.dataset.verification;
      status.textContent = "";
      widget = mount(slot, {...options, level:preview?.value || "easy"});
    }
    show();
    if (preview) {
      preview.addEventListener("change", show);
      preview.disabled = false;
    }
  } catch {
    status.textContent = "Could not load verification. Please try again.";
    retry.hidden = false;
  }
})();
