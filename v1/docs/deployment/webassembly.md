# WebAssembly
Go compiles to WebAssembly, so your Iridium app can run entirely in your visitor's browser, with no server behind it. The live examples in these docs work this way: they're a real Iridium app, answering requests from inside a [service worker](https://developer.mozilla.org/en-US/docs/Web/API/Service_Worker_API).

The result is a folder of static files you can put on any static host (Cloudflare Pages, GitHub Pages, S3, ...).

::: warning Everything runs on your visitor's machine
Anyone can read what's in your `.wasm` file, keys included, and change the app they're running, so sign-ins and access checks protect nothing. Each visitor also has their own copy of the data.

That makes it a good fit for demos, prototypes, docs, and tools that work on the visitor's own data. For anything else, [deploy a server](./index.md).
:::

## The plugin
The [Iridium WASM](https://github.com/goiridium/iridium-wasm) plugin does the work: a Go package that serves your app in the browser, the service worker, and a starter app with a build script. Your `main.go` ends with one call, which also serves the app natively while you work on it:

```go
log.Fatal(wasm.Serve("127.0.0.1:3333", h)) // h is your app's http.Handler
```

Its [README](https://github.com/goiridium/iridium-wasm#readme) covers starting a new app, adding it to yours, and deploying the result.

## What doesn't work
* **Databases that need a network connection or cgo**, such as Postgres and MySQL. Use the [slice driver](../drivers/data/slice.md), SQLite in memory with a driver that needs no cgo, or a [custom driver](../drivers/data/custom.md) that calls an HTTP API.
* **The local file driver.** There's no disk to store uploads on.
* **Data in memory that has to last.** The browser stops an idle service worker, and your app starts afresh on the next request.

## Without the plugin
You don't need it: Iridium is an `http.Handler`, and anything that hands it the worker's requests will do. Build with `GOOS=js GOARCH=wasm`, and have your service worker pass each request to your handler and return what it writes.
The plugin's [Go side](https://github.com/goiridium/iridium-wasm/blob/main/wasm/serve_js.go) and its [worker](https://github.com/goiridium/iridium-wasm/blob/main/worker/worker.js) are a file each, and a good place to start from.
