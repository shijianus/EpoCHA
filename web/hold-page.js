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
    const settings = document.getElementById("visual-settings");
    const visual = document.getElementById("render-mode");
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
      const level = preview?.value || "easy";
      const renderMode = visual?.value || "";
      if (settings) {
        const url = new URL(location.href);
        url.searchParams.set("level", level);
        if (renderMode) url.searchParams.set("render_mode", renderMode);
        else url.searchParams.delete("render_mode");
        history.replaceState(null, "", url);
      }
      widget = mount(slot, {...options, level, ...(renderMode ? {renderMode} : {})});
    }
    if (!settings) {
      show();
      return;
    }

    const profiles = catalog.text_profiles;
    if (!Array.isArray(profiles) || profiles.length !== 5) throw Error();
    const hell = profiles.find(profile => profile.id === "hell");
    const modes = new Map();
    for (const mode of hell.render_modes || []) {
      if (mode.id && mode.id !== "r027") modes.set(mode.id, mode);
    }
    const defaultMode = [hell.default_render_mode, "adaptive-negative", "relief", ...modes.keys()].find(id => modes.has(id));
    preview.replaceChildren(...profiles.map(profile => {
      const option = document.createElement("option");
      option.value = profile.id;
      option.disabled = profile.id === "hell" && !defaultMode;
      option.textContent = profile.name + (option.disabled ? "（暂无可用模式）" : "");
      return option;
    }));
    function changeLevel(requested) {
      if (preview.value === "hell" && !defaultMode) preview.value = "standard";
      const profile = profiles.find(p => p.id === preview.value);
      const available = profile.render_modes || [];
      visual.replaceChildren(...available.map(mode => {
        const option = document.createElement("option");
        option.value = mode.id; option.textContent = mode.name; return option;
      }));
      visual.value = available.some(m => m.id === requested) ? requested : profile.default_render_mode;
      settings.hidden = visual.disabled = available.length < 2 && preview.value !== "hell";
      document.getElementById("profile-note").textContent = "实验题面。各模式的可读性和识别效果需独立评估。";
      show();
    }
    const query = new URLSearchParams(location.search);
    const level = query.get("level");
    preview.value = profiles.some(profile => profile.id === level) ? level : "standard";
    changeLevel(query.get("render_mode"));
    visual.addEventListener("change", show);
    preview.addEventListener("change", () => changeLevel());
    preview.disabled = false;
  } catch {
    status.textContent = "Could not load verification. Please try again.";
    retry.hidden = false;
  }
})();
