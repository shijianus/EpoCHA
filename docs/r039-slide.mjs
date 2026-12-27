import assert from 'node:assert/strict';
import {setTimeout as delay} from 'node:timers/promises';

export async function checkSlide({call, evaluate, lookup, pixels, until, stable, shot}) {
  await stable(true);
  const control = lookup('#slide-range');
  const position = () => evaluate(control + '.valueAsNumber');
  const key = async (key, code) => {
    for (const type of ['keyDown', 'keyUp']) await call('Input.dispatchKeyEvent', {type, key, code:key, windowsVirtualKeyCode:code});
  };
  const box = selector => evaluate(`(() => {
    const f = document.querySelector('iframe').getBoundingClientRect();
    const r = ${lookup(selector)}.getBoundingClientRect();
    return {x:f.x+r.x, y:f.y+r.y+r.height/2, width:r.width, height:r.height};
  })()`);
  const track = await box('#slide-range');
  assert.ok(track.height >= 44 && track.width >= 180);
  assert.equal(await position(), 0);
  const cover = await pixels();
  await delay(330);
  assert.equal(await pixels(), cover, 'no autoplay');
  await evaluate(`(() => {
    const c = ${lookup('#sample')};
    window.slideCover = c.getContext('2d').getImageData(0, 0, c.width, c.height).data;
  })()`);
  const windowBounds = () => evaluate(`(() => {
    const c = ${lookup('#sample')}, data = c.getContext('2d').getImageData(0, 0, c.width, c.height).data;
    let left = c.width, right = -1;
    for (let p = 0; p < data.length; p += 4) {
      if (data[p] === window.slideCover[p] && data[p+1] === window.slideCover[p+1]) continue;
      const x = p / 4 % c.width;
      left = Math.min(x, left); right = Math.max(x, right);
    }
    return {left, right, width:right-left+1};
  })()`);
  const mouse = (type, x) => call('Input.dispatchMouseEvent', {
    type, x:track.x+x, y:track.y, button:'left', buttons:type==='mouseReleased'?0:1, clickCount:1
  });
  await mouse('mousePressed', track.width * .55);
  await mouse('mouseReleased', track.width * .55);
  assert.ok((await pixels()) === cover, 'clicking the track without dragging must not reveal letters');
  await mouse('mousePressed', 15);
  await mouse('mouseMoved', track.width * .28);
  const first = await windowBounds();
  assert.ok(first.left > 0 && first.right < 132 && first.width >= 44 && first.width <= 76, JSON.stringify(first));
  await mouse('mouseMoved', track.width * .75);
  await mouse('mouseReleased', track.width * .75);
  const last = await windowBounds();
  assert.ok(last.left > 132 && last.width >= 44 && last.width <= 76, JSON.stringify(last));
  await shot('slide-window-375.png');
  await until('idle re-cover', async () => (await pixels()) === cover, 4000);
  await evaluate(control + '.focus()');
  await key('Home', 36);
  assert.equal(await position(), 0);
  await key('ArrowRight', 39);
  assert.ok(await position() > 0);
  assert.equal((await windowBounds()).left, 0);
  await key('End', 35);
  assert.equal((await windowBounds()).right, 263);
  await evaluate(lookup('#answer') + '.focus()');
  assert.equal(await pixels(), cover, 'answer focus re-covers the plate');

  const sample = await box('#sample');
  const touch = (type, part, area = sample) => call('Input.dispatchTouchEvent', {type,
    touchPoints:part === undefined ? [] : [{x:area.x+part*area.width, y:area.y, id:1}]});
  await call('Emulation.setTouchEmulationEnabled', {enabled:true});
  try {
    await touch('touchStart', .4, track);
    await touch('touchEnd');
    await delay(100);
    assert.ok((await pixels()) === cover, 'a tap on the slider must not reveal letters');
    await touch('touchStart', .1, track);
    await touch('touchMove', .4, track);
    await touch('touchMove', .8, track);
    await touch('touchEnd');
    await until('slider touch drag', async () => (await position()) > 70 && (await pixels()) !== cover);
    await until('touch re-cover', async () => (await pixels()) === cover, 4000);
    await touch('touchStart', .8);
    assert.equal(await pixels(), cover, 'holding still must not reveal letters');
    await touch('touchMove', .7);
    await touch('touchMove', .28);
    await until('backwards touch drag', async () => (await position()) < 40 && (await pixels()) !== cover);
    assert.ok((await windowBounds()).right < 132);
    await touch('touchCancel');
    await until('touch cancellation', async () => (await pixels()) === cover, 850);
  } finally {
    await call('Emulation.setTouchEmulationEnabled', {enabled:false});
    await evaluate('delete window.slideCover');
  }
  for (const [width, height] of [[320, 568], [667, 320], [375, 667]]) {
    await call('Emulation.setDeviceMetricsOverride', {width, height, deviceScaleFactor:1, mobile:false});
    await stable(true);
    assert.ok(await evaluate(`(() => {
      const d = document.querySelector('iframe').contentDocument;
      const rect = s => d.querySelector(s).getBoundingClientRect();
      const image = rect('#sample'), slider = rect('#slide-range');
      return image.height >= 70 && image.bottom <= slider.top && slider.height >= 44 &&
        ['#sample','#slide-range','#answer','#submit','#refresh'].every(s => {
          const r = rect(s);
          return r.left >= 0 && r.top >= 0 && r.right <= d.documentElement.clientWidth + 1 && r.bottom <= d.documentElement.clientHeight + 1;
        });
    })()`), `slide controls clipped or overlapping at ${width}x${height}`);
  }
}
