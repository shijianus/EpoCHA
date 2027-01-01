import './linux-only.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import { setImmediate } from 'node:timers/promises';

const source = readFileSync(new URL('./web/hold-page.js', import.meta.url), 'utf8');
const frameSource = ['cold-scan.js', 'letters-frame.js']
  .map(file => readFileSync(new URL('./web/' + file, import.meta.url), 'utf8')).join('\n');

class Element {
  constructor(tag, id = '') {
    this.tagName = tag.toUpperCase();
    this.id = id;
    this.children = [];
    this.dataset = {};
    this.listeners = new Map();
    this.hidden = this.disabled = false;
    this.textContent = this._value = '';
  }
  append(...children) {
    for (const child of children) {
      child.parentElement = this;
      this.children.push(child);
    }
  }
  replaceChildren(...children) { this.children = []; this._value = ''; this.append(...children); }
  get options() { return this.children.flatMap(child => child.tagName === 'OPTGROUP' ? child.options : [child]); }
  get value() { return this.tagName === 'SELECT' ? this.options.find(option => option.value === this._value)?.value ?? '' : this._value; }
  set value(value) { this._value = value; }
  setAttribute(name, value) { this[name] = value; }
  addEventListener(name, fn) { this.listeners.set(name, [...this.listeners.get(name) ?? [], fn]); }
  dispatch(name) { for (const fn of this.listeners.get(name) ?? []) fn({target:this, preventDefault() {}}); }
  focus() {}
}

const baseline = {id:'r027', name:'原版 · 动画', presentation:'animated', group:'baseline'};
const modes = [
  {id:'negative', name:'Negative Space · 正负空间', presentation:'static', group:'historical'},
  {id:'adaptive', name:'冷蓝流形 · 动画', presentation:'animated', group:'historical'},
  {id:'adaptive-negative', name:'曲面正负空间 · 静态', presentation:'static', group:'candidate'},
  {id:'relief', name:'曲面留白 · 静态实验', presentation:'static', group:'candidate'}
];

async function page(query = '', available = modes, defaultMode = 'adaptive-negative', question = 'text-recognition', enhancedModes = [baseline]) {
  const elements = new Map();
  const add = (tag, id, parent) => {
    const element = new Element(tag, id); elements.set(id, element); parent?.append(element); return element;
  };
  add('div', 'hold-widget'); add('p', 'result'); add('button', 'retry');
  if (question === 'text-recognition') {
    add('select', 'preview-mode');
    const settings = add('div', 'visual-settings');
    add('select', 'render-mode', settings);
    add('p', 'profile-note');
  }
  const get = id => elements.get(id);
  const mounts = [];
  let destroyed = 0;
  const mount = (slot, options) => { mounts.push(options); return {destroy() { destroyed++; }}; };
  const location = {href:'https://test.example/play/' + question + query, search:query, reload() {}};
  const profiles = ['classic', 'easy', 'standard', 'enhanced', 'hell'].map(id => ({
    id, name:id, default_render_mode:id === 'hell' ? defaultMode : 'r027', render_modes:id === 'hell' ? available : id === 'enhanced' ? enhancedModes : [baseline]
  }));
  await runInNewContext(source, {
    document:{body:{dataset:{question}}, getElementById:id => get(id) ?? null, createElement:tag => new Element(tag)},
    fetch:async () => ({ok:true, json:async () => ({demo_site:'test', text_profiles:profiles})}),
    EpoCHA:{mountTextRecognition:mount, mountHold:mount}, URL, URLSearchParams, location,
    history:{replaceState(state, title, url) { location.href = String(url); location.search = new URL(url).search; }}
  });
  assert.equal(get('result').textContent, '', 'page initialization failed');
  const visual = get('render-mode');
  const choose = id => {
    assert.ok(!visual.disabled && visual.options.some(option => option.value === id));
    visual.value = id; visual.dispatch('change');
  };
  const level = id => { get('preview-mode').value = id; get('preview-mode').dispatch('change'); };
  const selected = expected => {
    assert.equal(visual.value, expected);
    assert.deepEqual(new URL(location.href).searchParams.getAll('render_mode'), [expected]);
    assert.equal(mounts.at(-1).renderMode, expected);
    assert.equal(Object.hasOwn(mounts.at(-1), 'renderModes'), false);
  };
  return {get, mounts, visual, choose, level, selected, location, destroyed:() => destroyed};
}

test('R035 one mode from either group replaces the previous selection and widget', async () => {
  const p = await page('?level=hell');
  assert.ok(!p.get('visual-settings').hidden && !p.visual.disabled);
  assert.deepEqual(p.visual.children.map(group => [group.tagName, group.label, group.options.map(option => option.value)]), [
    ['OPTGROUP', '当前实验候选', ['adaptive-negative', 'relief']],
    ['OPTGROUP', '历史对照', ['negative', 'adaptive']]
  ]);
  for (const option of p.visual.options) assert.equal(option.textContent, modes.find(mode => mode.id === option.value).name);
  p.selected('adaptive-negative');
  p.choose('relief');
  p.selected('relief');
  p.choose('adaptive');
  p.selected('adaptive');
  assert.equal(p.destroyed(), 2);
  assert.equal(p.mounts.length, 3);
  assert.equal(p.mounts[0].renderMode, 'adaptive-negative');
});

test('R043 enhanced keeps original and frozen Texture in a working dropdown', async () => {
  const frozen = {id:'texture-r041', name:'Texture · 旧版动态', presentation:'animated', group:'historical'};
  const p = await page('?level=enhanced&render_mode=texture-r041', modes, 'adaptive-negative', 'text-recognition', [baseline, frozen]);
  assert.equal(p.get('visual-settings').hidden, false);
  assert.equal(p.visual.disabled, false);
  assert.deepEqual(p.visual.options.map(option => option.value), ['r027', 'texture-r041']);
  p.selected('texture-r041');
  p.choose('r027');
  assert.equal(Object.hasOwn(p.mounts.at(-1), 'renderMode'), false);
  p.choose('texture-r041'); p.selected('texture-r041');
  p.level('hell'); p.selected('adaptive-negative');
  assert.equal(p.visual.options.some(option => option.value === 'texture-r041'), false);
  p.level('enhanced'); assert.equal(p.visual.value, 'r027');
  p.choose('texture-r041'); p.level('easy');
  assert.equal(p.get('visual-settings').hidden, true);
  assert.equal(new URL(p.location.href).searchParams.has('render_mode'), false);
});

test('R035 legacy links keep only the first authorized mode and preserve unrelated parameters', async () => {
  const p = await page('?level=hell&render_mode=missing&render_mode=r027&render_mode=adaptive&render_mode=relief&render_mode=adaptive&from=archive');
  p.selected('adaptive');
  assert.equal(new URL(p.location.href).searchParams.get('from'), 'archive');
  p.choose('relief');
  p.selected('relief');
  assert.equal(new URL(p.location.href).searchParams.get('from'), 'archive');
  const single = await page('?level=hell&render_mode=negative');
  single.selected('negative');
});

test('R035 all four other levels remove selections, dispose the old instance and restore only the authorized default on return', async () => {
  const p = await page('?level=hell&render_mode=adaptive&render_mode=relief');
  for (const level of ['classic', 'easy', 'standard', 'enhanced']) {
    p.level(level);
    assert.equal(p.get('visual-settings').hidden, true);
    assert.equal(p.visual.disabled, true);
    assert.equal(p.visual.value, '');
    assert.equal(new URL(p.location.href).searchParams.has('render_mode'), false);
    assert.equal(p.mounts.at(-1).level, level);
    for (const key of ['renderMode', 'renderModes']) assert.equal(Object.hasOwn(p.mounts.at(-1), key), false);
    p.level('hell');
    p.selected('adaptive-negative');
  }
  assert.equal(p.destroyed(), 8);
});

test('R035 catalog policy controls fallback, singleton, history-only and unavailable hell profiles', async () => {
  const relief = await page('?level=hell&render_mode=adaptive-negative', [modes[0], modes[3]], 'relief');
  relief.selected('relief');
  const single = await page('?level=hell&render_mode=r027', [modes[3]], 'relief');
  single.selected('relief');
  assert.ok(!single.get('visual-settings').hidden);
  assert.deepEqual(single.visual.children.map(group => group.label), ['当前实验候选']);
  const history = await page('?level=hell', modes.slice(0, 2), 'negative');
  history.selected('negative');
  assert.deepEqual(history.visual.children.map(group => group.label), ['历史对照']);
  for (const available of [[], [baseline]]) {
    const p = await page('?level=hell&render_mode=r027&render_mode=adaptive', available, '');
    assert.ok(p.get('preview-mode').options.find(option => option.value === 'hell').disabled);
    assert.equal(p.get('preview-mode').value, 'standard');
    assert.ok(p.get('visual-settings').hidden && p.visual.disabled);
    assert.equal(new URL(p.location.href).searchParams.has('render_mode'), false);
    assert.equal(p.mounts.at(-1).level, 'standard');
    assert.equal(p.visual.options.length, 0);
  }
});

test('R033 default remains standard, and hold never receives text rendering options', async () => {
  const standard = await page('?render_mode=negative');
  assert.equal(standard.mounts[0].level, 'standard');
  assert.equal(new URL(standard.location.href).searchParams.has('render_mode'), false);
  const hold = await page('?render_mode=adaptive', modes, '', 'hold');
  assert.equal(hold.get('visual-settings'), undefined);
  assert.equal(hold.mounts[0].level, 'easy');
  for (const key of ['renderMode', 'renderModes']) assert.equal(Object.hasOwn(hold.mounts[0], key), false);
});

test('R033 only the same-origin trial parent can use gateway credentials', async () => {
  const origin = 'https://test.example';
  const trial = {origin, pathname:'/play/text-recognition'};
  for (const [parent, declared, expected] of [
    [{location:trial}, origin, 'same-origin'],
    [{location:{...trial, pathname:'/app'}}, origin, 'omit'],
    [{location:trial}, 'https://other.example', 'omit'],
    [{get location() { throw new Error('cross origin'); }}, origin, 'omit']
  ]) {
    const document = new Element('document');
    document.getElementById = () => Object.assign(new Element('div'), {getContext:() => ({clearRect() {}})});
    const calls = [];
    await runInNewContext(frameSource, {
      document, window:new Element('window'), parent:{postMessage() {}, get location() { return parent.location; }},
      location:{origin, search:`?origin=${declared}&channel=frame&site=test&level=hell`},
      AbortController, URL, URLSearchParams, matchMedia:() => new Element('media'), requestAnimationFrame:fn => fn(),
      clearTimeout() {}, clearInterval() {},
      fetch:async (path, options) => { calls.push([path, options.credentials]); return {ok:false, status:401}; }
    });
    assert.deepEqual(calls, [['/api/challenge', expected]]);
  }
});

test('R034 renders the closing transition from the last and first tiles only', () => {
  const paintSource = readFileSync(new URL('./web/cold-scan.js', import.meta.url), 'utf8');
  const scan = runInNewContext(paintSource + '\ncoldScan');
  assert.equal(scan.period, 1800);
  const atlas = {naturalWidth:1056, naturalHeight:288};
  for (const [ms,expected] of [[0,[[0,1]]], [75,[[0,1],[1,.25]]], [1725,[[11,1],[0,.75]]], [1800,[[0,1]]]]) {
    const layers = [];
    const ctx = {save() {}, restore() {}, drawImage(image, x, y, width, height) {
      assert.equal(image, atlas);
      assert.deepEqual([width,height],[264,96]);
      layers.push([x/264 + 4*y/96, this.globalAlpha]);
    }};
    scan.paint(ctx, atlas, ms, true);
    assert.deepEqual(layers, expected);
  }
});

test('R033 frame rejects inconsistent challenge metadata, advances on retries and clears animation on static reload', async () => {
  const nodes = new Map();
  const get = id => {
    if (!nodes.has(id)) nodes.set(id, new Element('div', id));
    return nodes.get(id);
  };
  const draws = [], frames = new Map(), clocks = new Set(), media = new Element('media');
  let specks = 0;
  const context = {clearRect() {}, fillRect(x,y,w,h) {
    assert.ok(x >= 0 && x < 264 && y >= 0 && y < 96 && w === 1 && h === 1);
    assert.ok(this.globalAlpha > 0 && this.globalAlpha <= .12);
    specks++;
  }, save() {}, restore() {},
    drawImage(image, x, y, w, h) {
      const tile = Math.floor(x/264) + 4*Math.floor(y/96);
      assert.ok(x >= 0 && y >= 0 && x+w <= (tile%4+1)*264 && y+h <= (Math.floor(tile/4)+1)*96);
      draws.push(tile);
    }};
  Object.assign(get('sample'), {width:264, height:96, getContext:() => context});
  const requests = [];
  const replies = [{render_mode:'adaptive'}, {presentation:'static'}, {level:'easy'}, {render_mode:undefined}, {}, {}, {}];
  const document = new Element('document');
  document.getElementById = get;
  await runInNewContext(frameSource, {
    document, window:new Element('window'), parent:{postMessage() {}}, location:{search:'?origin=https://test.example&channel=frame&site=test&level=hell&render_mode=adaptive-negative&render_mode=adaptive'},
    AbortController, URL, URLSearchParams, matchMedia:() => media,
    requestAnimationFrame(fn) { frames.set(fn, fn); return fn; }, cancelAnimationFrame(fn) { frames.delete(fn); },
    setTimeout() {}, clearTimeout() {}, setInterval(fn) { clocks.add(fn); return fn; }, clearInterval(fn) { clocks.delete(fn); },
    Image:class { async decode() { const animated = this.src.endsWith('animated'); this.naturalWidth = animated ? 1056 : 264; this.naturalHeight = animated ? 288 : 96; } },
    solveQuestionProof:async () => 'proof',
    fetch:async (path, options) => {
      const request = JSON.parse(options.body); requests.push(request);
      const presentation = request.render_mode === 'adaptive' ? 'animated' : 'static';
      const reply = {type:'text-recognition', mode:'visual', level:'hell', case_sensitive:true, mime:'image/png', expires:Math.floor(Date.now()/1000)+60,
        challenge:'fixture-' + requests.length, render_mode:request.render_mode, presentation, ...replies.shift()};
      reply.image = reply.presentation;
      return {ok:true, json:async () => reply};
    }
  });
  for (let i = 0; i < 7; i++) {
    if (i) get('refresh').dispatch('click');
    await setImmediate();
    if (i === 0) {
      // The one-shot parent presentation notification is independent of playback.
      const callbacks = [...frames.values()]; frames.clear();
      for (const fn of callbacks) fn(0);
    }
    assert.equal(requests.length, i + 1);
    assert.equal(requests[i].render_mode, i % 2 ? 'adaptive' : 'adaptive-negative');
    assert.equal(Object.hasOwn(requests[i], 'render_modes'), false);
    if (i < 4) {
      assert.equal(get('sample').dataset.ready, undefined);
      assert.equal(get('answer').disabled, true);
      assert.match(get('feedback').textContent, /加载失败/);
    } else {
      assert.equal(get('sample').dataset.ready, 'true');
      assert.equal(get('sample').dataset.renderMode, requests[i].render_mode);
      assert.equal(get('motion').disabled, i % 2 === 0);
      assert.equal(clocks.size, 0);
      if (i === 5) {
        let time = 0;
        const tick = () => {
          const callbacks = [...frames.values()]; frames.clear(); draws.length = specks = 0;
          for (const fn of callbacks) fn(time);
          assert.equal(frames.size, 1, 'single active animation');
          assert.ok(draws.length > 0);
          assert.ok(media.matches ? specks === 0 : specks > 0 && specks <= 200);
          time += 25;
        };
        const cycle = ms => {
          tick();
          const exposure = [0,0,0,0,0,0];
          for (let t = 0; t < ms; t += 25) {
            const step = Math.floor(t * 12 / ms);
            const tiles = [...new Set(draws)];
            const boundary = t % (ms / 12) === 0;
            assert.deepEqual(tiles, boundary ? [step] : [step, (step + 1) % 12]);
            const lit = new Set(tiles.map(n => n >> 1));
            assert.ok(lit.size <= 2, 'no three-character transition');
            exposure[tiles[0] >> 1] += 25;
            tick();
          }
          assert.deepEqual(exposure, Array(6).fill(ms/6));
          assert.deepEqual([...new Set(draws)], [0], 'cycle closes');
        };
        assert.match(get('motion').textContent, /放慢.*0\.5/);
        cycle(1800);
        get('motion').dispatch('click');
        assert.match(get('motion').textContent, /恢复.*1/);
        cycle(3600);
        for (let j = 0; j < 30; j++) tick();
        const beforeSwitch = [...new Set(draws)];
        assert.deepEqual(beforeSwitch, [2,3]);
        get('motion').dispatch('click');
        tick();
        assert.deepEqual([...new Set(draws)], beforeSwitch, 'speed change keeps position');
        document.hidden = true; document.dispatch('visibilitychange');
        assert.equal(frames.size, 0);
        time += 1975;
        document.hidden = false; document.dispatch('visibilitychange');
        assert.equal(frames.size, 1);
        tick();
        assert.deepEqual([...new Set(draws)], beforeSwitch, 'hidden time is excluded');
        media.matches = true; media.dispatch('change');
        assert.match(get('motion').textContent, /恢复.*1/);
        tick();
        for (let j = 0; j < 12; j++) tick();
        assert.deepEqual([...new Set(draws)], [3,4]);
        assert.equal(requests.length, i + 1);
      } else {
        assert.equal(frames.size, 0);
      }
      if (i > 4) assert.equal(requests[i].replace_challenge, 'fixture-' + i);
    }
  }
});
