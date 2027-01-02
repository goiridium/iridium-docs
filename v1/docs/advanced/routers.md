# Using your own router
An initialized Iridium app is a standard `http.Handler`, so it runs beside the routes you already have in Chi, Gin, Echo or gorilla/mux. There's no adapter to install. [Fiber](#fiber) needs a different setup, as it isn't built on `net/http`.

## Build the handler
Panels still register on an `http.ServeMux`. Initialize the app on it, and wrap it with `app.Middleware`, which `Serve` would otherwise do for you:

```go
func newAdmin() (*iridium.IridiumApp, http.Handler, error) {
	app, err := iridium.NewApp(newConfig()) // your config
	if err != nil {
		return nil, nil, err
	}
	mux := http.NewServeMux()
	app.RegisterPanels(panels.NewAdminPanel(mux)).Initialize(mux)
	return app, app.Middleware(mux), nil
}
```

## Mount it
Send your router's requests for these paths to the handler, whatever their method:

* `/admin` and everything below it, and the same for each panel of your app,
* `/static/`: Iridium's scripts and styles, and those [your app registers](../customization/assets.md),
* `/favicon.ico`, if you registered one, and the URL of each of your [other files](../customization/assets.md#other-files).

::: code-group

```go [Chi]
r := chi.NewRouter()
r.Mount("/admin", admin)
r.Mount("/static", admin)
```

```go [Gin]
r := gin.Default()
r.Any("/admin", gin.WrapH(admin))
r.Any("/admin/*path", gin.WrapH(admin))
r.Any("/static/*path", gin.WrapH(admin))
```

```go [Echo]
e := echo.New()
e.Any("/admin", echo.WrapHandler(admin))
e.Any("/admin/*", echo.WrapHandler(admin))
e.Any("/static/*", echo.WrapHandler(admin))
```

```go [gorilla/mux]
r := mux.NewRouter()
r.PathPrefix("/admin").Handler(admin)
r.PathPrefix("/static/").Handler(admin)
```

:::

If your site keeps files of its own under `/static/`, mount only `/static/assets/` and `/static/registered/`.

## Serve it
Close the app's broker when your server shuts down. Every open panel keeps an [SSE stream](../panels/index.md#sse) open, and `Shutdown` waits for those until its context runs out:

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           r, // your router
	ReadHeaderTimeout: 10 * time.Second,
}
srv.RegisterOnShutdown(app.Broker().Close)
```

Leave `WriteTimeout` unset, as it would cut those streams off.

## Things to watch for
* **Don't strip the prefix.** Iridium needs the full path, so don't wrap the handler in `http.StripPrefix`. The mount path has to match the panel's `Path`.
* **Keep timeout middleware off the panel.** One such as Chi's `middleware.Timeout` ends the stream each time it runs out. Put it on a group with your own routes instead.
* **With Gin, don't mount it in `NoRoute`.** Gin sets the status to 404 before calling your handler, so working pages are sent as 404s.
* **Your router's middleware runs first**, then the [panel's own](../panels/index.md#middleware). Keep the panel's: signing in and CSRF protection happen there.

## Fiber
Fiber runs on fasthttp, which doesn't tell a handler that the browser has gone. Through Fiber's `adaptor.HTTPHandler`, the streams of closed tabs stay open. After 32 of them Iridium refuses that browser new ones, so its live updates stop.

Put Go's own server in front instead, and hand Fiber the rest:

```go
f := fiber.New() // your Fiber app

mux := http.NewServeMux()
mux.Handle("/admin", admin)
mux.Handle("/admin/", admin)
mux.Handle("/static/", admin)
mux.Handle("/", adaptor.FiberApp(f))
```

Then [serve](#serve-it) `mux`. `adaptor` is Fiber's own `middleware/adaptor` package.
