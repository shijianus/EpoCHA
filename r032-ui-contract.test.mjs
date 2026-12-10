import './linux-only.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';

const source = readFileSync(new URL('./web/hold-page.js', import.meta.url), 'utf8');

class Element {
  constructor(tag, id = '') {
    this.tagName = tag.toUpperCase();
    this.id = id;
    this.children = [];
    this.dataset = {};
    this.listeners = new Map();
    this.hidden = false;
    this.disabled = false;
    this.open = false;
    this.textContent = '';
    this._value = '';
  }
  append(...children) {
    for (const child of children) {
      if (child.parentElement) child.parentElement.children.splice(child.parentElement.children.indexOf(child), 1);
      child.parentElement = this;
      this.children.push(child);
    }
  }
  replaceChildren(...children) {
    for (const child of this.children) child.parentElement = null;
    this.children = [];
    this._value = '';
    this.append(...children);
  }
  get options() { return this.children.flatMap(child => child.tagName === 'OPTION' ? [child] : child.options); }
  get value() { return this.tagName === 'SELECT' ? this.options.find(option => option.value === this._value)?.value ?? this.options[0]?.value ?? '' : this._value; }
  set value(value) { this._value = value; }
  setAttribute(name, value) { this[name] = value; }
  addEventListener(name, fn) { this.listeners.set(name, [...this.listeners.get(name) ?? [], fn]); }
  dispatch(name) { for (const fn of this.listeners.get(name) ?? []) fn({target:this}); }
}

function modes() {
  return [
    {id:'r027', name:'原版 · 动画', presentation:'animated', group:'baseline'},
    {id:'negative', name:'Negative Space · 正负空间', presentation:'static', group:'historical'},
    {id:'adaptive', name:'冷蓝流形 · 动画', presentation:'animated', group:'historical'},
    {id:'adaptive-negative', name:'曲面正负空间 · 静态', presentation:'static', group:'historical'},
    {id:'relief', name:'曲面留白 · 静态实验', presentation:'static', group:'candidate'}
  ];
}

async function page(query = '', available = modes(), question = 'text-recognition') {
  const root = new Element('main');
  const elements = new Map();
  const add = (tag, id, parent = root) => {
    const element = new Element(tag, id); elements.set(id, element); parent.append(element); return element;
  };
  add('div', 'hold-widget'); add('p', 'result'); add('button', 'retry');
  const preview = add('select', 'preview-mode');
  for (const id of ['easy', 'standard', 'enhanced']) {
    const option = new Element('option'); option.value = id; preview.append(option);
  }
  preview.value = 'easy';
  if (question === 'text-recognition') {
    const settings = add('div', 'visual-settings');
    const label = add('label', 'visual-label', settings); label.htmlFor = 'render-mode';
    add('select', 'render-mode', settings);
    add('p', 'profile-note'); add('p', 'visual-note');
  }
  const find = (id, element = root) => element.id === id ? element : element.children.map(child => find(id, child)).find(Boolean);
  const mounts = [];
  let destroyed = 0;
  const mount = (slot, options) => { mounts.push(options); return {destroy() { destroyed++; }}; };
  const location = {href:'https://test.example/play/' + question + query, search:query, reload() {}};
  const profiles = ['classic', 'easy', 'standard', 'enhanced', 'hell'].map(id => ({
    id, name:id, default_render_mode:'r027', render_modes:id === 'hell' ? available : available.filter(mode => mode.id === 'r027')
  }));
  await runInNewContext(source, {
    document:{body:{dataset:{question}}, getElementById:id => find(id) ?? null, createElement:tag => new Element(tag)},
    fetch:async () => ({ok:true, json:async () => ({demo_site:'test', text_profiles:profiles})}),
    EpoCHA:{mountTextRecognition:mount, mountHold:mount}, URL, URLSearchParams, location,
    history:{replaceState(state, title, url) { location.href = String(url); location.search = new URL(url).search; }}
  });
  assert.equal(find('result').textContent, '', 'page initialization failed');
  return {get:find, mounts, location, destroyed:() => destroyed};
}

test('R032 hell keeps r027 default, with only current candidates in primary choices and collapsed history', async () => {
  const p = await page('?level=hell');
  assert.equal(p.get('render-mode').value, 'r027');
  assert.equal(p.mounts.at(-1).renderMode, 'r027');
  const current = p.get('current-render-mode');
  assert.ok(current, 'missing primary candidate selector');
  assert.deepEqual(current.options.map(option => option.value), ['r027', 'relief']);
  assert.match(current.options.find(option => option.value === 'relief').textContent, /推荐.*实验|实验.*推荐/);
  const advanced = p.get('historical-settings');
  assert.ok(advanced && advanced.tagName === 'DETAILS', 'history must use native details');
  assert.equal(advanced.open, false);
  assert.ok(p.get('render-mode').options.some(option => option.value === 'adaptive-negative'), 'legacy selector lost mode identities');
  current.value = 'relief'; current.dispatch('change');
  assert.equal(p.mounts.at(-1).renderMode, 'relief');
  assert.equal(p.get('render-mode').value, 'relief');
  assert.equal(new URL(p.location.href).searchParams.get('render_mode'), 'relief');
  assert.match(p.get('visual-note').textContent, /实验/);
});

test('R032 historical direct links preserve modes and open advanced controls without recommending history', async () => {
  for (const mode of ['negative', 'adaptive', 'adaptive-negative']) {
    const p = await page('?level=hell&render_mode=' + mode + '&from=archive');
    assert.equal(p.get('render-mode').value, mode);
    assert.equal(p.mounts.at(-1).renderMode, mode);
    assert.ok(p.get('historical-settings')?.open, mode + ': historical link must reveal advanced selection');
    assert.equal(new URL(p.location.href).searchParams.get('from'), 'archive');
    const primary = p.get('current-render-mode');
    assert.equal(primary.value, mode);
    assert.equal(primary.options.find(option => option.value === mode).disabled, true);
    assert.doesNotMatch(primary.options.find(option => option.value === mode).textContent, /推荐/);
    p.get('render-mode').value = 'relief'; p.get('render-mode').dispatch('change');
    assert.equal(p.mounts.at(-1).renderMode, 'relief');
    assert.equal(p.get('current-render-mode').value, 'relief');
  }
});

test('R032 level changes destroy prior widget and clear all candidate parameters and advanced choices', async () => {
  const p = await page('?level=hell&render_mode=relief');
  p.get('preview-mode').value = 'standard'; p.get('preview-mode').dispatch('change');
  assert.equal(p.destroyed(), 1);
  assert.equal(p.get('visual-settings').hidden, true);
  assert.equal(p.get('render-mode').disabled, true);
  assert.equal(p.get('current-render-mode').disabled, true);
  assert.equal(new URL(p.location.href).searchParams.has('render_mode'), false);
  assert.equal(Object.hasOwn(p.mounts.at(-1), 'renderMode'), false);
  p.get('preview-mode').value = 'hell'; p.get('preview-mode').dispatch('change');
  assert.equal(p.get('render-mode').value, 'r027');
  assert.equal(p.get('historical-settings').open, false);
  assert.equal(p.get('current-render-mode').value, 'r027');
  assert.equal(p.mounts.at(-1).renderMode, 'r027');
});

test('R032 catalog policy controls candidate availability and stale links fall back to original', async () => {
  const p = await page('?level=hell&render_mode=relief', modes().filter(mode => mode.id !== 'relief'));
  assert.equal(p.mounts.at(-1).renderMode, 'r027');
  assert.deepEqual(p.get('current-render-mode').options.map(option => option.value), ['r027']);
  assert.equal(p.get('historical-settings').open, false);
  const hold = await page('', modes(), 'hold');
  assert.equal(hold.get('historical-settings'), undefined);
  assert.equal(Object.hasOwn(hold.mounts.at(-1), 'renderMode'), false);
});
