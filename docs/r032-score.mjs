import assert from 'node:assert/strict';
import {readFile, writeFile} from 'node:fs/promises';
import {join, basename} from 'node:path';
import {pathToFileURL} from 'node:url';
import {outcome, wilson} from './r030-score.mjs';
export {outcome, wilson};
assert.equal(process.platform, 'linux', 'BLOCKED: Linux evaluation required');
const groups = ['A', 'B', 'C', 'D'];
const modes = ['r027', 'adaptive-negative', 'relief', 'clear'];
const valid = text => typeof text === 'string' && /^[A-Za-z0-9]{6}$/.test(text);
export function selectReading(readings, strategy) {
  assert.ok(['first', 'vote-all'].includes(strategy));
  const used = strategy === 'first' ? readings.slice(0, 1) : readings;
  const votes = new Map();
  for (const r of used) if (!r.failed && valid(r.text)) votes.set(r.text, (votes.get(r.text) ?? 0) + 1);
  // Map insertion order is the earliest public-frame tie breaker.
  let selected = used[0] ?? {text: '', failed: true}, count = 0;
  if (strategy === 'vote-all') for (const [text, n] of votes) if (n > count) {selected = {text, failed: false}; count = n;}
  const sum = key => used.some(r => Number.isFinite(r[key])) ? used.reduce((s, r) => s + (Number.isFinite(r[key]) ? r[key] : 0), 0) : null;
  return {...selected, wall_ms: sum('wall_ms'), cpu_ms: sum('cpu_ms'), frame_calls: used.length,
    frame_failures: used.filter(r => r.failed).length,
    frame_malformed: used.filter(r => !r.failed && !valid(r.text)).length};
}
const percentile = (a, p) => a.length ? [...a].sort((a, b) => a - b)[Math.ceil(a.length * p) - 1] : null;
function metric() {return {n: 0, exact: 0, character_matches: 0, case_errors: 0, edit_errors: 0, generation_failures: 0, tool_failures: 0, malformed: 0, frame_calls: 0, frame_failures: 0, frame_malformed: 0, partial_tool_failures: 0, wall: [], cpu: []};}
function finish(g) {
  const {wall, cpu, ...rest} = g;
  return {...rest, exact_rate: g.exact / g.n, exact_95ci: wilson(g.exact, g.n), character_error_rate: g.edit_errors / (6 * g.n),
    wall_total_ms: wall.length ? wall.reduce((a, b) => a + b, 0) : null, wall_p95_ms: percentile(wall, .95),
    cpu_total_ms: cpu.length ? cpu.reduce((a, b) => a + b, 0) : null, cpu_p95_ms: percentile(cpu, .95)};
}
export function discordance(left, right) {
  assert.equal(left.length, right.length); assert.ok(left.length > 0, 'empty paired comparison');
  let both = 0, leftOnly = 0, rightOnly = 0, neither = 0;
  for (let i = 0; i < left.length; i++) {
    assert.ok([0, 1].includes(left[i]) && [0, 1].includes(right[i]));
    if (left[i] && right[i]) both++; else if (left[i]) leftOnly++; else if (right[i]) rightOnly++; else neither++;
  }
  const n = leftOnly + rightOnly, smaller = Math.min(leftOnly, rightOnly);
  let term = 2 ** -n, tail = term;
  for (let k = 1; k <= smaller; k++) {term *= (n - k + 1) / k; tail += term;}
  return {n: left.length, both_pass: both, left_only: leftOnly, right_only: rightOnly, neither_pass: neither,
    discordant: n, left_minus_right_rate: (leftOnly - rightOnly) / left.length, mcnemar_exact_two_sided_p: n ? Math.min(1, 2 * tail) : 1};
}
export function validateManifest(manifest, expectedPairs) {
  assert.ok(Number.isInteger(expectedPairs) && expectedPairs > 0 && expectedPairs <= 100);
  assert.equal(manifest.length, expectedPairs * 4, 'all scheduled generation rows required');
  const pairs = new Map(), ids = new Set(), images = new Set();
  for (const r of manifest) {
    assert.ok(typeof r.id === 'string' && !ids.has(r.id), 'duplicate/missing record id'); ids.add(r.id);
    const gi = groups.indexOf(r.group); assert.ok(gi >= 0); assert.equal(r.mode, modes[gi]);
    assert.ok(['ok', 'generation-failed'].includes(r.status));
    assert.ok(Number.isFinite(r.duration_ms) && r.duration_ms >= 0, 'generation timing required for failures too');
    assert.ok(typeof r.pair_id === 'string' && r.pair_id.length > 0);
    const pair = pairs.get(r.pair_id) ?? new Map(); assert.ok(!pair.has(r.group), 'duplicate paired group'); pair.set(r.group, r); pairs.set(r.pair_id, pair);
    assert.ok(Array.isArray(r.frames)); assert.ok(Array.isArray(r.frame_sha256)); assert.equal(r.frames.length, r.frame_sha256.length);
    assert.equal(r.frames.length, r.status === 'ok' ? (r.group === 'A' ? 12 : 1) : 0, 'incomplete public atlas');
    for (let i = 0; i < r.frames.length; i++) {
      assert.match(r.frames[i], /^samples\/[a-zA-Z0-9-]+\.png$/); assert.ok(!images.has(r.frames[i]), 'duplicate frame'); images.add(r.frames[i]);
      assert.match(r.frame_sha256[i], /^[a-f0-9]{64}$/);
    }
    if (r.status === 'ok') {assert.equal(r.image, r.frames[0]); assert.equal(r.sha256, r.frame_sha256[0]);}
  }
  assert.equal(pairs.size, expectedPairs); for (const pair of pairs.values()) assert.equal(pair.size, 4);
  return pairs;
}
export function buildReport({manifest, truth, fixed, ocr, expectedPairs}) {
  const pairs = validateManifest(manifest, expectedPairs), answers = new Map();
  assert.equal(truth.length, manifest.length);
  for (const r of truth) {assert.ok(!answers.has(r.id) && valid(r.answer), 'invalid/duplicate private truth'); answers.set(r.id, r.answer);}
  for (const pair of pairs.values()) {
    const values = [...pair.values()].map(r => answers.get(r.id)); assert.ok(values.every(valid)); assert.equal(new Set(values).size, 1, 'answers must be shared across all four groups');
  }
  const frames = new Set(manifest.flatMap(r => r.frames));
  const predictions = new Map();
  for (const p of fixed.predictions) {assert.ok(frames.has(p.image), 'unexpected fixed-model image'); assert.ok(!predictions.has(p.image), 'duplicate fixed-model prediction'); predictions.set(p.image, p);}
  const allowedCalls = new Set([...frames].flatMap(p => [basename(p) + '/psm7', basename(p) + '/psm13']));
  for (const key of ocr.keys()) assert.ok(allowedCalls.has(key), 'unexpected OCR call: ' + key);
  const configurations = {};
  for (const engine of ['fixed-template', 'psm7', 'psm13']) for (const strategy of ['first', 'vote-all']) {
    const byGroup = Object.fromEntries(groups.map(g => [g, metric()])), successes = new Map();
    for (const r of manifest) {
      const generationFailed = r.status !== 'ok';
      const readings = r.frames.map(image => {
        const p = engine === 'fixed-template' ? predictions.get(image) : ocr.get(basename(image) + '/' + engine);
        return {text: p?.text ?? '', failed: !p || !!p.error || !!p.failed, wall_ms: p?.wall_ms, cpu_ms: p?.cpu_ms};
      });
      const selected = selectReading(readings, strategy), o = outcome(answers.get(r.id), selected.text, generationFailed || selected.failed), g = byGroup[r.group];
      g.n++; g.exact += o.exact; g.character_matches += o.matches; g.case_errors += o.cases; g.edit_errors += o.edits;
      g.generation_failures += Number(generationFailed); g.tool_failures += Number(!generationFailed && o.failed); g.malformed += o.malformed;
      for (const key of ['frame_calls', 'frame_failures', 'frame_malformed']) g[key] += selected[key];
      g.partial_tool_failures += Number(!generationFailed && !selected.failed && selected.frame_failures > 0);
      if (Number.isFinite(selected.wall_ms)) g.wall.push(selected.wall_ms); if (Number.isFinite(selected.cpu_ms)) g.cpu.push(selected.cpu_ms);
      successes.set(r.id, o.exact);
    }
    const paired = {};
    for (let a = 0; a < 4; a++) for (let b = a + 1; b < 4; b++) paired[groups[a] + '-' + groups[b]] = discordance(
      [...pairs.values()].map(p => successes.get(p.get(groups[a]).id)), [...pairs.values()].map(p => successes.get(p.get(groups[b]).id)));
    configurations[engine + '-' + strategy] = {groups: Object.fromEntries(groups.map(g => [g, finish(byGroup[g])])), paired};
  }
  const generation = {};
  for (const group of groups) {
    const rows = manifest.filter(r => r.group === group), values = rows.map(r => r.duration_ms);
    generation[group] = {n: rows.length, successes: rows.filter(r => r.status === 'ok').length, failures: rows.filter(r => r.status !== 'ok').length,
      total_ms: values.reduce((a, b) => a + b, 0), p95_ms: percentile(values, .95), max_ms: Math.max(...values),
      render_p95_ms: percentile(rows.map(r => r.render_ms).filter(Number.isFinite), .95), encode_p95_ms: percentile(rows.map(r => r.encode_ms).filter(Number.isFinite), .95),
      attempts: rows.reduce((a, r) => a + (r.attempts ?? 0), 0), attempts_scope: [...new Set(rows.map(r => r.attempt_scope ?? 'not supplied'))], max_png_bytes: Math.max(0, ...rows.map(r => r.png_bytes ?? 0))};
  }
  return {status: 'MEASURED_LIMITED_BASELINES', protocol: 'r032-paired-hell-v1', pairs: expectedPairs, records: manifest.length,
    frames_if_all_generated: expectedPairs * 15, frames_generated: frames.size, fixed_model_predictions: predictions.size,
    ocr_calls_expected_for_generated_frames: frames.size * 2, ocr_calls_observed: ocr.size, generation, configurations,
    clear_controls: Object.fromEntries(Object.entries(configurations).map(([key, value]) => [key, value.groups.D])),
    human: 'NOT_RUN', modern_models: 'NOT_RUN', accessibility: 'NOT_RUN', security: 'No production security or human legibility certification.',
    limitations: ['Shared answers and seed inputs; renderer random trajectories differ.', 'No cross-engine oracle or truth-guided frame selection.', 'Generation failures remain in all scheduled denominators; missing predictions are tool failures.', 'Wall timings are measured; OCR CPU data is only available at container aggregate level, never invented per call.']};
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [root, ocrPath, predictionsPath] = process.argv.slice(2);
  assert.ok(root && ocrPath && predictionsPath, 'dataset, OCR directory and fixed-model predictions required');
  const manifest = JSON.parse(await readFile(join(root, 'public/manifest.json'), 'utf8'));
  const generation = JSON.parse(await readFile(join(root, 'public/generation.json'), 'utf8'));
  assert.ok(['development', 'holdout'].includes(generation.split));
  const [preparedFrames, currentFrames] = [JSON.parse(await readFile(join(root, 'public/frame-manifest.json'), 'utf8')), manifest.flatMap(r => r.frames.map((image, i) => ({id: r.id + '-' + String(i).padStart(2, '0'), image, sha256: r.frame_sha256[i]})))];
  assert.deepEqual(preparedFrames, currentFrames, 'frozen per-frame manifest changed');
  const truth = JSON.parse(await readFile(join(root, 'private/ground-truth.json'), 'utf8'));
  const fixed = JSON.parse(await readFile(predictionsPath, 'utf8')); assert.equal(fixed.engine, 'fixed-template-v2');
  const ocr = new Map(), calls = await readFile(join(ocrPath, 'calls.tsv'), 'utf8');
  for (const line of calls.split('\n').filter(Boolean)) {
    const cols = line.split('\t'); assert.equal(cols.length, 4);
    const [name, psm, rc, ns] = cols; assert.ok(['7', '13'].includes(psm)); assert.match(rc, /^\d+$/); assert.match(ns, /^\d+$/);
    const key = name + '/psm' + psm; assert.equal(basename(name), name); assert.ok(!ocr.has(key), 'duplicate OCR call');
    let text = '', missing = false;
    try {text = (await readFile(join(ocrPath, name + '.psm' + psm + '.txt'), 'utf8')).replace(/[\r\n]+$/, '');} catch (e) {if (e.code !== 'ENOENT') throw e; missing = true;}
    ocr.set(key, {text, failed: +rc !== 0 || missing, wall_ms: +ns / 1e6});
  }
  const report = buildReport({manifest, truth, fixed, ocr, expectedPairs: generation.split === 'holdout' ? 100 : 24});
  report.split = generation.split; report.identity = generation.identity;
  report.ocr_fingerprint = await readFile(join(ocrPath, 'tool-fingerprint.txt'), 'utf8');
  await writeFile(join(root, 'public/ocr-summary.json'), JSON.stringify(report, null, 2) + '\n', {flag: 'wx', mode: 0o600});
  console.log(JSON.stringify(report, null, 2));
}
