import '../linux-only.mjs';
import assert from 'node:assert/strict';
import {execFileSync, spawn} from 'node:child_process';
import {once} from 'node:events';
import {mkdtemp, readFile, rm, writeFile} from 'node:fs/promises';
import {createServer} from 'node:net';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {setTimeout as delay} from 'node:timers/promises';

assert.equal(process.argv.length, 3, 'node docs/r040-binary.mjs /path/to/epocha');
const binary = resolve(process.argv[2]);
for (const enabled of [false, true]) {
  const dir = await mkdtemp(join(tmpdir(), 'epocha-flashlight-'));
  try {
    const socket = createServer();
    socket.listen(0, '127.0.0.1');
    await once(socket, 'listening');
    const listen = '127.0.0.1:' + socket.address().port;
    const origin = 'http://' + listen;
    const initial = join(dir, 'initial.json'), config = join(dir, 'trial.json');
    try {
      execFileSync(binary, ['-init', '-base', origin, '-config', initial], {cwd:dir});
      const cfg = JSON.parse(await readFile(initial, 'utf8'));
      assert.equal(cfg.sites.length, 1);
      if (enabled) {
        cfg.experimental_visual_modes = ['slide', 'flashlight'];
        cfg.sites[0].visual_modes = ['slide', 'flashlight'];
      }
      await writeFile(config, JSON.stringify(cfg), {flag:'wx', mode:0o600});
    } finally {
      await new Promise(resolve => socket.close(resolve));
    }
    const server = spawn(binary, ['-listen', listen, '-config', config, '-db', join(dir, 'trial.db')],
      {cwd:dir, stdio:['ignore', 'ignore', 'inherit']});
    const exited = once(server, 'exit');
    try {
      const get = (path, opts) => fetch(origin+path, {redirect:'error', signal:AbortSignal.timeout(5000), ...opts});
      let ready = false;
      for (let i = 0; i < 100 && server.exitCode === null; i++) {
        const r = await get('/healthz').catch(() => null);
        if (r?.ok && await r.text() === 'foundation-preview\n') { ready = true; break; }
        await delay(30);
      }
      assert.ok(ready && server.exitCode === null, 'fresh isolated service not ready');
      const catalog = await (await get('/api/catalog')).json();
      const hell = catalog.text_profiles.find(p => p.id === 'hell');
      assert.deepEqual(hell.render_modes.map(m => m.id), enabled ? ['slide','flashlight'] : []);
      assert.equal(hell.default_render_mode, enabled ? 'slide' : '');
      const issue = async (level, expected) => {
        const r = await get('/api/challenge', {method:'POST', headers:{'Content-Type':'application/json', Origin:origin},
          body:JSON.stringify({site_key:catalog.demo_site, type:'text-recognition', mode:'visual', render_mode:'flashlight', level, origin})});
        assert.equal(r.status, expected);
        return r.json();
      };
      await issue('standard', 400);
      const q = await issue('hell', enabled ? 200 : 400);
      if (enabled) {
        assert.equal(q.renderer_version, 'r040.1');
        assert.equal(q.presentation, 'interactive');
        assert.ok(q.challenge && q.image && q.mime === 'image/png');
        const png = Buffer.from(q.image, 'base64');
        assert.ok(png.length <= 65536 && png.readUInt32BE(16) === 672 && png.readUInt32BE(20) === 336);
        for (const name of ['hold.js','hold-host.css','letters-frame.js','flashlight.js','flashlight.css']) {
          const response = await get('/'+name);
          const actual = Buffer.from(await response.arrayBuffer());
          const source = await readFile(new URL('../web/'+name, import.meta.url));
          assert.ok(response.ok && source.length && actual.equals(source), 'embedded asset mismatch: '+name);
        }
      } else {
        assert.ok(!q.image && !q.challenge);
      }
      console.log(`loopback: opt-in=${enabled}, standard=400, hell=${enabled ? 200 : 400}`);
    } finally {
      if (server.exitCode === null) server.kill('SIGTERM');
      const [code] = await exited;
      assert.equal(code, 0, 'isolated service did not exit cleanly');
    }
  } finally {
    await rm(dir, {recursive:true});
  }
}
