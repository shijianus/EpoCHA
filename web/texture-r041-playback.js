"use strict";
// Only composited images are available here. Never reconstruct a glyph mask.
globalThis.frozenTexturePlayback = Object.freeze({
  version: "r041.1", frames: 30, fps: 30, columns: 4, rows: 8,
  frameAt(milliseconds) { return Math.floor(Math.max(0, milliseconds) * 30 / 1000) % 30; },
  paint(ctx, atlas, milliseconds, paused) {
    if (paused) { ctx.clearRect(0, 0, ctx.canvas.width, ctx.canvas.height); return; }
    const index = this.frameAt(milliseconds);
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(atlas, index % 4 * 264, Math.floor(index / 4) * 96, 264, 96,
      0, 0, ctx.canvas.width, ctx.canvas.height);
  }
});
