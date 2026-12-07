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
    const profiles = catalog.text_profiles;
    const query = new URLSearchParams(location.search);
    if (visual) {
      if (!Array.isArray(profiles) || profiles.length !== 5) throw Error();
      preview.replaceChildren(...profiles.map(profile => {
        const option = document.createElement("option");
        option.value = profile.id; option.textContent = profile.name; return option;
      }));
      preview.value = "standard";
    }
    const requestedLevel = query.get("level");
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
    let widget, currentLevel;
    function show() {
      widget?.destroy();
      delete slot.dataset.verification;
      status.textContent = "";
      let renderMode;
      if (visual) {
        const profile = profiles.find(profile => profile.id === preview.value);
        const previousMode = currentLevel === preview.value ? visual.value : currentLevel === undefined ? query.get("render_mode") : null;
        renderMode = profile.render_modes.some(mode => mode.id === previousMode) ? previousMode : profile.default_render_mode;
        const groups = {baseline:"原版", candidate:"当前实验候选", historical:"历史对照"};
        visual.replaceChildren(...Object.entries(groups).flatMap(([group, label]) => {
          const modes = profile.render_modes.filter(mode => mode.group === group);
          if (!modes.length) return [];
          const optgroup = document.createElement("optgroup");
          optgroup.label = label;
          for (const mode of modes) {
            const option = document.createElement("option");
            option.value = mode.id; option.textContent = mode.name; optgroup.append(option);
          }
          return [optgroup];
        }));
        visual.value = renderMode;
        const showVisual = preview.value === "hell" && profile.render_modes.length > 1;
        document.getElementById("visual-settings").hidden = !showVisual;
        visual.disabled = !showVisual;
        document.getElementById("profile-note").textContent = preview.value === "hell"
          ? "地狱档可选择视觉模式；各候选的识别效果需独立评估。"
          : "当前使用原版题面；地狱难度可另选实验视觉模式。";
        const mode = profile.render_modes.find(mode => mode.id === renderMode);
        const note = document.getElementById("visual-note");
        note.hidden = !showVisual;
        note.textContent = `${mode.presentation === "animated" ? "动态题面，可暂停阅读。" : "静态实验题面。"} OCR 测量见「样本与评估」；实验结果不代表通用安全性。`;
        const url = new URL(location.href);
        if (showVisual) url.searchParams.set("render_mode", renderMode);
        else url.searchParams.delete("render_mode");
        url.searchParams.set("level", preview.value);
        history.replaceState(null, "", url);
        currentLevel = preview.value;
      }
      widget = mount(slot, {...options, level:preview?.value || "easy", ...(visual && preview.value === "hell" ? {renderMode} : {})});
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
