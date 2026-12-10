import test from 'node:test';
import assert from 'node:assert/strict';
import {outcome, wilson, selectReading, discordance, buildReport, validateManifest} from './r032-score.mjs';
const hash = 'a'.repeat(64);
function fixture(n = 2) {
  const manifest = [], truth = [], predictions = [], ocr = new Map();
  for (let p = 0; p < n; p++) for (const [i, group] of ['A', 'B', 'C', 'D'].entries()) {
    const id = group + p, frames = Array.from({length: group === 'A' ? 12 : 1}, (_, f) => `samples/${id}-${f}.png`);
    manifest.push({id, pair_id: 'pair' + p, group, mode: ['r027', 'adaptive-negative', 'relief', 'clear'][i], status: 'ok', frames, frame_sha256: frames.map(() => hash), image: frames[0], sha256: hash, duration_ms: 1 + p, render_ms: .5, encode_ms: .5, attempts: 1});
    truth.push({id, answer: 'Ab0cZ1'});
    for (const image of frames) {predictions.push({image, text: 'Ab0cZ1', wall_ms: .5, cpu_ms: .4}); for (const psm of [7, 13]) ocr.set(image.slice(8) + '/psm' + psm, {text: 'Ab0cZ1', wall_ms: 1});}
  }
  return {manifest, truth, fixed: {predictions}, ocr, expectedPairs: n};
}
test('case-sensitive reuse, malformed output, failed tool and zero-hit interval', () => {
  assert.equal(outcome('Ab0cZ1', 'ab0cZ1').cases, 1);
  assert.equal(outcome('Ab0cZ1', 'Ab0 cZ1').malformed, 1);
  assert.equal(outcome('Ab0cZ1', 'Ab0cZ1', true).exact, 0);
  assert.equal(outcome('Ab0cZ1', '', true).edits, 6);
  assert.ok(wilson(0, 100)[1] > 0);
});
test('whole-string voting is frame ordered, truth independent and counts partial failures', () => {
  const rows = [{text: 'wrong', failed: false, wall_ms: 1}, {text: 'Zz9Aa0', failed: false, wall_ms: 2}, {text: 'Ab0cZ1', failed: false, wall_ms: 3}, {text: '', failed: true, wall_ms: 4}];
  const vote = selectReading(rows, 'vote-all');
  assert.equal(vote.text, 'Zz9Aa0'); assert.equal(vote.frame_failures, 1); assert.equal(vote.frame_malformed, 1); assert.equal(vote.wall_ms, 10);
  assert.equal(selectReading([...rows, rows[2]], 'vote-all').text, 'Ab0cZ1');
  assert.equal(selectReading(rows, 'first').text, 'wrong');
  assert.equal(selectReading([{text: '', failed: true}, {text: 'bad', failed: false}], 'vote-all').failed, true);
  assert.equal(selectReading([], 'vote-all').failed, true);
});
test('paired discordance retains every pair and exact symmetric binomial test', () => {
  const d = discordance([1, 1, 0, 0], [1, 0, 1, 0]);
  assert.deepEqual([d.both_pass, d.left_only, d.right_only, d.neither_pass], [1, 1, 1, 1]); assert.equal(d.mcnemar_exact_two_sided_p, 1);
  assert.equal(discordance([1, 1, 1, 1], [0, 0, 0, 0]).mcnemar_exact_two_sided_p, .125);
  assert.throws(() => discordance([], []));
});
test('fixed model consumes all 12 frames, majority tie uses earliest and clear controls remain separate', () => {
  const f = fixture();
  for (const p of f.fixed.predictions) if (p.image.startsWith('samples/A0-')) p.text = /-(0|1|2|3|4|5)\.png$/.test(p.image) ? 'Zz9Aa0' : 'Ab0cZ1';
  const r = buildReport(f);
  assert.equal(r.records, 8); assert.equal(r.frames_generated, 30); assert.equal(r.ocr_calls_observed, 60);
  assert.equal(r.configurations['fixed-template-vote-all'].groups.A.exact, 1);
  assert.equal(r.configurations['fixed-template-vote-all'].groups.A.frame_calls, 24);
  assert.equal(r.configurations['fixed-template-vote-all'].paired['A-D'].right_only, 1);
  assert.equal(r.clear_controls['psm7-vote-all'].exact, 2);
});
test('generation failures and missing frames/predictions never reduce scheduled denominators', () => {
  const f = fixture(), row = f.manifest.find(r => r.id === 'C0');
  const removed = row.frames[0]; Object.assign(row, {status: 'generation-failed', frames: [], frame_sha256: []}); delete row.image; delete row.sha256;
  f.fixed.predictions = f.fixed.predictions.filter(p => p.image !== removed && p.image !== 'samples/B0-0.png');
  for (const psm of [7, 13]) {f.ocr.delete('C0-0.png/psm' + psm); f.ocr.delete('D0-0.png/psm' + psm);}
  f.fixed.predictions.find(p => p.image === 'samples/A0-0.png').error = 'failed';
  const r = buildReport(f), c = r.configurations['fixed-template-vote-all'];
  assert.equal(c.groups.C.n, 2); assert.equal(c.groups.C.generation_failures, 1); assert.equal(c.groups.C.tool_failures, 0); assert.equal(c.groups.C.character_error_rate, .5);
  assert.equal(c.groups.B.n, 2); assert.equal(c.groups.B.tool_failures, 1);
  assert.equal(c.groups.A.partial_tool_failures, 1); assert.equal(c.groups.A.frame_failures, 1); assert.equal(c.groups.A.exact, 2);
  assert.equal(r.configurations['psm13-vote-all'].groups.D.tool_failures, 1);
  assert.equal(c.paired['A-C'].n, 2); assert.equal(r.generation.C.failures, 1);
});
test('empty, unpaired, mismatched truth and stale extra calls fail loudly', () => {
  assert.throws(() => validateManifest([], 2));
  const missing = fixture(); missing.manifest.pop(); assert.throws(() => buildReport(missing));
  const truth = fixture(); truth.truth[0].answer = 'Zz9Aa0'; assert.throws(() => buildReport(truth));
  const stale = fixture(); stale.ocr.set('old.png/psm7', {text: 'Ab0cZ1'}); assert.throws(() => buildReport(stale));
  const duplicate = fixture(); duplicate.fixed.predictions.push(duplicate.fixed.predictions[0]); assert.throws(() => buildReport(duplicate));
  const incomplete = fixture(); incomplete.manifest[0].frames.pop(); incomplete.manifest[0].frame_sha256.pop(); assert.throws(() => buildReport(incomplete));
});
