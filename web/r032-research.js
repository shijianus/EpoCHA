(() => {
  'use strict';
  const $ = id => document.getElementById(id), node = (tag, text, cls) => {const n = document.createElement(tag); if (text !== undefined) n.textContent = text; if (cls) n.className = cls; return n;};
  const titles = {A: 'A · Original R027', B: 'B · Adaptive-negative R030.2', C: 'C · Relief R032.1', D: 'D · Clear control'};
  const images = []; let timer = null;
  function frame() {const f = Number($('frame').value); $('frame-value').value = `${f + 1} / 12`; for (const {image, frames} of images) image.src = frames[f % frames.length];}
  function stop() {if (timer !== null) clearInterval(timer); timer = null; $('play').textContent = 'Play 12 frames'; $('play').setAttribute('aria-pressed', 'false');}
  $('width').addEventListener('change', () => document.documentElement.style.setProperty('--image-width', $('width').value + 'px'));
  $('clear').addEventListener('change', () => {for (const card of document.querySelectorAll('[data-clear]')) card.classList.toggle('control-hidden', !$('clear').checked);});
  $('frame').addEventListener('input', frame);
  $('play').addEventListener('click', () => {if (timer !== null) return stop(); $('play').textContent = 'Pause frames'; $('play').setAttribute('aria-pressed', 'true'); timer = setInterval(() => {$('frame').value = String((Number($('frame').value) + 1) % 12); frame();}, 160);});
  window.addEventListener('pagehide', stop);
  document.addEventListener('visibilitychange', () => {if (document.hidden) stop();});
  async function load(path) {const r = await fetch(path, {cache: 'no-store'}); if (!r.ok) throw new Error(`Public resource ${path}: HTTP ${r.status}`); return r.json();}
  async function render() {
    const [manifest, generation] = await Promise.all([load('manifest.json'), load('generation.json')]);
    const pairs = new Map();
    for (const r of manifest) {if (!pairs.has(r.pair_id)) pairs.set(r.pair_id, []); pairs.get(r.pair_id).push(r);}
    $('status').textContent = `${generation.split === 'holdout' ? 'Frozen holdout' : 'Development split'} · ${pairs.size} scheduled pairs · ${manifest.length} rows · ${manifest.filter(r => r.status !== 'ok').length} generation failures retained.`;
    $('sheets').hidden = generation.split !== 'development';
    let i = 0;
    for (const rows of pairs.values()) {
      const section = node('section', undefined, 'pair'); section.append(node('h3', `Pair ${++i}`)); const cards = node('div', undefined, 'cards'); section.append(cards);
      for (const r of rows.sort((a, b) => a.group.localeCompare(b.group))) {
        const card = node('figure', undefined, 'card'); if (r.group === 'D') {card.dataset.clear = ''; card.classList.add('control-hidden');}
        card.append(node('figcaption', titles[r.group] ?? r.mode));
        if (r.status === 'ok' && r.frames.length && r.frames.every(p => /^samples\/[a-f0-9-]+\.png$/.test(p))) {
          const im = node('img'); im.width = 264; im.height = 96; im.alt = `${titles[r.group]} visual sample, pair ${i}`; im.loading = 'lazy'; im.src = r.frames[0]; card.append(im); images.push({image: im, frames: r.frames});
        } else card.append(node('p', 'Generation failed · retained in denominator', 'failure'));
        card.append(node('p', `${Number(r.duration_ms).toFixed(1)} ms generation · ${r.attempts} ${['A', 'D'].includes(r.group) ? 'direct call(s)' : 'layout attempt(s)'}`, 'small')); cards.append(card);
      }
      $('pairs').append(section);
    }
    try {
      const report = await load('ocr-summary.json'); $('machine-status').textContent = 'Measured limited baselines · exact case-sensitive strings. Each configuration is reported separately. Human, accessibility and modern-model results remain NOT_RUN.';
      const scroll = node('div', undefined, 'scroll'), table = node('table'), head = node('thead'), tr = node('tr');
      for (const title of ['Configuration', 'Group', 'Exact / scheduled', 'Wilson 95%', 'CER', 'Generation failures', 'Tool failures', 'Malformed']) tr.append(node('th', title)); head.append(tr); table.append(head); const body = node('tbody');
      for (const [name, config] of Object.entries(report.configurations)) for (const [group, g] of Object.entries(config.groups)) {
        const row = node('tr'), pct = value => `${(value * 100).toFixed(1)}%`;
        for (const value of [name, group, `${g.exact} / ${g.n}`, g.exact_95ci.map(pct).join(' – '), pct(g.character_error_rate), g.generation_failures, g.tool_failures, g.malformed]) row.append(node('td', String(value))); body.append(row);
      }
      table.append(body); scroll.append(table); $('machine').append(scroll);
    } catch { $('machine-status').textContent = 'NOT_RUN · machine summary is not available for this dataset.'; }
  }
  render().catch(error => {$('status').textContent = 'Public dataset could not be loaded. ' + error.message; stop();});
})();
