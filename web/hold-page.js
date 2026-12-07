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
    const visual = document.getElementById("render-mode");
    const modes = catalog.text_render_modes;
    if (visual && Array.isArray(modes)) {
      visual.replaceChildren(...modes.map(mode => {
        const option = document.createElement("option");
        option.value = mode.id; option.textContent = mode.name; return option;
      }));
      const requestedMode = new URLSearchParams(location.search).get("render_mode");
      if (modes.some(mode => mode.id === requestedMode)) visual.value = requestedMode;
      else if (modes.some(mode => mode.id === "adaptive")) visual.value = "adaptive";
      document.getElementById("visual-settings").hidden = modes.length < 2;
      visual.disabled = false;
    }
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
      if (visual) {
        const mode = modes.find(mode => mode.id === visual.value);
        const note = document.getElementById("visual-note");
        note.hidden = false;
        note.textContent = `${mode?.presentation === "animated" ? "动态题面，可暂停阅读。" : "静态实验题面。"} 真人可读性与通用抗识别效果尚未验收。`;
        const url = new URL(location.href);
        url.searchParams.set("render_mode", visual.value);
        url.searchParams.set("level", preview.value);
        history.replaceState(null, "", url);
      }
      widget = mount(slot, {...options, level:preview?.value || "easy", ...(visual ? {renderMode:visual.value} : {})});
    }
    show();
    if (preview) {
      preview.addEventListener("change", show);
      preview.disabled = false;
    }
    visual?.addEventListener("change", show);
  } catch {
    status.textContent = "Could not load verification. Please try again.";
    retry.hidden = false;
  }
})();
