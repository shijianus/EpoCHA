import './linux-only.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

test('Texture uses elapsed time, never interpolates noise, and hides the image when paused', () => {
  const context = vm.createContext({});
  vm.runInContext(readFileSync(new URL('./web/texture-playback.js', import.meta.url), 'utf8'), context);
  const player = context.texturePlayback;
  assert.equal(player.version, 'r041.1');
  assert.equal(player.frameAt(0), 0);
  assert.equal(player.frameAt(34), 1);
  assert.equal(player.frameAt(500), 15);
  assert.equal(player.frameAt(1000), 0);
  let args;
  const ctx = { canvas:{width:264,height:96}, drawImage(...a) { args = a; }, clearRect(...a) { args = a; } };
  player.paint(ctx, {}, 500, false);
  assert.deepEqual(args.slice(1,5), [792,288,264,96]);
  assert.equal(ctx.imageSmoothingEnabled, false);
  player.paint(ctx, {}, 500, true);
  assert.deepEqual(args, [0,0,264,96]);
});
