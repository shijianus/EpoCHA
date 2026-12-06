import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = path => readFileSync(new URL(path, import.meta.url), 'utf8');

test('CI contains Linux runners and no Windows test job', () => {
  const ci = read('../../.github/workflows/ci.yml');
  assert.match(ci, /ubuntu-24\.04-arm/);
  assert.match(ci, /ubuntu-24\.04/);
  assert.doesNotMatch(ci, /windows-checkout|runs-on:\s*windows|runner:\s*windows/i);
});

test('Node test entry blocks non-Linux platforms before running tests', async () => {
  const { assertLinuxHost } = await import('./node-tests.mjs');
  assert.equal(typeof assertLinuxHost, 'function');
  assert.doesNotThrow(() => assertLinuxHost('linux'));
  for (const platform of ['win32', 'darwin', 'freebsd']) {
    assert.throws(() => assertLinuxHost(platform), error => error.exitCode === 3 && /BLOCKED.*Linux/.test(error.message));
  }
});

test('Make and direct release checks enforce the same Linux policy', () => {
  assert.match(read('../../Makefile'), /ifeq \(\$\(OS\),Windows_NT\)/);
  assert.match(read('./release-check.mjs'), /function main\(argv\)\s*\{\s*assertLinuxHost\(\)/);
});
