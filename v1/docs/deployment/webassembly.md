# WebAssembly
Go compiles to WebAssembly, so your Iridium app can run entirely in your visitor's browser, with no server behind it. The live examples in these docs work this way: they're a real Iridium app, compiled to WebAssembly and answering requests from inside a [service worker](https://developer.mozilla.org/en-US/docs/Web/API/Service_Worker_API).

The result is a handful of static files you can put on any static host (Cloudflare Pages, GitHub Pages, S3, ...).

::: warning Everything runs on your visitor's machine
Anyone can download your `.wasm` file and read what's in it, and every request is answered by their own browser. So:
* there are no secrets: your keys, data and logic all ship to the visitor;
* sign-ins and access checks don't protect anything, since the visitor can change the app they're running;
* each visitor has their own copy of the data, which no one else sees.

That makes it a good fit for demos, prototypes, docs, and tools that work on the visitor's own data. For an app that stores shared data or needs real access control, [deploy a server](./index.md).
:::

## How it works
1. Your page registers a service worker.
2. The worker loads your app's `.wasm` file and starts it.
3. Your app hands its `http.Handler` to the worker, instead of listening on a port.
4. From then on, the worker answers each request under your panel's path by calling your handler, and returns whatever it writes.

Iridium doesn't know the difference: it's the same `http.Handler` you'd serve natively, so htmx, forms, live updates and [notifications](../notifications/index.md) over [SSE](../panels/index.md#sse) all work.

## What doesn't work
* **Databases that need a network connection or cgo.** The browser can't open a socket to Postgres or MySQL, and cgo doesn't compile to WebAssembly. Use the [slice driver](../drivers/data/slice.md) (data lives in memory), or a [custom driver](../drivers/data/custom.md) that calls an HTTP API or the browser's storage.
* **The local file driver.** There's no disk to store uploads on.
* **Data that outlives the worker.** The browser stops an idle service worker, and starting it again starts your app again, so in-memory data goes back to how your app sets it up.

## 1. Split how your app is served
Build your handler once, and serve it in two ways with [build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints): natively as usual, and through the service worker under WebAssembly.

```go [main.go]
package main

import (
	"log"
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

func newHandler() (http.Handler, error) {
	cfg := config.New()
	cfg.AppEnv = config.EnvProduction // the default, spelled out: production settings in the browser
	cfg.AppName = "My App"
	// The whole app runs in the visitor's browser, so these keys protect nothing.
	// Keep them fixed: the browser restarts idle service workers, and a form
	// rendered before a restart has to verify after it.
	cfg.AppKey = "bXktYXBwLXJ1bnMtaW4tdGhlLWJyb3dzZXItbm90LWEtc2VjcmV0IQ=="
	cfg.AppEncryptionKey = "bXktYXBwLWJyb3dzZXIta2V5LW5vdC1hLXNlY3JldCE="

	app, err := iridium.NewApp(cfg)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	app.RegisterPanels(panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(example.GetDefaultDashboard()).
		PanelMiddleware(middleware.Spa)).
		Initialize(mux)
	// The service worker serves the mux rather than app.Serve, so give
	// every request the app here.
	return app.Middleware(mux), nil
}

func main() {
	h, err := newHandler()
	if err != nil {
		log.Fatal(err)
	}
	serve(h)
}
```

```go [serve.go]
//go:build !(js && wasm)

package main

import (
	"log"
	"net/http"
)

// serve runs the app natively while you work on it.
func serve(h http.Handler) {
	log.Fatal(http.ListenAndServe("127.0.0.1:3333", h))
}
```

## 2. Add the bridge
`serve_js.go` is the WebAssembly side. It registers a JavaScript function, `irHandle`, that the service worker calls for each request. It also keeps a cookie jar, since a response a service worker builds can't set cookies, and Iridium's session lives in one.

This is the bridge the docs' live examples use. Copy it into your app as it is:

<<< @/sandbox/bridge_js.go{go} [serve_js.go]

`irSaveCookies` and `irCookieState` are optional: when your worker provides them, the session survives the browser stopping the worker. The worker below leaves them out, so a restarted worker starts a new session.

## 3. Add the service worker
`sw.js` starts your app on the first request, then hands every request under `/admin` to it. Change `/admin` to your panel's path.

```js [web/sw.js]
importScripts('/wasm_exec.js');

let ready = null;
function boot() {
  return ready ??= (async () => {
    const go = new Go();
    const { instance } = await WebAssembly.instantiateStreaming(fetch('/app.wasm'), go.importObject);
    go.run(instance);
    while (!self.irHandle) await new Promise(r => setTimeout(r, 1)); // wait for serve() to register
  })().catch(err => { ready = null; throw err; });
}

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', e => e.waitUntil(self.clients.claim()));

self.addEventListener('fetch', e => {
  const url = new URL(e.request.url);
  if (url.origin === location.origin && url.pathname.startsWith('/admin')) e.respondWith(handle(e.request));
});

async function handle(req) {
  await boot();
  const body = req.method === 'GET' || req.method === 'HEAD' ? null : new Uint8Array(await req.arrayBuffer());
  const r = await self.irHandle(req.method, req.url, [...req.headers], body);
  const empty = [101, 204, 205, 304].includes(r.status);
  return new Response(empty ? null : r.body, { status: r.status, headers: r.headers });
}
```

And a page that registers it, then opens your panel:

```html [web/index.html]
<!doctype html>
<meta charset="utf-8">
<title>Loading…</title>
<p>Loading…</p>
<script>
  navigator.serviceWorker.register('/sw.js').then(async () => {
    await navigator.serviceWorker.ready;
    location.replace('/admin');
  });
</script>
```

## 4. Build
Compile for `js/wasm`, and copy Go's `wasm_exec.js` (it has to come from the same Go version that built your app) and Iridium's own assets next to it:

```sh [build.sh]
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/app.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
mkdir -p web/static
cp -R "$(go list -m -f '{{.Dir}}' github.com/goiridium/iridium)/static/assets" web/static/
chmod -R u+w web/static
```

Iridium links its CSS and JS from `/static/assets/`. The worker only answers requests under your panel's path, so your static host serves those files instead.

`web/` is now your whole app. Try it locally with any static file server (service workers need `localhost` or HTTPS):

```sh
cd web && python3 -m http.server 8080
```

## 5. Deploy
Upload `web/` to any static host. Two things to check:
* **The `.wasm` file is served as `application/wasm`.** `WebAssembly.instantiateStreaming` refuses anything else. Most hosts do this already.
* **The file size.** The app above is 22 MB of WebAssembly (4.8 MB gzipped), and yours grows with what you import. Most hosts compress it on the way out, but some cap a single file (Cloudflare Pages at 25 MB). These docs ship theirs gzipped and inflate it in the worker with a `DecompressionStream`. See [the docs' service worker](https://github.com/goiridium/iridium-docs/blob/main/public/sandbox/sw.js) for that, and for restarting the app when a new build is deployed.

Your visitors download the whole app the first time they open it, so keep it lean: every package you import ends up in the `.wasm` file.
