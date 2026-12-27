// The cover contains only the first grain plate, never a clear backing image.
function paintCover(ctx, atlas) {
  const {width, height} = ctx.canvas;
  const sea = ctx.createLinearGradient(0, 0, width, height);
  sea.addColorStop(0, "#132957");
  sea.addColorStop(.55, "#134883");
  sea.addColorStop(1, "#046573");
  ctx.save();
  ctx.fillStyle = sea;
  ctx.fillRect(0, 0, width, height);
  ctx.globalAlpha = .09;
  ctx.drawImage(atlas, 0, 0, width, height, 0, 0, width, height);
  ctx.globalAlpha = 1;
  ctx.lineWidth = .8;
  for (let i = 0; i < 24; i++) {
    const t = i / 23;
    ctx.strokeStyle = i % 4 ? "#76e6ff59" : "#b3f8ffab";
    ctx.beginPath();
    ctx.moveTo(0, 15 + 74 * t);
    ctx.bezierCurveTo(86, 145 - 145 * t, 145, -50 + 187 * t, width, 20 + 45 * t);
    ctx.stroke();
  }
  ctx.restore();
  return ctx.getImageData(0, 0, width, height);
}

export function mountSlide(ctx, atlas, motion, signal) {
  const {canvas} = ctx, {width, height} = canvas;
  const buffer = document.createElement("canvas");
  buffer.width = 2 * width;
  buffer.height = height;
  const source = buffer.getContext("2d");
  source.drawImage(atlas, 0, 0);
  const grains = source.getImageData(0, 0, buffer.width, height).data;
  const cover = paintCover(ctx, atlas);
  const lens = ctx.createImageData(64, height);
  const range = document.createElement("input");
  range.type = "range";
  range.id = "slide-range";
  range.min = "0";
  range.max = "100";
  range.value = "0";
  range.setAttribute("aria-label", "左右滑动显字，可用方向键");
  range.setAttribute("aria-describedby", "instruction");
  range.setAttribute("aria-controls", canvas.id);
  canvas.after(range);
  motion.hidden = true;

  let timer, pointer, startX;
  function hide() {
    clearTimeout(timer);
    ctx.putImageData(cover, 0, 0);
  }
  function reveal() {
    if (range.disabled || document.hidden) return;
    hide();
    const center = Math.round(width * range.valueAsNumber / 100);
    const left = Math.max(0, center - lens.width / 2);
    const right = Math.min(width, center + lens.width / 2);
    // Only combine samples inside the moving window. The two public plates
    // are opaque grayscale, so there is no alpha rounding at their edges.
    for (let y = 0; y < height; y++) {
      for (let x = left; x < right; x++) {
        const p = (y * buffer.width + x) * 4;
        const ink = Math.min(1, (grains[p] ^ grains[p + width * 4]) / 187);
        const i = (y * lens.width + x - left) * 4;
        lens.data[i] = 238 - 222 * ink;
        lens.data[i + 1] = 253 - 203 * ink;
        lens.data[i + 2] = 255 - 171 * ink;
        lens.data[i + 3] = 255;
      }
    }
    ctx.putImageData(lens, left, 0, 0, 0, right - left, height);
    ctx.save();
    ctx.fillStyle = "#4de4eb";
    if (left > 0) ctx.fillRect(left, 0, 2, height);
    if (right < width) ctx.fillRect(right - 2, 0, 2, height);
    ctx.restore();
    timer = setTimeout(hide, 1200);
  }
  function release() {
    if (pointer !== undefined && canvas.hasPointerCapture(pointer)) canvas.releasePointerCapture(pointer);
    pointer = undefined;
  }
  function cancel() {
    release();
    hide();
  }
  range.addEventListener("input", reveal, {signal});
  range.addEventListener("blur", cancel, {signal});
  range.addEventListener("pointercancel", cancel, {signal});
  canvas.addEventListener("pointerdown", event => {
    if (!event.isPrimary || event.button !== 0 || range.disabled || pointer !== undefined) return;
    range.focus({preventScroll:true});
    pointer = event.pointerId;
    startX = event.clientX;
    canvas.setPointerCapture(pointer);
  }, {signal});
  canvas.addEventListener("pointermove", event => {
    if (event.pointerId !== pointer || Math.abs(event.clientX - startX) < 1) return;
    startX = event.clientX;
    const box = canvas.getBoundingClientRect();
    const span = Math.min(box.width, box.height * width / height);
    if (!span) return;
    range.value = String(Math.round(50 + (event.clientX - box.left - box.width / 2) * 100 / span));
    reveal();
  }, {signal});
  canvas.addEventListener("pointerup", event => {
    if (event.pointerId === pointer) release();
  }, {signal});
  for (const type of ["pointercancel", "lostpointercapture"]) {
    canvas.addEventListener(type, event => {
      if (event.pointerId === pointer) cancel();
    }, {signal});
  }
  document.addEventListener("visibilitychange", cancel, {signal});
  window.addEventListener("blur", cancel, {signal});
  signal.addEventListener("abort", () => {
    cancel();
    range.remove();
    motion.hidden = false;
  }, {once:true});
  return range;
}
