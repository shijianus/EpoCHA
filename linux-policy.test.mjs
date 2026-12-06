import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, writeFileSync, chmodSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';

const root = new URL('.', import.meta.url);
test('browser platform gate rejects Windows and other non-Linux hosts', async () => {
  const { assertLinuxHost } = await import('./linux-only.mjs');
  assert.doesNotThrow(() => assertLinuxHost('linux'));
  for (const platform of ['win32', 'darwin']) assert.throws(() => assertLinuxHost(platform), /BLOCKED.*Linux/);
  for (const file of ['browser-check.mjs', 'api-browser-check.mjs', 'embed-browser-check.mjs', 'entry-browser-check.mjs', 'hold-browser-check.mjs', 'letters-browser-check.mjs']) {
    assert.match(readFileSync(new URL(file, root), 'utf8'), /import ['"]\.\/linux-only\.mjs['"]/);
  }
});

test('non-Linux shell entries stop before starting, probing or stopping any service', () => {
  const fake = mkdtempSync(join(tmpdir(), 'epocha-policy-'));
  const uname = join(fake, 'uname');
  writeFileSync(uname, '#!/bin/sh\nprintf "MINGW64_NT\\n"\n', {mode:0o700});
  chmodSync(uname, 0o700);
  for (const file of ['start.sh', 'deploy-api.sh', 'stop.sh', 'check-entry.sh', 'check-hold.sh']) {
    const run = spawnSync('bash', [new URL(file, root).pathname], {encoding:'utf8', env:{...process.env, PATH:fake + ':' + process.env.PATH}});
    assert.equal(run.status, 3, file + ': ' + run.stderr);
    assert.match(run.stderr, /BLOCKED.*Linux/);
  }
});

test('Make rejects a Windows environment before any recipe runs', () => {
  const run = spawnSync('make', ['--no-print-directory', '-n', 'check'], {cwd:root, encoding:'utf8', env:{...process.env, OS:'Windows_NT'}});
  assert.notEqual(run.status, 0);
  assert.match(run.stderr, /BLOCKED.*Linux/);
  assert.equal(run.stdout, '');
});
