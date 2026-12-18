"use strict";
const coldScan = (() => {
  const period = 1800, slices = 12;
  function paint(ctx, atlas, elapsed, reduced) {
    const width = atlas.naturalWidth / 4, height = atlas.naturalHeight / 3;
    const position = (elapsed % period) * slices / period;
    const index = Math.floor(position), part = position - index;
    const phase = 2 * Math.PI * position / slices;
    function layer(n) {
      const x = n % 4 * width, y = Math.floor(n / 4) * height;
      if (reduced) {
        ctx.drawImage(atlas, x, y, width, height, 0, 0, width, height);
        return;
      }
      // Crop inside each tile so interpolation never samples a neighboring glyph.
      for (let row = 0; row < height; row += 3) {
        const dx = 1.15 * Math.sin(row / 17 + 2 * phase);
        const dy = .85 * Math.sin(row / 21 - phase) * Math.sin(Math.PI * row / (height - 3));
        ctx.drawImage(atlas, x + 2 + dx, y + row + dy, width - 4, 3, 0, row, width, 3);
      }
    }
    ctx.save();
    ctx.globalAlpha = 1;
    layer(index);
    if (part) {
      // Bias both sides of the handoff toward the complete view (even tile).
      const mix = part * part * (3 - 2 * part);
      ctx.globalAlpha = index % 2 ? 1 - (1 - mix) ** 2 : mix ** 2;
      layer((index + 1) % slices);
    }
    if (!reduced) {
      ctx.fillStyle = "#0f3450";
      ctx.globalAlpha = .10;
      for (let i = 0; i < 160; i++) {
        ctx.fillRect(Math.floor(Math.random() * width), Math.floor(Math.random() * height), 1, 1);
      }
    }
    ctx.restore();
  }
  return {period, paint};
})();
