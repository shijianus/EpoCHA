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
    const selected = new Set();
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
      if (settings) {
        const url = new URL(location.href);
        url.searchParams.set("level", preview.value);
        url.searchParams.delete("render_mode");
        for (const id of selected) url.searchParams.append("render_mode", id);
        history.replaceState(null, "", url);
        document.getElementById("visual-note").textContent = selected.size > 1
          ? `已选 ${selected.size} 项。换题或答错后，按勾选顺序轮换。`
          : "至少选择一项。多选时，换题或答错后按勾选顺序轮换。";
      }
      widget = mount(slot, {...options, level:preview?.value || "easy", ...(selected.size ? {renderModes:[...selected]} : {})});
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
    const current = document.getElementById("current-render-modes");
    const historical = document.getElementById("historical-render-modes");
    const advanced = document.getElementById("historical-settings");
    const boxes = [];
    for (const mode of modes.values()) {
      const box = document.createElement("input");
      box.type = "checkbox";
      box.name = "render_mode";
      box.value = mode.id;
      box.addEventListener("change", () => {
        if (box.disabled) return;
        if (box.checked) selected.add(mode.id);
        else if (selected.size === 1) {
          box.checked = true;
          document.getElementById("visual-note").textContent = "请至少保留一项。要更换模式，请先勾选另一项。";
          return;
        } else selected.delete(mode.id);
        show();
      });
      const label = document.createElement("label");
      const name = document.createElement("span");
      name.textContent = mode.name;
      label.append(box, name);
      (mode.group === "candidate" ? current : historical).append(label);
      boxes.push(box);
    }
    advanced.hidden = !historical.children.length;
    function changeLevel(requested = []) {
      if (preview.value === "hell" && !defaultMode) preview.value = "standard";
      const active = preview.value === "hell";
      selected.clear();
      if (active) {
        for (const id of requested) if (modes.has(id)) selected.add(id);
        if (!selected.size) selected.add(defaultMode);
      }
      settings.hidden = settings.disabled = !active;
      for (const box of boxes) {
        box.disabled = !active;
        box.checked = selected.has(box.value);
      }
      advanced.open = [...selected].some(id => modes.get(id).group !== "candidate");
      document.getElementById("profile-note").textContent = active
        ? "地狱档为实验题面。各模式的可读性和识别效果需独立评估。"
        : defaultMode ? "当前使用原版题面；地狱难度可另选实验视觉模式。" : "当前使用原版题面。地狱档暂无可用模式。";
      show();
    }
    const query = new URLSearchParams(location.search);
    const level = query.get("level");
    preview.value = profiles.some(profile => profile.id === level) ? level : "standard";
    changeLevel(query.getAll("render_mode"));
    preview.addEventListener("change", () => changeLevel());
    preview.disabled = false;
  } catch {
    status.textContent = "Could not load verification. Please try again.";
    retry.hidden = false;
  }
})();
