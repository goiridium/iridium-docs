# Deployment
Iridium bundles all of its assets (CSS, JS, icons, ...) directly into your binary, so there's no build step before shipping your app. They're minified already, and Iridium serves them for you (gzip-compressed in production).

Your own assets (a favicon, a theme, the JS a custom component needs) can live in your binary too: embed them with `//go:embed` and [register them](../customization/assets.md), and Iridium serves them alongside its own.
Your whole app ships as a single file.

Want it to run with no server at all? Your app can also [run in the browser as WebAssembly](./webassembly.md), for demos and prototypes. Or run it on the user's own machine, [inside an iOS app](./mobile.md) or [as a desktop app](./desktop.md).

## Security warning
Until you secure your app with our [authentication](../authentication/index.md) (or your own), don't deploy it to the public internet. Out of the box Iridium mounts no middleware and doesn't make anyone sign in: anyone who can reach your panel can use it.
That can be fine for a tool on your own machine or a private network, but never put an unsecured app on the internet.

Read through our [security](../security.md) page before your first deployment.

## Production checklist
1. **Is `AppEnv` a production value?** Iridium runs with production settings unless [`AppEnv`](../getting-started/global_config.md#environment) is `config.EnvDevelopment` or `config.EnvTest`, so leave it unset (or `config.EnvProduction`) when you deploy.
   Iridium logs a warning at startup while it runs with development settings.
2. **Are your keys set, random, and out of source control?** [`AppKey`](../getting-started/global_config.md#keys) must be at least 32 random bytes and `AppEncryptionKey` exactly 32, both base64 encoded.
   Generate them with `openssl rand -base64 64` and `openssl rand -base64 32`, and read them from the environment. Iridium refuses to start without valid keys.
   Changing `AppKey` later signs every user out.
3. **Does your panel run the right middleware?** At least recovery, security headers, CSRF protection and `RequireUserAccount`. See [panel middleware](../panels/index.md#middleware) for the recommended set.
4. **Is it served over HTTPS?** Session cookies are `Secure` in production, so browsers only send them over HTTPS: signing in doesn't work over plain HTTP.
5. **Did you try a production build?** Run it with production settings and spot check your basic functionality, so the stricter settings don't surprise you after you ship.

### What production changes
Compared to development, production settings:
* mark Iridium's cookies `Secure`;
* send a `Strict-Transport-Security` header from `middleware.SecurityHeaders` (one year by default, see [`StrictTransportSecurity`](../getting-started/global_config.md#strict-transport-security));
* serve Iridium's JS and CSS gzip compressed;
* log [internal asserts](../getting-started/global_config.md#enable-internal-asserts) instead of panicking, so a misconfiguration doesn't take your app down;
* throttle failed sign-ins (see [login throttle](../getting-started/global_config.md#login-throttle));
* refuse to start when `AppPort` is taken, rather than moving to the next free port.

## Your main.go
Here's a `main.go` ready for production. Its settings come from the environment, so the same binary runs anywhere:

<<< @/sandbox/misc/deploy.go#main{go}

`Serve` listens on `AppHost:AppPort` (`localhost:3333` by default). When it gets `SIGINT` or `SIGTERM`, it stops taking new connections, closes the open
[SSE](../panels/index.md#sse) streams and gives in-flight requests up to 30 seconds to finish, then returns `nil`. It returns an error when it can't start, such as
when the port is in use. It never exits the process for you: that's the `log.Fatal`.

`Serve` uses conservative timeouts (10 seconds for headers, 30 for a whole request). If your users upload large files over slow connections, raise [`ReadTimeout`](../getting-started/global_config.md#read-timeout).

:::tip Using your own server
`Serve` is optional. Call `app.Initialize(mux)` instead and serve `mux` with your own `http.Server` (for TLS, other timeouts, or alongside other handlers).
Leave its `WriteTimeout` unset or long, as SSE streams stay open.

Using Chi, Gin, Echo or Fiber? See [using your own router](../advanced/routers.md).

Call `app.Initialize(mux)` only once. `Serve` and `ServeListener` skip it when `app.Initialized()` is already true.
To put a handler of your own in front of the mux, use the package-level `iridium.ServeListener(ctx, handler, app, ln)`, which takes any `http.Handler`.
:::

## Serving on your own listener
`app.ServeListener(ctx, mux, ln)` serves your app on a listener you've already opened. You know its address before anything is served, so a desktop window, a test or another program can use it straight away:

```go
ln, err := net.Listen("tcp", "127.0.0.1:0")
if err != nil {
	log.Fatal(err)
}
url := "http://" + ln.Addr().String() + "/admin" // known before anything is served

ctx, stop := context.WithCancel(context.Background())
defer stop()
go func() {
	if err := app.ServeListener(ctx, mux, ln); err != nil {
		log.Print(err)
	}
}()
// ... open a window on url, and call stop() when it closes.
```

Unlike `Serve`, it:
* doesn't listen for `SIGINT` or `SIGTERM`, and prints no startup banner. It stops when you cancel `ctx`, with the same 30-second drain;
* sets `AppPort` to the listener's port;
* closes the listener when it returns.

## Building a binary
No additional steps are required. Build your Go binary as you normally would and ship it however you like: `scp`, a CI pipeline, a container image, ...

```sh
go build -o my_app .
```

Go cross-compiles, so you can build for your server from your own machine, e.g. `GOOS=linux GOARCH=amd64 go build -o my_app .`

The binary needs nothing else at runtime, apart from what your app brings: a database, and a writable folder if you use the default [file uploader](../drivers/files/local.md)
(`./storage/files` by default, so keep it on a persistent disk).

## Shipping a new version
Some of your users will have your panel open while you deploy. Their page keeps the scripts and styles it was loaded with, so when those have changed, Iridium moves them to the new ones:

* The next link they follow in the panel loads the page in full.
* If they stay where they are (to sort a table or save a form, say), it goes on working, and a notice tells them once that a new version is available, with a button that reloads the page. The notice waits while they're typing.

Iridium tells one version from another by its own bundle and the [assets you register](../customization/assets.md): a file by its content, and an external one (`asset.CSSURL`, `asset.JSURL`) by its URL.
So keep such a URL the same from one start of your app to the next. With a start time in it (`app.js?v=<start time>`), every restart counts as a new version, and so does each of your servers.

## Behind a reverse proxy
`Serve` speaks plain HTTP. Put a reverse proxy (Caddy, nginx, a load balancer, ...) in front of it to handle HTTPS, and forward requests to `AppPort`.

* **Trusted proxies:** list your proxy in [`TrustedProxies`](../getting-started/global_config.md#trusted-proxies) (`127.0.0.1/32` when it runs on the same machine), so login throttling counts each client by its own address instead of the proxy's.
* **Streaming:** each panel keeps an [SSE stream](../panels/index.md#sse) open (`<panel>/ir/sse`), which delivers your [notifications](../notifications/index.md). Iridium sends `X-Accel-Buffering: no` (so nginx doesn't buffer it) and a keepalive every 30 seconds, so proxy read timeouts of a minute or more are fine.
* **More than one instance:** sessions and form state live in signed cookies and tokens, so any instance can serve any request as long as they all share the same keys.
  Notifications, however, are sent to the SSE streams of the instance that sends them, so use sticky sessions (or a single instance) to make sure your users see them.

For example, with [Caddy](https://caddyserver.com), which gets the HTTPS certificate for you:

```
admin.example.com {
    reverse_proxy 127.0.0.1:3333
}
```

### Under a path of your site
To serve your panel at `example.com/admin`, beside a site of your own, mount the panel at that path (`Path("admin")`) and have your proxy forward these paths to your app:

* `/admin` and everything below it, and the same for each panel of your app,
* `/static/assets/` and `/static/registered/`: Iridium's scripts and styles, and those [your app registers](../customization/assets.md),
* `/favicon.ico`, if you registered one, and the URL of each of your [other files](../customization/assets.md#other-files).

Forward them unchanged. A proxy that takes `/admin` off the address first doesn't work, since Iridium writes every link from the root of the site. Your site also can't keep files of its own under `/static/assets/` or `/static/registered/`.

## Content Security Policy
For a stricter setup, turn on [CSP mode](../security.md#csp-mode) and use `middleware.SecurityHeadersCSP`: every page then carries a nonce, and the browser refuses scripts that don't have it.
Check your [attributes](../advanced/attributes.md) and custom components still work under it before you ship.
