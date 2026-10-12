// Service worker for the docs' live examples. It runs sandbox/ (a real Iridium
// app compiled to WebAssembly) and answers every request under /sandbox/ with
// it, so the examples are Iridium itself with no server behind them.
// Built by scripts/sandbox.mjs; loaded by .vitepress/theme/components/IridiumDemo.vue.
const RT = '/sandbox/rt/';
importScripts(RT + 'wasm_exec.js');

let booting = null; // resolves to the manifest of the running build
let running = '';   // that build's module name

// The bridge's cookie jar (Iridium's session), kept in Cache Storage so it
// outlives the browser stopping this worker while the reader is elsewhere.
const COOKIES = new Request(RT + 'cookie-jar.json');
const cookieCache = () => caches.open('iridium-sandbox');
self.irSaveCookies = state => { cookieCache().then(c => c.put(COOKIES, new Response(state))).catch(() => {}); };
async function savedCookies() {
  try {
    const r = await (await cookieCache()).match(COOKIES);
    return r ? await r.text() : '';
  } catch {
    return '';
  }
}

const latest = async () => (await fetch(RT + 'manifest.json', { cache: 'no-cache' })).json();

// Requests reuse whatever build is running, starting one if needed.
function boot() {
  return booting ?? start(latest());
}

// A page load also checks for a newer deploy, and restarts Iridium on it.
async function refresh() {
  const manifest = await latest();
  return booting && running === manifest.wasm ? booting : start(manifest);
}

function start(manifest) {
  booting = (async () => {
    const m = await manifest;
    running = m.wasm;
    const res = await fetch(RT + m.wasm);
    if (!res.ok) throw new Error(`${m.wasm}: ${res.status}`);
    // Some servers (Vite's dev server is one) send .gz files with
    // Content-Encoding: gzip, so the browser has already inflated the body
    const inflated = /gzip/.test(res.headers.get('Content-Encoding') || '');
    const body = inflated ? res.body : res.body.pipeThrough(new DecompressionStream('gzip'));
    const wasm = new Response(body, { headers: { 'Content-Type': 'application/wasm' } });
    const go = new Go();
    const { instance } = await WebAssembly.instantiateStreaming(wasm, go.importObject);
    self.irCookieState = await savedCookies();
    self.irHandle = undefined;
    let exited = false;
    go.run(instance).finally(() => { exited = true; });
    while (!self.irHandle) {
      if (exited) throw new Error('Iridium exited while starting');
      await new Promise(r => setTimeout(r, 1));
    }
    return m;
  })().catch(err => {
    booting = null;
    running = '';
    throw err;
  });
  return booting;
}

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', e => e.waitUntil(self.clients.claim()));

// Pages send 'boot' when they load, and 'ping' while an example is on screen:
// any message keeps the browser from stopping the worker (and losing state).
self.addEventListener('message', e => {
  if (e.data !== 'boot') return;
  e.waitUntil(refresh().then(
    m => e.source?.postMessage({ type: 'iridium-ready', iridium: m.iridium }),
    err => e.source?.postMessage({ type: 'iridium-error', message: err.message }),
  ));
});

self.addEventListener('fetch', e => {
  const url = new URL(e.request.url);
  if (url.origin !== location.origin || !url.pathname.startsWith('/sandbox/')) return;
  if (url.pathname.startsWith(RT) || url.pathname === '/sandbox/sw.js') return;
  e.respondWith(handle(e));
});

async function handle(e) {
  const req = e.request;
  const t0 = performance.now();
  try {
    await boot();
  } catch (err) {
    return new Response(`Iridium failed to start: ${err.message}`, { status: 503, headers: { 'Content-Type': 'text/plain' } });
  }
  const body = req.method === 'GET' || req.method === 'HEAD' ? null : new Uint8Array(await req.arrayBuffer());
  const r = await self.irHandle(req.method, req.url, [...req.headers], body);
  const sse = r.headers.some(([k, v]) => k.toLowerCase() === 'content-type' && v.includes('text/event-stream'));
  e.waitUntil(report(e, req, r.status, performance.now() - t0, sse));
  return new Response([101, 204, 205, 304].includes(r.status) ? null : r.body, { status: r.status, headers: r.headers });
}

// tell the docs page which request an example made, for its request log
async function report(e, req, status, ms, stream) {
  const url = new URL(req.url);
  let page = url.pathname;
  const client = e.clientId && (await self.clients.get(e.clientId));
  if (client) page = new URL(client.url).pathname;
  const msg = {
    type: 'iridium-request',
    slug: page.split('/')[2],
    method: req.method,
    path: url.pathname + url.search,
    status,
    ms: Math.max(1, Math.round(ms)),
    stream, // an event stream (SSE) stays open after its first bytes
  };
  for (const c of await self.clients.matchAll({ type: 'window', includeUncontrolled: true })) c.postMessage(msg);
}
