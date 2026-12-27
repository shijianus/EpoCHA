"use strict";
const depthLetters = (() => {
  const slider = document.getElementById("view");
  const canvas = document.getElementById("sample");
  const ctx = canvas.getContext("2d");
  const last = 16;
  let direction = 1;

  async function decode(q) {
    if (q.presentation !== "animated" || q.renderer_version !== "r038.1" || q.assurance !== "experimental-visual" ||
        "image" in q || "render_mode" in q || "case_sensitive" in q || !Array.isArray(q.frames) || q.frames.length !== last + 1) throw Error();
    let total = 0;
    for (const frame of q.frames) {
      if (typeof frame !== "string" || !frame.length || frame.length > 5464) throw Error();
      const png = atob(frame);
      total += png.length;
      if (total > 65536 || !png.startsWith("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x01\x08\x00\x00\x00\x60\x01\x03")) throw Error();
    }
    return Promise.all(q.frames.map(async frame => {
      const image = new Image();
      image.src = "data:image/png;base64," + frame;
      await image.decode();
      if (image.naturalWidth !== canvas.width || image.naturalHeight !== canvas.height) throw Error();
      return image;
    }));
  }

  function draw(frames, index) {
    // A blended transition would put information from two viewpoints into a screenshot.
    ctx.globalCompositeOperation = "copy";
    ctx.drawImage(frames[index], 0, 0);
    slider.valueAsNumber = index;
  }

  function start(frames) {
    direction = 1;
    slider.disabled = false;
    draw(frames, last / 2);
  }

  function advance(frames) {
    const index = slider.valueAsNumber;
    if (index === last) direction = -1;
    if (index === 0) direction = 1;
    draw(frames, index + direction);
  }

  return {decode, start, advance, draw, slider};
})();
