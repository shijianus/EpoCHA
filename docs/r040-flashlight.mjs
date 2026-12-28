import assert from 'node:assert/strict';
import {setTimeout as delay} from 'node:timers/promises';

export async function assertBlack({evaluate, lookup, stable}) {
  await stable(true);
  assert.ok(await evaluate(`(() => {
    const c = ${lookup('#sample')};
    const data = c.getContext('2d').getImageData(0,0,c.width,c.height).data;
    return data.length > 0 && data.every((v,i) => v === (i%4 === 3 ? 255 : 0));
  })()`), 'expected a fresh opaque black surface');
}

export async function checkFlashlight({call, evaluate, lookup, until, stable, shot, checkDialog}) {
  const sample = lookup('#sample');
  const bounds = () => evaluate(`(() => {
    const f = document.querySelector('iframe').getBoundingClientRect();
    const b = ${sample}.getBoundingClientRect();
    return {x:f.x+b.x, y:f.y+b.y, w:b.width, h:b.height};
  })()`);
  const measure = () => evaluate(`(() => {
    const c = ${sample}, w = c.width, h = c.height;
    const data = c.getContext('2d').getImageData(0,0,w,h).data;
    let count = 0, left = w, right = -1, top = h, bottom = -1, peak = 0, warm = 0;
    for (let i = 0; i < data.length; i += 4) {
      if (data[i+3] !== 255) throw Error('transparent search surface');
      if (!(data[i] || data[i+1] || data[i+2])) continue;
      const x = i/4%w, y = Math.floor(i/4/w);
      count++; peak = Math.max(peak, data[i]);
      if (data[i] > data[i+2]+12) warm++;
      left = Math.min(x,left); right = Math.max(x,right);
      top = Math.min(y,top); bottom = Math.max(y,bottom);
    }
    return {count, peak, warm, fraction:count/(w*h), x:(left+right+1)/(2*w), y:(top+bottom+1)/(2*h),
      span:(right-left+1)/(bottom-top+1), left:left/w, top:top/h};
  })()`);
  const dark = async () => (await measure()).count === 0;
  const at = async (x,y) => {
    const light = await measure();
    return light.peak > 155 && light.warm > 100 && light.fraction > .01 && light.fraction < .14 &&
      Math.abs(light.x-x) < .035 && Math.abs(light.y-y) < .035 && light.span > .85 && light.span < 1.18;
  };
  await stable(true);
  let box = await bounds();
  const point = (x,y) => ({x:box.x+box.w*x,y:box.y+box.h*y});
  const mouse = (type,x,y) => call('Input.dispatchMouseEvent', {
    type,...point(x,y),button:'left',buttons:type === 'mouseReleased' ? 0 : 1,clickCount:1
  });
  assert.ok(await dark(), 'initial canvas must be opaque black');
  await mouse('mousePressed', .22,.28);
  await delay(120);
  assert.ok(await dark(), 'holding still is not travel');
  await mouse('mouseReleased', .22,.28);
  assert.ok(await dark(), 'a tap cannot turn the light on');
  await mouse('mousePressed', .28,.28);
  await mouse('mouseMoved', .28,.70);
  await until('vertical flashlight movement', () => at(.28,.70));
  await mouse('mouseMoved', .71,.70);
  await until('horizontal movement clears the previous spot', () => at(.71,.70));
  await mouse('mouseMoved', .50,.50);
  await until('diagonal movement', () => at(.50,.50));
  const bands = await evaluate(`(() => {
    const c = ${sample}, w = c.width, h = c.height, data = c.getContext('2d').getImageData(0,0,w,h).data;
    const bins = Array.from({length:12}, () => []);
    for (let y=0; y<h; y++) for (let x=0; x<w; x++) {
      const d = Math.floor(Math.hypot(x+.5-w/2,y+.5-h/2)*60/Math.min(w,h));
      if (d < bins.length) bins[d].push(data[(y*w+x)*4]);
    }
    return bins.map(bin => bin.sort((a,b)=>a-b)[Math.floor(.8*bin.length)]);
  })()`);
  assert.ok(bands[0] > bands[4]+30 && bands[4] > bands[8]+30 && bands[8] > 4 && bands[11] === 0,
    `expected hotspot, spill and a soft edge: ${bands}`);
  await shot('flashlight-beam-375.png');
  // The lamp alone would also pass the falloff check. Test the illuminated
  // ink, not a server-supplied list of occupied positions or a debug overlay.
  const rows = Array(6).fill(0), columns = Array(6).fill(0);
  let firstRow;
  for (let col = 0; col < 6; col++) {
    for (let row = 0; row < 6; row++) {
      const x = (col+.5)/6, y = (row+.5)/6;
      await mouse('mouseMoved',x,y);
      const ink = await evaluate(`(async () => {
        await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
        const c = ${sample}, r = Math.floor(Math.min(c.width,c.height)*.48/6);
        const data = c.getContext('2d').getImageData(Math.round(c.width*${x})-r,Math.round(c.height*${y})-r,2*r,2*r).data;
        let dark = 0, paper = 0;
        for (let i = 0; i < data.length; i += 4) {
          const u = (i/4)%(2*r)-r+.5, v = Math.floor(i/(8*r))-r+.5;
          if (u*u+v*v >= (r-1)**2) continue;
          if (data[i] > 0 && data[i] < 62) dark++;
          if (data[i] > 125) paper++;
        }
        if (paper < 100) throw Error('light did not reach the sampling region');
        return dark >= 8;
      })()`);
      if (ink) {
        columns[col]++;
        rows[row]++;
        if (col === 0) {
          firstRow = y;
          await shot('flashlight-illuminated-375.png');
        }
      }
    }
  }
  assert.ok(rows.every(n => n === 1) && columns.every(n => n === 1), 'expected six illuminated glyphs in distinct rows and columns');
  await mouse('mouseReleased', 5.5/6,5.5/6);
  await until('mouse release extinguishes light', dark);

  const touch = (type,x,y) => call('Input.dispatchTouchEvent', {type,
    touchPoints:x === undefined ? [] : [{...point(x,y),id:1}]});
  await call('Emulation.setTouchEmulationEnabled', {enabled:true});
  try {
    await touch('touchStart', .40,.25);
    assert.ok(await dark(), 'touch without sliding');
    await touch('touchMove', .40,.52);
    await touch('touchMove', .40,.68);
    await until('beam above fingertip', async () => {
      const m = await measure();
      return m.count > 0 && Math.abs(m.x-.40)<.04 && m.y < .65 && m.y > .50;
    });
    await touch('touchCancel');
    await until('touch cancellation', dark);
  } finally {
    await call('Emulation.setTouchEmulationEnabled', {enabled:false});
  }
  const key = async (name, code) => {
    for (const type of ['keyDown','keyUp']) await call('Input.dispatchKeyEvent', {type,key:name,code:name,windowsVirtualKeyCode:code});
  };
  await evaluate(sample+'.focus()');
  await key('ArrowDown',40);
  await until('keyboard light', async () => !(await dark()));
  const down = await measure();
  await key('ArrowLeft',37);
  await until('keyboard horizontal travel', async () => (await measure()).x < down.x-.01);
  await key('ArrowUp',38);
  await until('keyboard vertical travel', async () => (await measure()).y < down.y-.01);
  await until('keyboard idle blackout', dark, 4000);
  await key('ArrowRight',39);
  await until('keyboard resume', async () => !(await dark()));
  await evaluate(lookup('#answer')+'.focus()');
  assert.ok(await dark(), 'input focus extinguishes light');

  const viewports = [];
  for (const [width,height,dpr] of [[320,480,1],[320,568,1],[667,320,1],[375,667,2],[1440,900,1],[3840,2160,1],[375,667,1]]) {
    await call('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:dpr,mobile:false});
    await stable(true);
    box = await bounds();
    const [dialogWidth,dialogHeight] = await checkDialog();
    assert.ok(box.w >= dialogWidth*.88 && box.h >= dialogHeight*.48, `small search area: ${JSON.stringify(box)}`);
    assert.ok(await evaluate(`(() => {
      const d = document.querySelector('iframe').contentDocument;
      const b = s => d.querySelector(s).getBoundingClientRect();
      const root = d.documentElement;
      return getComputedStyle(document.documentElement).overflowY !== 'hidden' &&
        root.scrollWidth <= root.clientWidth && root.scrollHeight <= root.clientHeight &&
        b('.ec-panel-head').bottom <= b('#sample').top && b('#sample').bottom <= b('#instruction').top &&
        b('#instruction').bottom <= b('#answer').top && b('#submit').right <= b('#refresh').left &&
        ['#sample','#answer','#submit','#refresh'].every(s => {
          const r = b(s);
          return r.width >= 42 && r.height >= 42 && r.left >= 0 && r.top >= 0 && r.right <= root.clientWidth+1 && r.bottom <= root.clientHeight+1;
        });
    })()`), 'overlap, clipping or host scroll lock');
    assert.ok(await dark(), 'no residual ink after resizing');
    await mouse('mousePressed', .3,.3);
    await mouse('mouseMoved', .67,.50);
    await until('round localized beam after resize', () => at(.67,.50));
    const {fraction,span} = await measure();
    viewports.push({width,height,dpr,dialogWidth,dialogHeight,searchWidth:box.w,searchHeight:box.h,litFraction:fraction,beamAspect:span});
    if (width === 1440 || width === 667 || width === 3840 || height === 480) await shot(`flashlight-beam-${width}.png`);
    if (width === 1440) {
      await mouse('mouseMoved', .5/6,firstRow);
      await until('return to the same column after rotation', async () => (await measure()).left === 0);
      await shot('flashlight-illuminated-1440.png');
    }
    await mouse('mouseMoved', .99,.99);
    await until('bottom-right corner reachable', async () => {
      const m = await measure();
      return m.count > 0 && m.left > .79 && m.top > .79;
    });
    await mouse('mouseReleased', .99,.99);
    await until('blackout after resize', dark);
  }
  return {viewports,radialBrightness:bands,visibleLetters:columns.reduce((n,v) => n+v,0)};
}
