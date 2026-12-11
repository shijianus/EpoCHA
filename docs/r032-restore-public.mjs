import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {appendFile, lstat, mkdir, readFile, readdir, realpath, statfs, writeFile} from 'node:fs/promises';
import {hostname, release} from 'node:os';
import {dirname, isAbsolute, join, relative, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import {setTimeout as delay} from 'node:timers/promises';

assert.equal(process.platform, 'linux', 'BLOCKED: restoration requires Linux');
const [baseArg, rootArg, evidenceArg, anchorsArg] = process.argv.slice(2);
assert.ok([baseArg, rootArg, evidenceArg, anchorsArg].every(Boolean), 'usage: node r032-restore-public.mjs HTTPS_ORIGIN NEW_RESEARCH_DIR NEW_EVIDENCE_DIR ANCHORS_DIR');
const base = new URL(baseArg), root = resolve(rootArg), evidence = resolve(evidenceArg), anchors = resolve(anchorsArg);
assert.equal(base.protocol, 'https:');
assert.equal(base.href, base.origin + '/');
assert.ok(!base.username && !base.password);
for (const path of [rootArg, evidenceArg, anchorsArg]) assert.ok(isAbsolute(path), 'absolute paths required');
const inside = (parent, path) => path === parent || path.startsWith(parent + '/');
for (const path of [resolve(process.cwd()), dirname(fileURLToPath(import.meta.url)), anchors, evidence]) assert.ok(!inside(root, path), 'scripts, working directory, anchors and evidence must be outside downloads');
assert.ok(!inside(evidence, root), 'evidence and downloads must be separate');
const sha = bytes => createHash('sha256').update(bytes).digest('hex');
const png = /^(samples|blind-images)\/[a-f0-9-]+\.png$|^sheets\/[a-z0-9-]+\.png$/;
const files = new Set(['index.html', 'blind.html', 'research.js', 'blind.js', 'style.css', 'manifest.json', 'blind-manifest.json', 'machine-summary.json', 'ocr-summary.json', 'generation.json']);
function destination(path) {
  if (path === '/research') return 'index.html';
  if (path === '/research/blind') return 'blind.html';
  if (path === '/research/r032/') return 'r032/index.html';
  assert.ok(path.startsWith('/research/'), 'outside public research: ' + path);
  const name = path.slice('/research/'.length), scoped = name.startsWith('r032/'), leaf = scoped ? name.slice(5) : name;
  assert.ok(files.has(leaf) || png.test(leaf) || (scoped && ['evaluation-plan.json', 'frame-manifest.json'].includes(leaf)), 'not in research handler public whitelist: ' + path);
  return name;
}
const tasks = new Map(), expected = new Map(), receipt = [], failures = [], exclusions = [];
let logQueue = Promise.resolve(), nextRequest = 0, transferred = 0, attempts = 0;
const log = (name, value) => (logQueue = logQueue.then(() => appendFile(join(evidence, name), JSON.stringify(value) + '\n', {mode: 0o600})));
function add(path, source, hash, bytes) {
  const name = destination(path);
  let task = tasks.get(path);
  if (!task) {task = {path, file: name, sources: [], hashes: []}; tasks.set(path, task);}
  if (!task.sources.includes(source)) task.sources.push(source);
  if (hash !== undefined) {
    assert.match(hash, /^[a-f0-9]{64}$/);
    assert.ok(!task.hashes.length || task.hashes[0] === hash, 'conflicting hashes: ' + path);
    if (!task.hashes.includes(hash)) task.hashes.push(hash);
  }
  if (bytes !== undefined) {assert.ok(Number.isSafeInteger(bytes) && bytes > 0); assert.ok(task.bytes === undefined || task.bytes === bytes); task.bytes = bytes;}
  return task;
}
async function anchor(name) {
  const bytes = await readFile(join(anchors, name));
  assert.ok(bytes.length > 0 && bytes.length < 2 ** 20, 'empty/oversized anchor: ' + name);
  await log('anchors.jsonl', {file: name, bytes: bytes.length, sha256: sha(bytes)});
  return bytes;
}
async function fetchOne(task) {
  if (task.done) return;
  let error;
  for (let attempt = 1; attempt <= 4; attempt++) {
    const wait = Math.max(0, nextRequest - Date.now()); nextRequest = Math.max(nextRequest, Date.now()) + 40;
    await delay(wait);
    attempts++;
    try {
      const response = await fetch(base.origin + task.path, {redirect: 'error', signal: AbortSignal.timeout(30000), headers: {'Accept-Encoding': 'identity'}});
      if (response.status !== 200) {await response.body?.cancel(); throw Error('HTTP ' + response.status);}
      const mime = (response.headers.get('content-type') || '').split(';')[0];
      const suffix = task.file.split('.').at(-1), types = {png: ['image/png'], json: ['application/json'], html: ['text/html'], css: ['text/css'], js: ['text/javascript', 'application/javascript']};
      assert.ok(types[suffix]?.includes(mime), 'unexpected MIME ' + mime);
      const declared = Number(response.headers.get('content-length') || 0); assert.ok(declared <= 8 * 2 ** 20, 'oversized response');
      const chunks = []; let length = 0;
      for await (const chunk of response.body) {length += chunk.length; assert.ok(length <= 8 * 2 ** 20, 'response exceeds public size cap'); chunks.push(chunk);}
      const bytes = Buffer.concat(chunks); assert.ok(bytes.length > 0, 'empty response');
      const hash = sha(bytes);
      if (task.hashes.length) assert.equal(hash, task.hashes[0], 'original SHA-256 mismatch');
      if (task.bytes !== undefined) assert.equal(bytes.length, task.bytes, 'original size mismatch');
      if (suffix === 'png') {assert.equal(bytes.subarray(0, 8).toString('hex'), '89504e470d0a1a0a'); if (/^(r032\/)?(samples|blind-images)\//.test(task.file)) {assert.equal(bytes.readUInt32BE(16), 264); assert.equal(bytes.readUInt32BE(20), 96);}}
      if (suffix === 'json') JSON.parse(bytes.toString('utf8'));
      await mkdir(dirname(join(root, task.file)), {recursive: true, mode: 0o700});
      await writeFile(join(root, task.file), bytes, {flag: 'wx', mode: 0o600});
      const record = {path: task.path, file: task.file, bytes: bytes.length, sha256: hash, expected_sha256: task.hashes[0] ?? null, sources: task.sources, attempts: attempt};
      await log('files.jsonl', record); receipt.push(record); transferred += bytes.length; task.done = true;
      if (receipt.length % 100 === 0) console.log(`RESTORED ${receipt.length} files / ${transferred} bytes`);
      return;
    } catch (cause) {
      error = cause.message;
      await log('attempts.jsonl', {path: task.path, attempt, error});
      // A local exclusive-create failure must never be retried as an overwrite.
      if (['EEXIST', 'EACCES', 'ENOSPC', 'EROFS', 'ERR_ASSERTION'].includes(cause.code) || /mismatch|MIME|oversized|exceeds|empty response/.test(error)) break;
      if (attempt < 4) await delay(500 * 2 ** (attempt - 1));
    }
  }
  const failure = {path: task.path, error}; failures.push(failure); await log('failures.jsonl', failure);
}
async function batch() {
  const pending = [...tasks.values()].filter(task => !task.done); let i = 0;
  await Promise.all(Array.from({length: Math.min(8, pending.length)}, async () => {while (i < pending.length) await fetchOne(pending[i++]);}));
  assert.equal(failures.length, 0, 'required public assets failed; inspect failures.jsonl');
}
async function json(name) {return JSON.parse(await readFile(join(root, name), 'utf8'));}
const started = new Date().toISOString(); let fatal = null;
await mkdir(evidence, {mode: 0o700});
try {
  const disk = await statfs(dirname(root));
  assert.ok(disk.bavail * disk.bsize >= 32 * 2 ** 20, 'BLOCKED: less than 32 MiB free');
  await mkdir(root, {mode: 0o700});
  assert.equal((await readdir(root)).length, 0);
  assert.equal(await realpath(root), root, 'download directory cannot contain symlink ancestors');
  const probes = JSON.parse(await anchor('research-probes.json'));
  const old = JSON.parse(await anchor('r030-http-result.json'));
  for (const [name, value] of [['research-probes.json', probes], ['r030-http-result.json', old]]) {
    assert.ok(Array.isArray(value.records) && value.records.length, 'empty evidence records');
    for (const r of value.records.filter(r => r.path.startsWith('/research'))) add(r.path, 'committed:' + name, r.sha256, r.bytes);
  }
  const visualLines = (await anchor('public-visuals.tsv')).toString('utf8').trim().split(/\r?\n/);
  assert.ok(visualLines.length);
  for (const line of visualLines) {const [path, hash] = line.split('\t'); add(path, 'committed:public-visuals.tsv', hash);}
  const development = JSON.parse(await anchor('development-24-index.json')); assert.equal(development.length, 24);
  for (const r of development) add(r.public, 'committed:development-24-index.json', r.sha256);
  for (const path of ['/research', '/research/blind', '/research/research.js', '/research/blind.js', '/research/style.css', '/research/manifest.json', '/research/blind-manifest.json', '/research/generation.json', '/research/ocr-summary.json', '/research/machine-summary.json', '/research/r032/', '/research/r032/research.js', '/research/r032/style.css', '/research/r032/manifest.json', '/research/r032/frame-manifest.json', '/research/r032/generation.json', '/research/r032/ocr-summary.json', '/research/r032/evaluation-plan.json', '/research/r032/sheets/relief-gallery-24.png']) add(path, 'repository UI/delivery links');
  await batch();
  for (const [page, path] of [['index.html', '/research'], ['blind.html', '/research/blind'], ['r032/index.html', '/research/r032/']]) {
    const html = await readFile(join(root, page), 'utf8');
    for (const match of html.matchAll(/(?:src|href)="([^"#]+)"/g)) {
      const url = new URL(match[1], base.origin + path);
      if (url.origin !== base.origin || !url.pathname.startsWith('/research')) continue;
      // Navigational links are already covered; no downloaded script is executed.
      if (['/research', '/research/blind'].includes(url.pathname)) continue;
      assert.equal(url.search, ''); assert.equal(url.hash, ''); add(url.pathname, 'public UI:' + path);
    }
  }
  for (const name of ['', 'r032/']) {
    const rows = await json(name + 'manifest.json'); assert.ok(Array.isArray(rows) && rows.length, 'empty public manifest');
    for (const row of rows) {
      if (row.status && row.status !== 'ok') {assert.ok(!row.frames?.length && !row.image, 'failed generation advertises images'); continue;}
      assert.ok(Array.isArray(row.frames) && row.frames.length, 'missing advertised frames');
      assert.ok(row.frames.includes(row.image), 'primary image absent from frames');
      assert.match(row.image, /^samples\/[a-f0-9-]+\.png$/);
      add('/research/' + name + row.image, name + 'manifest:image', row.sha256);
      if (row.frame_sha256) assert.equal(row.frame_sha256.length, row.frames.length);
      for (const [i, frame] of row.frames.entries()) {assert.match(frame, /^samples\/[a-f0-9-]+\.png$/); add('/research/' + name + frame, name + 'manifest:frames', row.frame_sha256?.[i]);}
      // The existing server whitelist excludes atlases even when an offline manifest names one.
      if (row.atlas) {assert.match(row.atlas, /^atlases\/[a-f0-9-]+\.png$/); exclusions.push({path: '/research/' + name + row.atlas, reason: 'not in existing public research handler whitelist; not fetched'});}
    }
    expected.set(name || 'earlier', {rows: rows.length, frames: new Set(rows.flatMap(r => r.frames ?? [])).size});
  }
  const rows = await json('r032/manifest.json'), frames = await json('r032/frame-manifest.json');
  assert.deepEqual(frames, rows.flatMap(r => r.frames.map((image, i) => ({id: r.id + '-' + String(i).padStart(2, '0'), image, sha256: r.frame_sha256[i]}))));
  const blind = await json('blind-manifest.json'); assert.ok(Array.isArray(blind.sessions) && blind.sessions.length);
  const blindImages = new Set();
  for (const session of blind.sessions) {assert.ok(Array.isArray(session) && session.length); for (const r of session) {assert.match(r.image, /^blind-images\/[a-f0-9-]+\.png$/); add('/research/' + r.image, 'blind-manifest:sessions'); blindImages.add(r.image);}}
  expected.set('blind', {sessions: blind.sessions.length, trials: blind.sessions.reduce((n, s) => n + s.length, 0), unique_images: blindImages.size});
  assert.ok(tasks.size < 10000, 'public manifest unexpectedly large');
  await batch();
  assert.equal(receipt.length, tasks.size, 'not all advertised public assets restored');
  for (const r of receipt) {
    const task = tasks.get(r.path), local = join(root, r.file), st = await lstat(local);
    assert.ok(st.isFile() && !st.isSymbolicLink()); assert.equal(st.size, r.bytes);
    assert.equal(sha(await readFile(local)), r.sha256, 'on-disk checksum mismatch');
    if (task.hashes.length) assert.equal(r.sha256, task.hashes[0]);
    r.expected_sha256 = task.hashes[0] ?? null; r.sources = task.sources;
  }
  const names = [];
  async function walk(path) {for (const entry of await readdir(path, {withFileTypes: true})) {const full = join(path, entry.name); assert.ok(!entry.isSymbolicLink()); if (entry.isDirectory()) await walk(full); else {assert.ok(entry.isFile()); names.push(relative(root, full));}}}
  await walk(root); assert.deepEqual(names.sort(), receipt.map(r => r.file).sort(), 'unexpected/missing restored files');
  await writeFile(join(evidence, 'SHA256SUMS'), receipt.slice().sort((a, b) => a.file.localeCompare(b.file)).map(r => `${r.sha256}  ${r.file}\n`).join(''), {flag: 'wx', mode: 0o600});
} catch (cause) {fatal = cause.message; console.error('RESTORE FAILED:', fatal);}
await logQueue;
const groups = {};
for (const r of receipt) {const key = r.file.startsWith('r032/') ? 'r032' : r.file.startsWith('blind-images/') ? 'blind-images' : 'earlier'; const g = groups[key] ??= {files: 0, bytes: 0}; g.files++; g.bytes += r.bytes;}
const summary = {status: fatal ? 'FAIL' : 'PASS', started, finished: new Date().toISOString(), exit_code: fatal ? 1 : 0, host: hostname(), platform: process.platform, os_release: release(), arch: process.arch, node: process.version, argv: process.argv, cwd: process.cwd(), base: base.origin, root, evidence, planned_files: tasks.size, restored_files: receipt.length, restored_bytes: transferred, request_attempts: attempts, files_with_original_or_manifest_hash: receipt.filter(r => r.expected_sha256).length, groups, expected: Object.fromEntries(expected), failures, fatal, nonpublic_atlas_references_not_fetched: exclusions.length, evaluation: 'NOT_RUN; existing public bytes only; no generation, scoring, truth or private/config requests'};
await writeFile(join(evidence, 'summary.json'), JSON.stringify(summary, null, 2) + '\n', {flag: 'wx', mode: 0o600});
await writeFile(join(evidence, 'files-final.json'), JSON.stringify(receipt, null, 2) + '\n', {flag: 'wx', mode: 0o600});
await writeFile(join(evidence, 'nonpublic-exclusions.json'), JSON.stringify(exclusions, null, 2) + '\n', {flag: 'wx', mode: 0o600});
console.log(JSON.stringify(summary)); process.exitCode = summary.exit_code;
