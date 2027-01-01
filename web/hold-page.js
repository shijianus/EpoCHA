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
      const renderMode = level === "hell" || level === "enhanced" && visual?.value === "texture-r041" ? visual?.value : "";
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
    function populateHell() {
    const current = document.createElement("optgroup");
    current.label = "当前实验候选";
    const historical = document.createElement("optgroup");
    historical.label = "历史对照";
    for (const mode of modes.values()) {
      const option = document.createElement("option");
      option.value = mode.id;
      option.textContent = mode.name;
      (mode.group === "candidate" ? current : historical).append(option);
    }
    if (current.children.length) visual.append(current);
    if (historical.children.length) visual.append(historical);
    }
    function changeLevel(requested = defaultMode) {
      if (preview.value === "hell" && !defaultMode) preview.value = "standard";
      const profile = profiles.find(profile => profile.id === preview.value);
      const enhanced = profile.id === "enhanced" && profile.render_modes.some(mode => mode.id === "texture-r041");
      const active = preview.value === "hell" || enhanced;
      visual.replaceChildren();
      if (preview.value === "hell") populateHell();
      else if (enhanced) {
        for (const mode of profile.render_modes) {
          const option = document.createElement("option");
          option.value = mode.id; option.textContent = mode.name; visual.append(option);
        }
      }
      settings.hidden = visual.disabled = !active;
      visual.value = active ? [...visual.options].some(option => option.value === requested) ? requested : enhanced ? profile.default_render_mode : defaultMode : "";
      document.getElementById("profile-note").textContent = active
        ? "地狱档为实验题面。各模式的可读性和识别效果需独立评估。"
        : defaultMode ? "当前使用原版题面；地狱难度可另选实验视觉模式。" : "当前使用原版题面。地狱档暂无可用模式。";
      show();
    }
    const query = new URLSearchParams(location.search);
    const level = query.get("level");
    preview.value = profiles.some(profile => profile.id === level) ? level : "standard";
    changeLevel(query.getAll("render_mode").find(id => preview.value === "enhanced"
      ? profiles.find(profile => profile.id === "enhanced").render_modes.some(mode => mode.id === id)
      : modes.has(id)));
    visual.addEventListener("change", show);
    preview.addEventListener("change", () => changeLevel());
    preview.disabled = false;
  } catch {
    status.textContent = "Could not load verification. Please try again.";
    retry.hidden = false;
  }
})();
