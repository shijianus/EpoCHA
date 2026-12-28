// Keep the original dialog and its styles untouched until this mode is used.
const sheet = document.createElement("link");
sheet.rel = "stylesheet";
sheet.href = "/flashlight.css";
await new Promise((resolve, reject) => {
  sheet.onload = resolve;
  sheet.onerror = reject;
  document.head.append(sheet);
});

const tile = 56, side = 6 * tile, stride = 2 * side * 4;
const clamp = (value, max) => Math.max(0, Math.min(value, max));

// On a wide or tall screen spread the extra space between square patches,
// never stretch the letters. Only blank margins can cross a band boundary.
function axis(length, cell, drift) {
  const pitch = length / 6;
  const map = new Float32Array(length).fill(-1);
  for (let p = 0; p < length; p++) {
    const band = Math.floor((p + .5) / pitch);
    const start = band * pitch + (pitch - cell) * (.15 + .7 * drift[band] / 255);
    const u = (p + .5 - start) * tile / cell - .5;
    if (u >= 0 && u < tile - 1) map[p] = tile * band + u;
  }
  return map;
}

// A warm central spot, weaker reflector spill and a feathered outer edge.
// Tabulate it on resize, not for every pointer sample.
function reflector(diameter) {
  const light = new Float32Array(diameter * diameter);
  for (let y = 0; y < diameter; y++) {
    for (let x = 0; x < diameter; x++) {
      const u = (2*x+1)/diameter - 1, v = (2*y+1)/diameter - 1;
      const r = Math.hypot(u, v * 1.025);
      if (r >= 1) continue;
      const core = .82 / (1 + 4.3*r*r) ** 1.5;
      const spill = .17 / (1 + 1.45*r*r) + .034 * Math.exp(-(((r-.58)/.07) ** 2));
      const t = clamp((1-r)/.36, 1);
      light[y*diameter+x] = (core + spill) * t*t*(3-2*t) * (1-.06*u-.04*v);
    }
  }
  return light;
}

function surface(grain, x, y) {
  if (x < 0 || y < 0) return 1;
  const i = Math.floor(y)*stride + Math.floor(x)*4, j = i + side*4;
  const a = grain[i] ^ grain[j], b = grain[i+4] ^ grain[j+4];
  const c = grain[i+stride] ^ grain[j+stride], d = grain[i+stride+4] ^ grain[j+stride+4];
  const fx = x - Math.floor(x), fy = y - Math.floor(y);
  const top = a + (b-a)*fx, bottom = c + (d-c)*fx;
  const ink = top + (bottom-top)*fy;
  // The same four local samples give a shallow bevel under raking light.
  const slope = (b-a)*(1-fy) + (d-c)*fy + bottom-top;
  return Math.max(.055, 1 - (.87*ink + .105*slope)/255);
}

function wall(ctx, atlas) {
  const source = document.createElement("canvas");
  source.width = side * 2;
  source.height = side;
  const buffer = source.getContext("2d");
  buffer.drawImage(atlas, 0, 0);
  const grain = buffer.getImageData(0, 0, source.width, side).data;
  const drift = crypto.getRandomValues(new Uint8Array(12));
  let xs, ys, patch, light, last;
  function resize(width, height) {
    const cell = Math.min(width, height)/6;
    xs = axis(width, cell, drift);
    ys = axis(height, cell, drift.subarray(6));
    const diameter = 2 * Math.ceil(cell * 1.025);
    patch = ctx.createImageData(diameter, diameter);
    light = reflector(diameter);
    ctx.fillStyle = "#000";
    ctx.fillRect(0, 0, width, height);
    last = null;
  }
  function dark() {
    if (last) ctx.fillRect(last.x, last.y, patch.width, patch.height);
    last = null;
  }
  function illuminate(cx, cy) {
    dark();
    const {width, data} = patch;
    const x0 = Math.round(cx) - width/2, y0 = Math.round(cy) - width/2;
    for (let y = Math.max(0,y0); y < Math.min(ys.length,y0+width); y++) {
      for (let x = Math.max(0,x0); x < Math.min(xs.length,x0+width); x++) {
        const k = (y-y0)*width + x-x0, p = k*4;
        const power = light[k];
        // Anchor the paper grain to the wall rather than the moving lens.
        const tooth = .954 + grain[(y%side)*stride + (x%side)*4] * .00036;
        const reflected = power * tooth * surface(grain, xs[x], ys[y]);
        data[p] = reflected * 245;
        data[p+1] = reflected * (229 - 5*power);
        data[p+2] = reflected * (219 - 34*power);
        data[p+3] = 255;
      }
    }
    ctx.putImageData(patch, x0, y0);
    last = {x:x0, y:y0};
  }
  return {resize, illuminate, dark};
}

export function mountFlashlight(ctx, atlas, motion, signal) {
  const {canvas} = ctx, {width, height} = canvas;
  const scene = wall(ctx, atlas);
  const heading = document.getElementById("heading"), title = heading.textContent;
  const hint = document.createElement("span");
  hint.className = "beam-hint";
  hint.textContent = "按住滑动，或用方向键找字";
  heading.textContent = "手电寻字";
  heading.after(hint);
  motion.hidden = true;
  canvas.tabIndex = 0;
  canvas.setAttribute("role", "application");
  canvas.setAttribute("aria-label", "手电寻字。按住滑动或用方向键移动，Shift 加速。每字左侧两条刻度标示大写高度。");
  canvas.setAttribute("aria-describedby", "instruction");
  let x, y, timer, frame, drag, stopped = false;
  function extinguish() {
    clearTimeout(timer);
    cancelAnimationFrame(frame);
    frame = undefined;
    scene.dark();
    const id = drag?.id;
    drag = null;
    if (id !== undefined && canvas.hasPointerCapture(id)) canvas.releasePointerCapture(id);
  }
  function resize() {
    const w = canvas.clientWidth, h = canvas.clientHeight;
    if (!w || !h || signal.aborted) return;
    // Keep the single-pixel case markers sampled even on a small 1× display.
    const scale = Math.min(Math.max(devicePixelRatio || 1, side/Math.min(w,h)), 3, 2048/w, 1536/h);
    const nextW = Math.max(1, Math.round(w*scale)), nextH = Math.max(1, Math.round(h*scale));
    if (nextW === canvas.width && nextH === canvas.height && x !== undefined) return;
    extinguish();
    canvas.width = nextW;
    canvas.height = nextH;
    x = nextW/2;
    y = nextH/2;
    scene.resize(nextW, nextH);
  }
  function move(cx, cy) {
    x = clamp(cx, canvas.width-1);
    y = clamp(cy, canvas.height-1);
    if (frame === undefined) frame = requestAnimationFrame(() => {
      frame = undefined;
      scene.illuminate(x,y);
    });
  }
  canvas.addEventListener("pointerdown", event => {
    if (stopped || drag || !event.isPrimary || event.button !== 0 || document.hidden) return;
    event.preventDefault();
    extinguish();
    canvas.focus({preventScroll:true});
    canvas.setPointerCapture(event.pointerId);
    drag = {id:event.pointerId, x:event.clientX, y:event.clientY, moving:false};
  }, {signal});
  canvas.addEventListener("pointermove", event => {
    if (drag?.id !== event.pointerId || x === undefined) return;
    if (!drag.moving && Math.hypot(event.clientX-drag.x, event.clientY-drag.y) < 4) return;
    drag.moving = true;
    const rect = canvas.getBoundingClientRect();
    const u = (event.clientX-rect.left)/rect.width, v = (event.clientY-rect.top)/rect.height;
    // Lift the light off the finger, tapering the offset to zero at both ends
    // so the very bottom and very top remain reachable in portrait mode.
    const lift = event.pointerType === "touch" ? Math.min(56/rect.height, .12) * Math.sin(Math.PI*clamp(v,1)) : 0;
    move(u*canvas.width, (v-lift)*canvas.height);
  }, {signal});
  for (const type of ["pointerup", "pointercancel", "lostpointercapture"]) {
    canvas.addEventListener(type, event => {
      if (event.pointerId === drag?.id) extinguish();
    }, {signal});
  }
  canvas.addEventListener("keydown", event => {
    if (stopped || drag || x === undefined || document.hidden || event.altKey || event.ctrlKey || event.metaKey) return;
    const dx = Number(event.key === "ArrowRight") - Number(event.key === "ArrowLeft");
    const dy = Number(event.key === "ArrowDown") - Number(event.key === "ArrowUp");
    if (!dx && !dy) return;
    event.preventDefault();
    const step = Math.min(canvas.width, canvas.height)/(event.shiftKey ? 9 : 26);
    move(x+dx*step, y+dy*step);
    clearTimeout(timer);
    timer = setTimeout(extinguish, 1800);
  }, {signal});
  canvas.addEventListener("blur", extinguish, {signal});
  document.addEventListener("visibilitychange", extinguish, {signal});
  window.addEventListener("blur", extinguish, {signal});
  const observer = new ResizeObserver(resize);
  signal.addEventListener("abort", () => {
    observer.disconnect();
    extinguish();
    hint.remove();
    heading.textContent = title;
    motion.hidden = false;
    canvas.removeAttribute("tabindex");
    canvas.removeAttribute("aria-describedby");
    canvas.setAttribute("role", "img");
    canvas.width = width;
    canvas.height = height;
  }, {once:true});
  resize();
  observer.observe(canvas);
  return {stop() { stopped = true; extinguish(); }};
}
