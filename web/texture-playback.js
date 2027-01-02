"use strict";
// Public final composite pixels only. This format is a size optimization,
// not a barrier to extraction, screenshots or frame analysis.
globalThis.texturePlayback = Object.freeze({
  version:"r042.5", mime:"application/vnd.epocha.texture-bitset", frames:60, fps:30, frameBytes:792,
  frameAt(ms) { return Math.floor(Math.max(0,ms)*30/1000)%60; },
  decode(raw) {
    if (!(raw instanceof Uint8Array) || raw.length<12 || raw.length>90000 ||
        new TextDecoder().decode(raw.subarray(0,8))!=="EPTX01\r\n") throw Error("bitset header");
    const n = new DataView(raw.buffer,raw.byteOffset,raw.byteLength).getUint32(8,true);
    if (n>8192 || raw.length!==12+n+60*792) throw Error("bitset length");
    const q = JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(raw.subarray(12,12+n)));
    if (q.render_mode!=="texture" || q.renderer_version!=="r042.5" || q.texture_frames!==60 ||
        q.mime!==this.mime || "image" in q || "texture_images" in q || "texture_bits" in q) throw Error("bitset metadata");
    q.texture_bits = raw.subarray(12+n);
    return q;
  },
  mount(canvas,bits,count) {
    if (!(bits instanceof Uint8Array) || count!==60 || bits.length!==count*792 ||
        canvas.width!==264 || canvas.height!==96) throw Error("bitset dimensions");
    const ctx = canvas.getContext("2d");
    if (!ctx) throw Error("Texture drawing unavailable");
    ctx.imageSmoothingEnabled = false;
    const image = ctx.createImageData(264,96), pixels = image.data;
    const palette = [[80,88,96],[226,224,216]];
    let disposed = false, previous = -1;
    const clear = () => { ctx.clearRect(0,0,264,96); previous = -1; };
    return Object.freeze({
      canvas, backend:"2d",
      paint(ms,hidden) {
        if (disposed) return;
        if (hidden) { clear(); return; }
        const frame = Math.floor(Math.max(0,ms)*30/1000)%count;
        if (frame===previous) return;
        for (let cell=0;cell<132*48;cell++) {
          const color = palette[(bits[frame*792+(cell>>3)]>>(7-(cell&7)))&1];
          const x=(cell%132)*2,y=Math.floor(cell/132)*2;
          for (let dy=0;dy<2;dy++) for (let dx=0;dx<2;dx++) {
            const p=((y+dy)*264+x+dx)*4;
            pixels[p]=color[0];pixels[p+1]=color[1];pixels[p+2]=color[2];pixels[p+3]=255;
          }
        }
        ctx.putImageData(image,0,0);previous=frame;
      },
      dispose() { if (!disposed) { clear();bits=null;disposed=true; } }
    });
  }
});
