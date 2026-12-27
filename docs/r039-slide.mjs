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
  const touch = (type, part) => call('Input.dispatchTouchEvent', {type,
    touchPoints:part === undefined ? [] : [{x:sample.x+part*sample.width, y:sample.y, id:1}]});
  await call('Emulation.setTouchEmulationEnabled', {enabled:true});
  try {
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
}
