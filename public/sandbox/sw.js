// Service worker for the docs' live examples. It runs sandbox/ (a real Iridium
// app compiled to WebAssembly) and answers every request under /sandbox/ with
// it, so the examples are Iridium itself with no server behind them. The work
// is done by the Iridium WASM plugin's worker.js, put here with the rest of
// rt/ by scripts/sandbox.mjs; .vitepress/theme/components/sandbox.ts starts it.
importScripts('/sandbox/rt/wasm_exec.js', '/sandbox/rt/build.js', '/sandbox/rt/worker.js');

iridium({
  paths: ['/sandbox'],
  runtime: '/sandbox/rt/',
  // tell the docs page which request an example made, for its request log
  async answered({ event, request, status, headers, ms }) {
    const url = new URL(request.url);
    let page = url.pathname;
    const client = event.clientId && (await self.clients.get(event.clientId));
    if (client) page = new URL(client.url).pathname;
    const msg = {
      type: 'iridium-request',
      slug: page.split('/')[2],
      method: request.method,
      path: url.pathname + url.search,
      status,
      ms: Math.max(1, Math.round(ms)),
      stream: (headers.get('Content-Type') ?? '').includes('text/event-stream'), // stays open after its first bytes
    };
    for (const c of await self.clients.matchAll({ type: 'window', includeUncontrolled: true })) c.postMessage(msg);
  },
});
