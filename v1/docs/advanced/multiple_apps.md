# Running several apps
One Go program can run more than one Iridium app: an admin back office and a customer portal, say, each with its own panels, users and settings, on its own port.

Each `iridium.NewApp` keeps everything to itself: its config, its sign-in [guard](../authentication/logins/user_auth.md), its live-update broker, its notification inbox and its cookie keys. Nothing is kept in a package variable, so two apps never see each other's state. See [one app, no globals](../getting-started/concepts.md#one-app-no-globals).

## An example
Build each app with its own config and its own `http.ServeMux`, then serve each one on its own goroutine:

```go
// main.go
package main

import (
    "log"
    "net/http"
    "os"

    "my-app/iridium/panels"

    "github.com/goiridium/iridium/config"
    "github.com/goiridium/iridium/core/iridium"
    "github.com/goiridium/iridium/core/panel"
)

// newApp builds one app, serving its panel on its own mux and port.
func newApp(name, port, cookiePrefix string, newPanel func(*http.ServeMux) *panel.Panel) (*iridium.IridiumApp, *http.ServeMux) {
    cfg := config.New()
    cfg.AppName = name
    cfg.AppPort = port
    cfg.CookiePrefix = cookiePrefix
    cfg.AppKey = os.Getenv("APP_KEY")
    cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

    app, err := iridium.NewApp(cfg)
    if err != nil {
        log.Fatal(err)
    }
    mux := http.NewServeMux()
    app.RegisterPanels(newPanel(mux))
    return app, mux
}

func main() {
    admin, adminMux := newApp("Back office", "3000", "admin-", panels.NewAdminPanel)
    portal, portalMux := newApp("Customer portal", "4000", "portal-", panels.NewPortalPanel)

    errs := make(chan error, 2)
    go func() { errs <- admin.Serve(adminMux) }()
    go func() { errs <- portal.Serve(portalMux) }()

    // Ctrl-C (or SIGTERM) stops both apps gracefully; each Serve then returns nil.
    for range 2 {
        if err := <-errs; err != nil {
            log.Fatal(err)
        }
    }
}
```

Open `http://localhost:3000` for the back office and `http://localhost:4000` for the portal.

## Things to keep apart
* **A mux each.** Every app registers its own routes, assets included, on the mux it serves. Don't give two apps one mux.
* **A port each.** Set `AppPort` per app. Outside development, a port that's already in use is an error, not a move to the next free port.
* **A cookie prefix each.** Browsers keep cookies per host name, not per port, so two apps on `localhost` overwrite each other's session cookies (signing in to one signs you out of the other) unless their [`CookiePrefix`](../getting-started/global_config.md#cookie-prefix) differs.
* **On one origin, that prefix keeps saved tables apart too.** Apps behind one proxy, on one host and port, share the browser's local storage as well as its cookies. The table states [`Persist`](../tables/index.md#persist) saves there are named for the app's cookie prefix, so give each app its own.
* **Background code keeps its app.** A job that sends live updates or notifications outside a request uses the app it belongs to: `app.Broker()`, or `app.Context(ctx)` to send notifications.

The keys can be shared or different. Each app signs its own cookies, and with different prefixes their cookies never meet.

:::info A few settings are still process-wide
Iridium's own log level (`InternalLogLevel`) and internal asserts (`EnableInternalAsserts`) are set by the last app built, and [registered assets](../customization/assets.md) (extra CSS and JS, the theme, the favicon) are shared by every app. Give your apps the same values for these.
:::

## Separate programs
Running each app as its own program needs nothing special: give each its own port and, when they share a host name, its own cookie prefix.
