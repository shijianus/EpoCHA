import '../linux-only.mjs';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmdirSync, unlinkSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const [release, base] = process.argv.slice(2);
assert.match(base, /^https:\/\/[0-9]+-[a-z0-9]+\.instabox\.tech$/);
const root = resolve(release), worktree = fileURLToPath(new URL('../', import.meta.url));
assert.ok(!join(root, 'runtime').startsWith(worktree));
const runtime = join(root, 'runtime');
mkdirSync(runtime, {mode:0o700});
mkdirSync(join(runtime, 'data'), {mode:0o700});

// Only the application generates key material. Never reuse another release's identity.
const temp = mkdtempSync(join(runtime, '.init-'));
const initial = join(temp, 'initial.json');
execFileSync(join(root, 'release', 'epocha-foundation'), ['-init', '-base', base, '-config', initial]);
try {
  const config = JSON.parse(readFileSync(initial, 'utf8'));
  const [site] = config.sites;
  assert.equal(config.sites.length, 1);
  assert.equal(site.site_key, config.demo_site);
  assert.deepEqual(site.origins, [base]);
  config.experimental_visual_modes = ['adaptive-negative', 'relief', 'negative', 'deconstructed', 'contour', 'fragmented', 'gestalt', 'texture', 'adaptive', 'slide', 'flashlight', 'texture-r041'];
  site.visual_modes = config.experimental_visual_modes;
  site.types = ['entry', 'hold', 'text-recognition'];
  site.levels = ['classic', 'easy', 'standard', 'enhanced', 'hell'];
  writeFileSync(join(runtime, 'config.json'), JSON.stringify(config, null, 2)+'\n', {flag:'wx', mode:0o600});
} finally {
  unlinkSync(initial);
  rmdirSync(temp);
}
