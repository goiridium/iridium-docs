// Builds the live examples: compiles sandbox/ (a real Iridium app) to
// WebAssembly and puts what the browser needs into public/, which VitePress
// and Cloudflare Pages serve as-is.
//
//   npm run sandbox
//
// Writes public/sandbox/rt/{iridium.<hash>.wasm.gz, wasm_exec.js, build.js,
// worker.js, start.js, manifest.json}
// and copies Iridium's own CSS/JS to public/static/assets/ (example pages link
// them from there, as an app would). All of it is generated and committed (Cloudflare Pages does not build it).
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import zlib from 'node:zlib';

const ROOT = path.resolve(import.meta.dirname, '..');
const SANDBOX = path.join(ROOT, 'sandbox');
const RT = path.join(ROOT, 'public/sandbox/rt');
const ASSETS = path.join(ROOT, 'public/static/assets');
const TMP = path.join(ROOT, '.vitepress/cache/sandbox');

// Iridium is a private module for now: fetch it straight from GitHub
const ENV = { ...process.env, GOFLAGS: '-mod=mod', GOPRIVATE: 'github.com/goiridium/*' };
const go = (args, env = {}) => execFileSync('go', args, { cwd: SANDBOX, env: { ...ENV, ...env }, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] });

const t0 = Date.now();
fs.mkdirSync(RT, { recursive: true });
fs.mkdirSync(TMP, { recursive: true });

// every example has to render natively first: a test failure beats a broken embed
go(['test', './...']);
const slugs = JSON.parse(go(['run', '.', '-list']));

go(['build', '-trimpath', '-ldflags=-s -w', '-o', path.join(TMP, 'iridium.wasm'), '.'], { GOOS: 'js', GOARCH: 'wasm' });
const wasm = fs.readFileSync(path.join(TMP, 'iridium.wasm'));
// Pages caps a file at 25 MiB, so ship it gzipped; sw.js inflates it while compiling
const gz = zlib.gzipSync(wasm, { level: 9 });
const name = `iridium.${createHash('sha256').update(gz).digest('hex').slice(0, 10)}.wasm.gz`;
for (const f of fs.readdirSync(RT)) if (/^iridium\..+\.wasm\.gz$/.test(f) && f !== name) fs.rmSync(path.join(RT, f));
fs.writeFileSync(path.join(RT, name), gz);

// wasm_exec.js has to come from the toolchain that compiled the module
fs.copyFileSync(path.join(go(['env', 'GOROOT']).trim(), 'lib/wasm/wasm_exec.js'), path.join(RT, 'wasm_exec.js'));

const [irDir, irVersion] = go(['list', '-m', '-f', '{{.Dir}}\n{{.Version}}', 'github.com/goiridium/iridium']).trim().split('\n');
fs.rmSync(ASSETS, { recursive: true, force: true });
fs.cpSync(path.join(irDir, 'static/assets'), ASSETS, {
  recursive: true,
  filter: src => !/\.(br|gz)$/.test(src), // Cloudflare compresses on the fly
});
for (const [p, isDir] of walk(ASSETS)) fs.chmodSync(p, isDir ? 0o755 : 0o644); // the module cache is read-only

// the worker and the page's half of it, from the Iridium WASM plugin; build.js
// names this build, so that a new one is a new worker to the browser
const plugin = go(['list', '-m', '-f', '{{.Dir}}', 'github.com/goiridium/iridium-wasm']).trim();
for (const f of ['worker.js', 'start.js']) fs.writeFileSync(path.join(RT, f), fs.readFileSync(path.join(plugin, 'worker', f)));
fs.writeFileSync(path.join(RT, 'build.js'), `self.IRIDIUM_BUILD = ${JSON.stringify({ wasm: name, size: gz.length, iridium: irVersion })};\n`);
fs.writeFileSync(path.join(RT, 'manifest.json'), JSON.stringify({ wasm: name, iridium: irVersion, examples: slugs }, null, 2) + '\n');

const mb = n => (n / 1048576).toFixed(1) + ' MB';
console.log(`sandbox: ${slugs.length} examples, Iridium ${irVersion}, ${mb(wasm.length)} wasm → ${mb(gz.length)} gzipped (${((Date.now() - t0) / 1000).toFixed(1)}s)`);

function* walk(dir) {
  yield [dir, true];
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) yield* walk(p);
    else yield [p, false];
  }
}
