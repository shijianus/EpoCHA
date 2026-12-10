import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {createHash} from 'node:crypto';
import {createWriteStream} from 'node:fs';
import {appendFile, mkdir, readFile, readdir, realpath, stat, writeFile} from 'node:fs/promises';
import {basename, isAbsolute, join, resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {validateManifest} from './r032-score.mjs';
assert.equal(process.platform, 'linux', 'BLOCKED: Linux required; no local fallback');
const digest = value => createHash('sha256').update(value).digest('hex');
const json = async path => JSON.parse(await readFile(path, 'utf8'));
const writeJSON = (path, value) => writeFile(path, JSON.stringify(value, null, 2) + '\n', {flag: 'wx', mode: 0o600});
const absolute = value => {assert.ok(value && isAbsolute(value), 'absolute source/output paths required'); return resolve(value);};
export async function identity(source) {
  source = absolute(source);
  const names = (await readdir(source)).filter(name => name.endsWith('.go') && !name.endsWith('_test.go')).concat(['go.mod', 'go.sum', 'vendor/modules.txt']).sort();
  const files = [];
  for (const name of names) files.push({path: name, sha256: digest(await readFile(join(source, name)))});
  const toolNames = ['docs/r032-export_test.go.txt', 'docs/r032-stress_test.go.txt', 'docs/r032-score.mjs', 'docs/r032-score.test.mjs', 'docs/r032-prepare.mjs', 'docs/r030-score.mjs', 'experiments/visual-language/recognize/main.go', 'experiments/visual-language/ocr/run-images.sh', 'web/r032-research.html', 'web/r032-research.js', 'web/r032-research.css'];
  const tools = [];
  for (const name of toolNames) tools.push({path: name, sha256: digest(await readFile(join(source, name)))});
  return {renderer_source_sha256: digest(JSON.stringify(files)), evaluation_plan_sha256: digest(await readFile(join(source, 'docs/r032-evaluation-plan.json'))), evaluation_tools_sha256: digest(JSON.stringify(tools)), source_files: files, tool_files: tools};
}
export async function prepare(source, root) {
  source = absolute(source); root = absolute(root);
  const generation = await json(join(root, 'public/generation.json'));
  assert.ok(['development', 'holdout'].includes(generation.split));
  const manifest = await json(join(root, 'public/manifest.json'));
  validateManifest(manifest, generation.split === 'holdout' ? 100 : 24);
  const frames = [];
  const publicRoot = await realpath(join(root, 'public'));
  async function checkedImage(path, hash, expectedWidth, expectedHeight) {
    assert.match(hash, /^[0-9a-f]{64}$/);
    const full = await realpath(join(publicRoot, path)); assert.ok(full.startsWith(publicRoot + '/'), 'image escapes public root');
    const data = await readFile(full); assert.equal(digest(data), hash, 'PNG checksum mismatch: ' + path);
    assert.equal(data.subarray(0, 8).toString('hex'), '89504e470d0a1a0a');
    assert.equal(data.readUInt32BE(16), expectedWidth); assert.equal(data.readUInt32BE(20), expectedHeight);
  }
  for (const r of manifest) {
    if (r.status !== 'ok') continue;
    await checkedImage(r.atlas, r.atlas_sha256, r.group === 'A' ? 1056 : 264, r.group === 'A' ? 288 : 96);
    for (let f = 0; f < r.frames.length; f++) {
      await checkedImage(r.frames[f], r.frame_sha256[f], 264, 96);
      frames.push({id: r.id + '-' + String(f).padStart(2, '0'), image: r.frames[f], sha256: r.frame_sha256[f]});
    }
  }
  const disk = (await readdir(join(publicRoot, 'samples'))).sort(), expected = frames.map(r => basename(r.image)).sort();
  assert.deepEqual(disk, expected, 'all samples/*.png must be exactly the scheduled recognizer inputs');
  await writeJSON(join(publicRoot, 'frame-manifest.json'), frames);
  const assets = [['docs/r032-evaluation-plan.json', 'evaluation-plan.json'], ['web/r032-research.html', 'index.html'], ['web/r032-research.js', 'research.js'], ['web/r032-research.css', 'style.css']];
  for (const [from, to] of assets) await writeFile(join(publicRoot, to), await readFile(join(source, from)), {flag: 'wx', mode: 0o600});
  console.log(`Prepared ${manifest.length} rows / ${frames.length} public frames / ${frames.length * 2} scheduled Tesseract calls; private truth is not a recognizer input.`);
  return frames;
}
function environment() {
  return {...process.env, PATH: '/data/home/.cache/epocha-go1.27.3/go1.27.3/bin:' + process.env.PATH,
    GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off', GOFLAGS: '-mod=vendor', CGO_ENABLED: '0', TMPDIR: '/var/tmp', GOMAXPROCS: '1'};
}
async function run(program, args, cwd, evidence, name, extraEnv = {}) {
  const env = {...environment(), ...extraEnv}, started = new Date().toISOString();
  const stdout = createWriteStream(join(evidence, name + '.stdout.txt'), {flags: 'wx', mode: 0o600});
  const stderr = createWriteStream(join(evidence, name + '.stderr.txt'), {flags: 'wx', mode: 0o600});
  let text = '';
  const rc = await new Promise((accept, reject) => {
    const child = spawn(program, args, {cwd, env, stdio: ['ignore', 'pipe', 'pipe']});
    child.stdout.on('data', data => {stdout.write(data); if (text.length < 65536) text += data.toString();});
    child.stderr.on('data', data => stderr.write(data));
    child.on('error', reject); child.on('close', (code, signal) => accept({code, signal}));
  }).finally(async () => {
    await Promise.all([new Promise(resolve => stdout.end(resolve)), new Promise(resolve => stderr.end(resolve))]);
  });
  await appendFile(join(evidence, 'commands.jsonl'), JSON.stringify({program, args, cwd,
    env: Object.fromEntries(['PATH', 'GOTOOLCHAIN', 'GOPROXY', 'GOFLAGS', 'CGO_ENABLED', 'TMPDIR', 'GOMAXPROCS', ...Object.keys(extraEnv)].map(key => [key, env[key]])),
    started, finished: new Date().toISOString(), exit_code: rc.code, signal: rc.signal}) + '\n', {mode: 0o600});
  console.log(`${name}: exit=${rc.code}${rc.signal ? ' signal=' + rc.signal : ''}`);
  return {rc: rc.code ?? 1, stdout: text};
}
async function tools(source, out) {
  const version = await run('go', ['version'], source, out, 'go-version');
  assert.equal(version.rc, 0); assert.match(version.stdout.trim(), /^go version go1\.27\.3 linux\//, 'BLOCKED: pinned Go 1.27.3 required');
  await writeJSON(join(out, 'platform.json'), {platform: process.platform, arch: process.arch, node: process.version, go: version.stdout.trim()});
  const os = await run('uname', ['-srm'], source, out, 'host-os'); assert.equal(os.rc, 0);
}
async function exportSplit(kind, source, out, freezePath) {
  await mkdir(out, {mode: 0o700}); await tools(source, out);
  const id = await identity(source); await writeJSON(join(out, 'source-identity.json'), id);
  if (kind === 'holdout') {
    freezePath = absolute(freezePath);
    const receipt = await json(freezePath); assert.equal(receipt.status, 'MAIN_FROZEN', 'BLOCKED: external main freeze signal required');
    for (const key of ['renderer_source_sha256', 'evaluation_plan_sha256', 'evaluation_tools_sha256']) assert.equal(receipt[key], id[key], 'BLOCKED: freeze mismatch: ' + key);
  }
  const overlay = {Replace: {
    [join(source, 'r032_export_evaluation_test.go')]: join(source, 'docs/r032-export_test.go.txt'),
    [join(source, 'r032_stress_evaluation_test.go')]: join(source, 'docs/r032-stress_test.go.txt')
  }};
  await writeJSON(join(out, 'overlay.json'), overlay);
  const stress = kind === 'stability', dataset = join(out, 'dataset');
  const result = await run('go', ['test', '-count=1', '-timeout=20m', '-overlay', join(out, 'overlay.json'), '-run', stress ? '^TestR032Stability$' : '^TestR032Export$', '-v', '.'], source, out, stress ? 'stability' : kind, {
    EPOCHA_R032_SPLIT: kind,
    [stress ? 'EPOCHA_R032_STABILITY' : 'EPOCHA_R032_EXPORT']: dataset,
    EPOCHA_R032_SOURCE_SHA256: id.renderer_source_sha256,
    EPOCHA_R032_PLAN_SHA256: id.evaluation_plan_sha256,
    EPOCHA_R032_TOOLS_SHA256: id.evaluation_tools_sha256,
    ...(kind === 'holdout' ? {EPOCHA_R032_MAIN_FREEZE: freezePath} : {})
  });
  // A generator failure is evidence, not permission to discard rows or retry.
  if (!stress) {
    try {await stat(join(dataset, 'public/manifest.json'));} catch (e) {throw new Error('Export did not produce its scheduled manifest; inspect captured Go failure', {cause: e});}
    await prepare(source, dataset);
  }
  process.exitCode = result.rc;
}
async function evaluate(source, dataset, out) {
  const generation = await json(join(dataset, 'public/generation.json'));
  const manifest = await json(join(dataset, 'public/manifest.json'));
  validateManifest(manifest, generation.split === 'holdout' ? 100 : 24);
  const frameManifest = await json(join(dataset, 'public/frame-manifest.json'));
  const expected = manifest.flatMap(r => r.frames.map((image, i) => ({id: r.id + '-' + String(i).padStart(2, '0'), image, sha256: r.frame_sha256[i]})));
  assert.deepEqual(frameManifest, expected);
  assert.deepEqual((await readdir(join(dataset, 'public/samples'))).sort(), expected.map(r => basename(r.image)).sort());
  for (const r of expected) assert.equal(digest(await readFile(join(dataset, 'public', r.image))), r.sha256);
  if (generation.split === 'holdout') {
    const current = await identity(source);
    for (const key of ['renderer_source_sha256', 'evaluation_plan_sha256', 'evaluation_tools_sha256']) assert.equal(generation.identity[key], current[key], 'BLOCKED: frozen identity changed');
  }
  // Dataset-level exclusivity prevents rerunning attacks with another evidence path.
  await writeJSON(join(dataset, 'private/evaluation-started.json'), {started: new Date().toISOString(), out});
  await mkdir(out, {mode: 0o700}); await tools(source, out);
  const image = 'epocha-visual-ocr:r028', ocr = join(out, 'ocr'); await mkdir(ocr, {mode: 0o700});
  const inspect = await run('docker', ['image', 'inspect', image], source, out, 'ocr-image-inspect');
  assert.equal(inspect.rc, 0, 'BLOCKED: installed OCR image required; no pull or build is performed');
  const build = await run('go', ['build', '-trimpath', '-o', join(out, 'fixed-template'), './experiments/visual-language/recognize'], source, out, 'fixed-build'); assert.equal(build.rc, 0);
  await writeJSON(join(out, 'fixed-binary.json'), {sha256: digest(await readFile(join(out, 'fixed-template')))});
  const fixed = await run(join(out, 'fixed-template'), ['-manifest', join(dataset, 'public/frame-manifest.json'), '-root', join(dataset, 'public'), '-out', join(out, 'fixed-predictions.json')], source, out, 'fixed-recognizer'); assert.equal(fixed.rc, 0);
  if (frameManifest.length) {
    const docker = await run('docker', ['run', '--rm', '--pull', 'never', '--network', 'none', '--read-only', '--cap-drop', 'ALL', '--security-opt', 'no-new-privileges', '--cpus', '1', '--memory', '512m', '--pids-limit', '64', '--tmpfs', '/tmp:rw,noexec,nosuid,size=32m', '--user', `${process.getuid()}:${process.getgid()}`, '--mount', `type=bind,src=${join(dataset, 'public/samples')},dst=/samples,readonly`, '--mount', `type=bind,src=${ocr},dst=/output`, image], source, out, 'tesseract');
    // A stopped OCR batch still scores missing calls as failures.
    if (docker.rc !== 0) console.log('OCR process failed; available calls and all missing calls will remain in the denominator.');
  } else {
    await writeFile(join(ocr, 'calls.tsv'), '', {flag: 'wx', mode: 0o600});
    await writeFile(join(ocr, 'tool-fingerprint.txt'), 'NOT_RUN: zero generated public frames; installed image identity captured in evidence.\n', {flag: 'wx', mode: 0o600});
  }
  for (const [file, value] of [['calls.tsv', ''], ['tool-fingerprint.txt', 'INCOMPLETE: OCR batch failed before fingerprint; installed image identity captured in evidence.\n']]) {
    try {await stat(join(ocr, file));} catch (e) {if (e.code !== 'ENOENT') throw e; await writeFile(join(ocr, file), value, {flag: 'wx', mode: 0o600});}
  }
  const score = await run('node', [join(source, 'docs/r032-score.mjs'), dataset, ocr, join(out, 'fixed-predictions.json')], source, out, 'score');
  process.exitCode = score.rc;
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [command, rawSource, rawOut, extra] = process.argv.slice(2);
  const source = absolute(rawSource), out = command === 'identity' ? null : absolute(rawOut);
  if (command === 'identity') console.log(JSON.stringify(await identity(source), null, 2));
  else if (['development', 'stability', 'holdout'].includes(command)) await exportSplit(command, source, out, extra);
  else if (command === 'prepare') await prepare(source, out);
  else if (command === 'evaluate') await evaluate(source, out, absolute(extra));
  else throw new Error('usage: r032-prepare.mjs identity SOURCE | development SOURCE NEW_OUTPUT | stability SOURCE NEW_OUTPUT | holdout SOURCE NEW_OUTPUT EXTERNAL_FREEZE_RECEIPT | prepare SOURCE DATASET | evaluate SOURCE DATASET NEW_EVIDENCE');
}
