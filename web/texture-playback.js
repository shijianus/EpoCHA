"use strict";
// Only composited server pixels arrive here. Buffer discard cannot prevent
// in-render reads, hooks, screenshots or extraction of the network atlas.
globalThis.texturePlayback = Object.freeze({
  version:"r042.3", frames:16, fps:30, columns:4, rows:4,
  frameAt(ms) { return Math.floor(Math.max(0,ms)*30/1000); },
  mount(canvas,atlas,frameCount) {
    const chunks=Array.isArray(atlas)?atlas:[atlas];
    const rows=Array.isArray(atlas)?4:(atlas.naturalHeight/canvas.height||15);
    const chunkFrames=rows*4,count=frameCount??chunks.length*chunkFrames;
    try { return mountWebGL(canvas,chunks,count,chunkFrames,rows); }
    catch {
      // A canvas cannot switch context types after successful WebGL creation.
      // Use a fresh surface even when shader compilation or upload failed.
      const replacement=canvas.cloneNode(false);
      canvas.replaceWith(replacement);
      const ctx=replacement.getContext("2d");
      if (!ctx) throw Error("Texture drawing unavailable");
      ctx.imageSmoothingEnabled=false;
      let disposed=false;
      const clear=()=>ctx.clearRect(0,0,replacement.width,replacement.height);
      return Object.freeze({
        canvas:replacement, backend:"2d",
        paint(ms,hidden) {
          if (disposed) return;
          clear();
          const index=Math.floor(Math.max(0,ms)*30/1000);
          if (hidden || index>=count) return;
          const frame=index%chunkFrames;
          ctx.drawImage(chunks[Math.floor(index/chunkFrames)],frame%4*replacement.width,Math.floor(frame/4)*replacement.height,
            replacement.width,replacement.height,0,0,replacement.width,replacement.height);
        },
        dispose() { if (!disposed) { clear(); disposed=true; } }
      });
    }
  }
});

function mountWebGL(canvas,chunks,count,chunkFrames,rows) {
    const gl=canvas.getContext("webgl",{preserveDrawingBuffer:false,alpha:true,antialias:false,depth:false,stencil:false,premultipliedAlpha:false});
    if (!gl) throw Error("WebGL unavailable");
    const shaders=[], program=gl.createProgram(), buffer=gl.createBuffer(), texture=gl.createTexture();
    let disposed=false;
    function dispose() {
      if (disposed) return;
      gl.clearColor(0,0,0,0); gl.clear(gl.COLOR_BUFFER_BIT);
      gl.deleteTexture(texture); gl.deleteBuffer(buffer); gl.deleteProgram(program);
      for (const shader of shaders) gl.deleteShader(shader);
      disposed=true;
    }
    try {
      for (const [type,source] of [
        [gl.VERTEX_SHADER,"attribute vec2 p; varying vec2 uv; void main(){uv=p*.5+.5;gl_Position=vec4(p,0.,1.);}"],
        [gl.FRAGMENT_SHADER,"precision mediump float; varying vec2 uv; uniform sampler2D atlas; uniform float frame; uniform float rows; void main(){vec2 tile=vec2(mod(frame,4.),floor(frame/4.));gl_FragColor=texture2D(atlas,(tile+vec2(uv.x,1.-uv.y))/vec2(4.,rows));}"]
      ]) {
        const shader=gl.createShader(type); shaders.push(shader);
        gl.shaderSource(shader,source); gl.compileShader(shader);
        if (!gl.getShaderParameter(shader,gl.COMPILE_STATUS)) throw Error("Shader unavailable");
        gl.attachShader(program,shader);
      }
      gl.linkProgram(program);
      if (!gl.getProgramParameter(program,gl.LINK_STATUS)) throw Error("Program unavailable");
      gl.useProgram(program); gl.bindBuffer(gl.ARRAY_BUFFER,buffer);
      gl.bufferData(gl.ARRAY_BUFFER,new Float32Array([-1,-1,1,-1,-1,1,1,1]),gl.STATIC_DRAW);
      const p=gl.getAttribLocation(program,"p"); gl.enableVertexAttribArray(p); gl.vertexAttribPointer(p,2,gl.FLOAT,false,0,0);
      gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D,texture);
      for (const key of [gl.TEXTURE_MIN_FILTER,gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D,key,gl.NEAREST);
      for (const key of [gl.TEXTURE_WRAP_S,gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D,key,gl.CLAMP_TO_EDGE);
      gl.texImage2D(gl.TEXTURE_2D,0,gl.RGBA,gl.RGBA,gl.UNSIGNED_BYTE,chunks[0]);
      if (gl.getError() !== gl.NO_ERROR) throw Error("Texture upload unavailable");
      gl.uniform1i(gl.getUniformLocation(program,"atlas"),0);
      gl.uniform1f(gl.getUniformLocation(program,"rows"),rows);
      const frame=gl.getUniformLocation(program,"frame");
      let uploaded=0;
      return Object.freeze({
        canvas, backend:"webgl",
        paint(ms,hidden) {
          if (disposed) return;
          gl.viewport(0,0,canvas.width,canvas.height); gl.clearColor(0,0,0,0); gl.clear(gl.COLOR_BUFFER_BIT);
          const index=Math.floor(Math.max(0,ms)*30/1000),chunk=Math.floor(index/chunkFrames);
          if (!hidden && index<count) {
            if(chunk!==uploaded){gl.texImage2D(gl.TEXTURE_2D,0,gl.RGBA,gl.RGBA,gl.UNSIGNED_BYTE,chunks[chunk]);uploaded=chunk}
            gl.uniform1f(frame,index%chunkFrames);gl.drawArrays(gl.TRIANGLE_STRIP,0,4);
          }
        }, dispose
      });
    } catch(error) { dispose(); throw error; }
}
