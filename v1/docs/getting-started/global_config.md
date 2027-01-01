# Configuration

Each Iridium app has its own configuration, which you give it when you create it. Its values are shared by all of the app's [panels](../panels/index.md). Nothing is global: two apps in one program each keep their own.

## Creating a config

Start from the defaults with `config.New()`, change what you need, and pass the config to your app:

```go
import (
    "log"
    "os"

    "github.com/goiridium/iridium/config"
    "github.com/goiridium/iridium/core/iridium"
)

cfg := config.New()
cfg.AppName = "My App"
cfg.AppEnv = config.EnvDevelopment // leave unset (EnvProduction) when you deploy
cfg.AppKey = os.Getenv("APP_KEY")
cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

app, err := iridium.NewApp(cfg)
if err != nil {
    log.Fatal(err) // names what the config is missing
}
```

:::warning
`AppKey` and `AppEncryptionKey` have no defaults. `NewApp` returns an error, and no app, if either is missing or isn't a valid key; see [Keys](#keys). `cfg.Validate()` runs the same checks without making an app.
:::

Configure everything before calling `NewApp`. Iridium reads its configuration as the app starts, so changes made afterwards may not apply.

### Reading the config
The config belongs to its app, and every request carries it: read it with `ctx.Config()` on an Iridium context, or `config.From(r.Context())` in a handler of your own. Code outside a request (a job, a goroutine) takes it from the app: `app.GetConfig()`, or `app.Context(ctx)` for code that renders or sends notifications. `app.Serve` gives every request the app; a program that serves the mux some other way wraps it in `app.Middleware(mux)`.

## Keys

### App Key

**Field:** `AppKey`

Signs your users' session cookies. It must be a base64-encoded, cryptographically random value of at least 32 bytes.

```sh
openssl rand -base64 64
```

Changing it signs every user out, since their existing session cookies no longer verify. It also starts anonymous sessions over, makes forms that are already open need a reload, and stops the buttons on notifications you've already sent from working.

---

### App Encryption Key

**Field:** `AppEncryptionKey`

Encrypts session cookies and the state Iridium keeps for your forms. It must be a base64-encoded, cryptographically random value of exactly 32 bytes.

```sh
openssl rand -base64 32
```

:::danger
Treat both keys as secrets. Load them from the environment or a secret store, never commit them to source control, and use different keys for each environment.
:::

## Environment

**Field:** `AppEnv` · **Default:** `config.EnvProduction`

Names the environment your application runs in: `config.EnvProduction`, `config.EnvStaging`, `config.EnvDevelopment` or `config.EnvTest`. Iridium runs with production settings unless `AppEnv` is a development value, `EnvDevelopment` or `EnvTest`. `EnvStaging` keeps every production default (`cfg.IsProduction()` is true for it), and lets your own code, an error reporter say, tell a staging deployment from production.

Leaving it unset gives you production settings. For local work, set it to `config.EnvDevelopment`, which:

* Sends session cookies without the `Secure` flag, so you can sign in over plain HTTP
* Makes [internal asserts](#enable-internal-asserts) panic
* Stops the [assets you register](../customization/assets.md) from being cached when they're requested without their `?v=` version
* Skips the `Strict-Transport-Security` header
* Moves the server to the next free port when `AppPort` is taken
* Turns [login throttling](#login-throttle) off
* Shows the cause of a failed table request instead of a generic error message
* Logs a warning when a form save includes a field whose name matches no field of your model

Iridium logs a warning at startup while it runs with development settings, so a deployment that uses them by accident is easy to spot.

## Application

### App Name

**Field:** `AppName` · **Default:** `"Iridium"`

The name of your application, shown on the login screen, in the navigation header and in the browser tab's title. A panel can show its own name, description and icon in its navigation instead; see [Branding](../panels/index.md#branding).

---

### App Description

**Field:** `AppDescription` · **Default:** `""` (no line)

The text shown under your app's name in the navigation header.

---

### App Icon

**Field:** `AppIcon` · **Default:** `config.IridiumMark`

The icon shown beside your app's name on the login screen and in the navigation header. The default is an "Ir" tile that follows light and dark mode and your theme. See [Icons](../customization/icons.md).

---

### App Locale

**Field:** `AppLocale` · **Default:** `"en"`

The language Iridium uses when a request has no account or cookie preference. See [Translations](../customization/translations.md).

---

### Translate Text

**Field:** `TranslateText` · **Default:** `false`

Translates your app's own static text (labels, titles, descriptions, tooltips, tab names, option labels) into the reader's language. Iridium uses the text itself as the key to look up each string in your catalogue. See [Translating your own text](../customization/translations.md#translating-your-own-text).

---

### Time Zone

**Field:** `TimeZone` · **Default:** `time.Local`

The time zone Iridium shows and reads dates and times in, including in [time fields](../forms/components/fields/time.md) that don't set a zone of their own. It's a good idea to match your database's time zone.

## Serving

These only apply when Iridium serves your application through `Serve`. `ServeListener`, which serves on a listener you've opened yourself, uses `ReadTimeout` only.

### App Host

**Field:** `AppHost` · **Default:** `"localhost"`

The host Iridium binds to. Use `"0.0.0.0"` to listen on every interface, e.g. inside a container.

---

### App Port

**Field:** `AppPort` · **Default:** `"3333"`

The port Iridium binds to. `"0"` picks any free port.

In development, a port that's already in use moves Iridium to the next free one (it tries up to ten). In production, a busy port is an error, and `Serve` doesn't start.

---

### Read Timeout

**Field:** `ReadTimeout` · **Default:** 30 seconds

How long the server waits for a whole request, including its body. Apps taking large uploads over slow connections may need longer.

---

### Show Startup Banner

**Field:** `ShowStartupBanner` · **Default:** `true`

Prints the Iridium banner and your app's address to the terminal at startup.

## Logging

### Internal Logging

**Field:** `EnableInternalLogging` · **Default:** `true`

Whether Iridium emits its own logs.

---

### Internal Log Level

**Field:** `InternalLogLevel` · **Default:** `config.LogLevelInfo`

The verbosity of Iridium's internal logger: `config.LogLevelDebug`, `LogLevelInfo`, `LogLevelWarn` or `LogLevelError`. Set `config.LogLevelDebug` while you're working out why Iridium refused a request: those reasons are logged at `debug`. `config.ParseLogLevel` reads a level's name (`debug`, `info`, `warn` or `warning`, `error`, in any case), for one you keep in an environment variable.

The level applies to a logger of your own installed with `logger.SetLogger` too: it only gets messages at or above it.

---

### Enable Internal Asserts

**Field:** `EnableInternalAsserts` · **Default:** `true`

Controls whether Iridium panics when one of its internal invariants is violated, which usually means a developer misconfiguration.

* When `true`, Iridium panics so you catch the mistake before shipping
* When `false`, Iridium logs the error instead

Asserts only panic when this is on and `AppEnv` is a development value (`cfg.InternalAsserts()`); in production they log. Until `NewApp` runs, asserts are off too, even in development: one hit while your app is being built (a theme or asset registered before `NewApp`, say) is logged rather than panicking.

---

### Error Reporter

**Field:** `ErrorReporter` · **Default:** `nil`

A `func(r *http.Request, err error)` that Iridium calls with each error that fails a request, or a part of a page that goes on without it, after logging it. Send it to your error tracker:

```go
cfg.ErrorReporter = func(r *http.Request, err error) {
    var p *report.Panic // github.com/goiridium/iridium/core/report
    if errors.As(err, &p) {
        tracker.CapturePanic(r, p.Value, p.Stack)
        return
    }
    tracker.Capture(r, err)
}
```

It's told of:

* a panic that `Recovery` or `ErrorPages` caught, as a `*report.Panic` with its value and stack
* a guard, driver or render that failed
* a [callback's error](./concepts.md#label-vs-labelfn)
* an upload that couldn't be stored
* a gate or policy check that panicked, and so refused access
* what a page went on without, though it answers 200: a [widget that failed](../widgets/index.md#when-a-widget-fails), a select's options or a table's saved state that couldn't be loaded, a notification's action that couldn't be built

Here `tracker` stands in for your error tracker's client. The reporter runs before the response is written, so it mustn't block: queue the error if sending it is slow. Without one, errors are only logged.

## Interface

### Default Screen Size

**Field:** `DefaultScreenSize` · **Default:** `enum.PageSize8Xl`

The default content width of Iridium's pages. A page without its own [content size](../pages/common_methods.md#content-size) reads it when it renders, so it applies to pages built before `NewApp(cfg)` too.

---

### Animation Mode

**Field:** `AnimationMode` · **Default:** `enum.AnimationModeFull`

How much motion Iridium's interface uses: `enum.AnimationModeFull`, `AnimationModeReduced` or `AnimationModeNone`. A user's `prefers-reduced-motion` setting always takes precedence. To remove only the loading bar, use [Hide Loading Bar](#hide-loading-bar).

---

### Notification Position

**Field:** `NotificationPosition` · **Default:** `notification.TopRight`

Where toasts appear when they don't set a position of their own: the [notifications](../notifications/index.md) your app sends, and the ones the browser shows by itself (request errors, a lost connection, a copied value). Takes any of the `notification` package's positions: `TopLeft`, `TopRight`, `BottomLeft`, `BottomRight`, `Top` or `Bottom` (the centre of the top or bottom edge). An unknown value falls back to `TopRight`, with a warning at startup. A user model that implements `user.NotificationPositionProvider` overrides it for that user; see [Position](../notifications/index.md#position).

---

### Hide Connection Notifications

**Field:** `HideConnectionNotifications` · **Default:** `false`

Turns off the toasts the browser shows about the page's live updates: "Connection lost" when the [SSE](../forms/sse.md) stream drops, "Connection restored" when it comes back and "Connection failed" when it gives up. The page still reconnects and catches up the same way. Turn it on where short drops are expected, such as a [mobile app](../deployment/mobile.md), whose server pauses each time the app goes to the background.

---

### Hide Loading Bar

**Field:** `HideLoadingBar` · **Default:** `false`

Turns off the thin bar across the top of the page that shows while a request is in flight. Every other animation stays as [Animation Mode](#animation-mode) sets it. Turn it on for pages that [poll](../tables/index.md#polling) or refresh often, where the bar would show most of the time.

---

### Warn On Unsaved Changes

**Field:** `WarnOnUnsavedChanges` · **Default:** `false`

Warns users before they leave a form with unsaved changes. Individual forms can override this.

---

### Input Debounce

**Field:** `InputDebounceMs` · **Default:** `500`

How long (in milliseconds) Iridium waits after a user stops typing before refreshing from the server. Applies to live form fields, table search, remote select search, and table text filters. `0` disables debouncing. Individual fields, filters, and tables can override it. It's read when they render, so it applies to fields and tables built before `NewApp(cfg)` too.

---

### HTMX Preload

**Field:** `HTMXPreload` · **Default:** `false`

Enables htmx's preload extension on every link, so a page starts loading on `mousedown` and navigation feels faster.

:::warning
This increases backend and network load, as preloaded pages aren't always viewed.
:::

See: [https://htmx.org/extensions/preload/](https://htmx.org/extensions/preload/)

---

### Root Tags

**Field:** `RootTags`

Markup injected into the `<head />` of every page. Commonly used for:

* Additional JavaScript includes
* Metadata
* Custom styles

:::warning **Security warning:**
This content is rendered using `templ.Raw` and is not escaped. Do not populate this field with user-controlled data, as it may introduce XSS vulnerabilities.
:::

In [CSP mode](#csp-mode), Iridium adds the page's nonce to any `<script>` and `<style>` tag here.

Iridium renders its own `htmx-config` meta tag first in the `<head />`, and htmx only reads the first one, so an `htmx-config` meta tag here is ignored. Set `htmx.config` options from a registered script instead.

## Security

### CSP Mode

**Field:** `CSPMode` · **Default:** `false`

Loads Alpine.js's [CSP build](https://alpinejs.dev/advanced/csp) and htmx's CSP extension, so your panels run under a `Content-Security-Policy` without `'unsafe-eval'`.

Alpine expressions in your views and [attributes](../advanced/attributes.md) (e.g. `x-init`, `@click`) still work, but the CSP build parses them itself and refuses some constructs: template literals, globals (`window`, `document`, `JSON`, ...), `new`, arrow functions, `?.` and `??`. As an expression runs, it also refuses DOM calls that write markup or attributes (`setAttribute`, `appendChild`, `insertBefore`, `createElement`, ...), reaching a `document`, and assigning to a DOM object's property (`$el.textContent = ...`). Assigning to your own data (`x-model="filters.name"`) works. Move such logic into a component registered with `Alpine.data()` in a registered script, and call it from the expression.

JSON written into an expression reads as Go's `encoding/json` writes it, `\u0026`-style escapes included, with one exception: a backspace or a form feed, which Go writes as `\b` and `\f`, reads as the letter `b` or `f`. `csp.AlpineJSON` (from `github.com/goiridium/iridium/core/security/csp`) writes `&`, `<` and `>` as they are, which keeps the attribute short:

```go
data, err := csp.AlpineJSON(map[string]string{"name": name})
if err != nil {
	return err
}
attrs := templ.Attributes{"x-data": "profile(" + data + ")"}
```

Either way, keep JSON in an expression to ids, names and similar text.

:::warning
CSP mode needs `middleware.SecurityHeadersCSP` mounted on your panel, in place of `middleware.SecurityHeaders`. It gives each request the nonce the page's scripts and htmx attributes carry, and sends the policy. Without it there is no nonce, htmx refuses to run, and nothing in your panel responds.
:::

With CSP mode off, `SecurityHeadersCSP` sends no `Content-Security-Policy`, only the other security headers.

---

### Allowed Origins

**Field:** `AllowedOrigins`

The origins `middleware.CORS` accepts cross-origin requests from.

---

### Trusted Proxies

**Field:** `TrustedProxies`

The reverse proxies and load balancers in front of your app, as `netip.Prefix` values (write a single address as a `/32` or `/128`). Login throttling counts a request from a trusted proxy against the client it forwards. Without them, every client behind your proxy shares its address.

---

### Strict Transport Security

**Field:** `StrictTransportSecurity` · **Default:** `"max-age=31536000"`

The `Strict-Transport-Security` header sent in production. Only add `includeSubDomains` or `preload` once you're sure you want them, as browsers remember them for a long time.

---

### Login Throttle

**Field:** `LoginThrottle`

Limits failed sign-ins and concurrent password checks. The zero value uses Iridium's defaults. None of these limits apply when `AppEnv` is a development value. See [Login Throttling](../authentication/logins/login_page.md#login-throttling) for each limit and its default.

---

### Bulk Action Max Selection

**Field:** `BulkActionMaxSelection` · **Default:** `1000`

The most rows a single [bulk action](../tables/actions/bulk_actions.md) may take, and the most that [Select all](../tables/actions/bulk_actions.md#selecting-every-row) selects. Larger selections are rejected (400) before any records are looked up.

With the GORM driver, the selected records are loaded with one `IN` query holding one bind parameter per row, with no batching, so this value must stay under your database's bind-parameter limit (2,100 on SQL Server, 32,766 on SQLite, 65,535 on PostgreSQL and MySQL). See [Large Selections](../tables/actions/bulk_actions.md#large-selections).

## Sessions & Cookies

### Session Lifetime

**Field:** `SessionMaxAge` · **Default:** 8 hours

How long a signed-in session lasts. Sessions are stored entirely in cookies, so signing out doesn't revoke a copied cookie; it stays valid until this lifetime ends.

With Iridium's session guard, an active user's session is renewed for another `SessionMaxAge` as they work, up to 24 hours after signing in. A page that polls while nobody is there doesn't count as work, so for a screen nobody touches, such as a wall display, raise both this and the guard's `MaxLifetime`. See [keeping active users signed in](../authentication/logins/user_auth.md#keeping-active-users-signed-in).

---

### Guard

**Field:** `Guard` · **Default:** `nil`

Says who each request's user is: `sessionguard.New(users)` for users who sign in on your panel's login page, with `users` your `user.Provider`, or a guard of your own for users who sign in elsewhere. Without one nobody is signed in, and `RequireUserAccount` answers with a 500. See [authentication](../authentication/logins/user_auth.md).

---

### Anonymous Session Lifetime

**Field:** `AnonCookieMaxAge` · **Default:** 30 days

How long the anonymous session cookie lasts.

---

### Cookie Prefix

**Field:** `CookiePrefix` · **Default:** `"ir-"`

Starts the name of every cookie Iridium writes: `<prefix>session`, `<prefix>csrf` and `<prefix>anon-id`. Browsers keep cookies per host name, not per port, so two Iridium apps on one host overwrite each other's cookies unless each has its own prefix:

```go
cfg.CookiePrefix = "billing-" // billing-session, billing-csrf, billing-anon-id
```

Use letters, digits, `-`, `_` and `.`; `NewApp` panics on anything else. Changing it signs everyone out, since the browser's cookies no longer carry the app's names. Read the resulting names with `cfg.SessionCookieName()`, `cfg.CSRFCookieName()` and `cfg.AnonCookieName()`.

The prefix also names the table states saved in your users' browsers (`iridium:<prefix>table-state:<table ID>`, see [Persist](../tables/index.md#persist)), so changing it starts those over.

---

### Cookie Options

**Fields:** `CookiePath`, `CookieDomain`, `CookieSecure`, `CookieHTTPOnly`, `CookieSameSite`

Apply to every cookie Iridium writes: the session, the CSRF token, and the anonymous session ID.

| Field | Default |
| --- | --- |
| `CookiePath` | `"/"` |
| `CookieDomain` | The request's host only |
| `CookieSecure` | `true`, unless `AppEnv` is a development value |
| `CookieHTTPOnly` | `true` |
| `CookieSameSite` | `http.SameSiteStrictMode` |

`CookieSecure`, `CookieHTTPOnly`, and `CookieSameSite` are pointers, so a `nil` value keeps the default.

## Forms & Uploads

### Multipart Form Memory Size

**Field:** `MultiPartFormSizeBytes` · **Default:** 32 MB

The maximum amount of multipart form data (in bytes) held in memory while parsing a request. Anything beyond it is written to temporary files.

---

### Max Multipart Form Size

**Field:** `MaxMultiPartFormSizeBytes` · **Default:** 32 MB

A hard limit on the total size (including files) of multipart forms Iridium will parse. Larger requests are rejected entirely (413), protecting you from oversized payloads.

The rest of the form is sent along with a file, so a file upload takes files up to 1 MB short of this, whatever its own [limit](../forms/components/fields/file_upload.md#max-size-bytes). Raise it if you accept larger uploads.

---

### File Storage Paths

**Fields:** `RootFileStoragePath` · **Default:** `"./storage/files"`, `RootFileTempStoragePath` · **Default:** `"./storage/tmp"`

Where Iridium's default file uploader stores uploaded and temporary files. Ignored when you provide a custom [file driver](../drivers/files/local.md). A file upload field reads them when it's used, so it doesn't matter whether you build your forms before or after `NewApp(cfg)`.

## Other Fields

For the complete and up-to-date list, including form state key rotation, see the [source code](https://github.com/goiridium/iridium/blob/main/config/config.go).

## Notes

### Environment Variables

Iridium doesn't read environment variables itself. Read them however you like, with `os.Getenv` or a library such as [go-env](https://github.com/Netflix/go-env), and set them on your config before passing it to `NewApp`:

```go
cfg := config.New()
env, ok := config.ParseEnv(os.Getenv("APP_ENV"))
if !ok {
    log.Printf("APP_ENV %q is not an environment Iridium knows: running with production settings", os.Getenv("APP_ENV"))
}
cfg.AppEnv = env
cfg.AppKey = os.Getenv("APP_KEY")
cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")
if port := os.Getenv("PORT"); port != "" {
    cfg.AppPort = port
}
```

`config.ParseEnv` reads `development`, `dev` or `local` as `EnvDevelopment`, `test` or `testing` as `EnvTest`, `staging` or `stage` as `EnvStaging`, and `production`, `prod` or nothing as `EnvProduction`, in any case. Any other name gives `EnvProduction`, with `ok` false.
