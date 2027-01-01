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
      const renderMode = visual && !visual.disabled ? visual.value : "";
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
      const available = (profile.render_modes || []).filter(m => preview.value !== "hell" || m.id !== "r027");
      const active = preview.value === "hell" || available.some(m => m.id === "texture");
      visual.replaceChildren();
      if (active) {
        for (const [group, label] of [["candidate","当前实验候选"],["baseline","原版"],["historical","历史对照"]]) {
          const container = document.createElement("optgroup"); container.label = label;
          for (const mode of available.filter(m => m.group === group)) {
            const option = document.createElement("option"); option.value = mode.id; option.textContent = mode.name; container.append(option);
          }
          if (container.children.length) visual.append(container);
        }
      }
      visual.value = active ? (available.some(m => m.id === requested) ? requested : profile.default_render_mode) : "";
      settings.hidden = visual.disabled = !active;
      document.getElementById("profile-note").textContent = active ? "实验题面。各模式的可读性和识别效果需独立评估。" : "当前使用原版题面。";
      show();
    }    const query = new URLSearchParams(location.search);
    const level = query.get("level");
    preview.value = profiles.some(profile => profile.id === level) ? level : "standard";
    changeLevel(query.getAll("render_mode").find(id => profiles.find(p => p.id === preview.value).render_modes.some(m => m.id === id && (preview.value !== "hell" || id !== "r027"))));
    visual.addEventListener("change", show);
    preview.addEventListener("change", () => changeLevel());
    preview.disabled = false;
  } catch {
    status.textContent = "Could not load verification. Please try again.";
    retry.hidden = false;
  }
})();
