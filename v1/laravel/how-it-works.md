# How it works
Laravel registers its packages in every process: the server, queue workers, each command, and once more inside `laravel.Migrations`. The plugin serves one Iridium app per process: it builds the app on the first `Register` and mounts it on every `Register`.

## Building
On the first `Register`, the plugin:

1. Fills in the Iridium settings your builder left at their defaults, from Laravel's:
   * `AppKey` and `AppEncryptionKey`, two separate keys derived (HKDF) from `APP_KEY`;
   * the app name, from `APP_NAME`;
   * the panels' language, from `APP_LOCALE` (see [Language](#language));
   * the environment, through Iridium's `config.ParseEnv`: `local` is development, `testing` is test, `staging` is staging, anything else is production;
   * UTC as the time zone, storage paths under Laravel's base path, and the log level.

   Cookie settings stay Iridium's, which are stricter than Laravel's.
2. With [`WithGORM()`](./models.md#panels-on-gorm) only, opens a GORM pool on `DATABASE_URL`, without connecting yet.
3. Calls your builder, then initializes Iridium on a mux of its own and records the patterns it registers.

`plugin.Config()` returns the Iridium config, and `plugin.App()` the built app.

## Mounting
Each `Register` puts the recorded patterns on Laravel's router: `/admin`, `/admin/{path...}`, `/static/assets/{path...}` and `/static/registered/{path...}` for a panel at `/admin`.

* Each top-level path gets a route name, so `urls.Route(ctx, "iridium.admin")` links to the panel at `/admin`. They show in `route:list`.
* Iridium's cookies are added to `EncryptCookies.Except`, so Laravel neither drops nor encrypts them.
* Laravel's body limits become Iridium's caps: 10 MiB, and `MaxMultiPartFormSizeBytes` for uploads.
* A request's whole body must arrive within Iridium's read timeout (30 s by default). Laravel's own limit, `SERVER_BODY_TIMEOUT`, ends a body that stops arriving for 60 s. Event streams get no timeout.
* Iridium sees the visitor's address as Laravel works it out from its trusted proxies.
* Stopping the server closes Iridium's event streams, so an open admin tab doesn't hold up the stop.
* `/favicon.ico` is mounted only with `.Favicon()`, so Laravel's `public/favicon.ico` stays served.

## Route groups
By default the routes are `Bare`: they skip Laravel's session, cookie encryption and CSRF check, since Iridium brings its own.

`SignInWithLaravel` and `InGroup(iridiumlaravel.Web)` put them in Laravel's `Web` group instead, with Laravel's session and signed-in user. Laravel's CSRF check is still skipped there, because Iridium checks its own. `Without(...)` takes more of the `Web` group's middleware to skip on the panels' routes.

`/static/...` stays `Bare` either way.

If your app replaces `EncryptCookies`, keep Iridium's cookies in its exceptions:

```go
m.Web.Replace(middleware.EncryptCookies{Except: iridiumlaravel.CookieNames(admin.Config())})
```

## The request in your callbacks
In an Iridium callback, `ctx.GetRequest().Context()` is the Laravel request's context. Pass it to Laravel's `model`, `db`, `queue` and `storage`:

```go
RowAction("Delete").
	Callback(func(ctx *ctxtable.TableRowAction[models.Post]) error {
		if err := model.Delete(ctx.GetRequest().Context(), ctx.Model); err != nil {
			return err
		}
		ctx.RefreshTable()
		return nil
	})
```

For a Laravel API that takes the request itself, `iridiumlaravel.WebRequest(ctx)` returns the `*web.Request`.

## Language
`APP_LOCALE` is the panels' language too. Iridium's own text (buttons, table controls, error pages) uses it if it's one of [Iridium's languages](../docs/customization/translations.md), and English if not. Laravel's messages, such as your form structs', are in it where your app's [`lang` files](https://laravel.com/go/docs/localization) translate them.

To give each reader their own language, set it for both:
* **Iridium's text:** list the [`Lang` middleware](../docs/customization/translations.md#per-reader-language) first in your panel's `PanelMiddleware`. It reads `GetLocale() string` from your user model, if that is [the user in callbacks](./sign-in.md#the-user-in-callbacks).
* **Laravel's messages:** [set the request's language](https://laravel.com/go/docs/localization#choosing-the-language-of-a-request) in a middleware of Laravel's `Web` group, after `auth.Session`.

The plugin's sign-in page is all in the request's language, Iridium's text on it included.

## What Laravel's middleware does to Iridium
* `TrimStrings` and `ConvertEmptyStrings` don't touch Iridium's input. They change Laravel's parsed input, not the raw request Iridium reads.
* `SecurityHeaders` doesn't duplicate headers: Laravel keeps a header a response already set.
* Laravel's route timeout never applies to an event stream, so live updates stay open.
