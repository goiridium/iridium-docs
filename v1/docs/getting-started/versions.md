# Versions & Upgrading

## Where Iridium is
Iridium is in **alpha**. Releases are tagged `v0.1.0-alpha.N`, and each one is a snapshot of where the code is that week.

What that means for you:
* APIs can change between alphas. We rename and remove things when we find a better shape for them, and we'll call it out below when we do.
* There's no compatibility promise until v1. After that, we'll follow semantic versioning.
* Pin a version in your `go.mod` (`go get` does this for you) and upgrade on purpose, not by accident.

::: tip These docs match v0.1.0-alpha.6
Everything here is written and checked against **v0.1.0-alpha.6**. The live examples aren't screenshots: they're a real Iridium app built
against that exact version, compiled to WebAssembly and running in your browser.
:::

## Upgrading
1. Pull in the new version:
   ```sh
   go get github.com/goiridium/iridium@v0.1.0-alpha.6
   ```
2. Regenerate your [type aliases](./code_gen.md). The generated `*_iridium.go` files have to match the Iridium version you build with:
   ```sh
   go generate ./...
   ```
3. Build and vet. Renamed or removed methods show up here as compile errors:
   ```sh
   go build ./... && go vet ./...
   ```
4. Re-run your tests.
5. If you [override views](../advanced/overriding/component_views.md) or write your own components, regenerate your templ files (`templ generate`)
   with the templ version Iridium's `go.mod` asks for, and check your overrides against the views they replace.
6. Read the [changelog](#changelog) for every version you're skipping over, especially anything marked <Badge type="danger" text="Breaking" />.
   Some changes are behaviour only and won't show up as compile errors.

## Changelog
Newest first. Each release lists what you'd notice as a user of Iridium; the many smaller fixes in between are summed up in a line.

<Badge type="danger" text="Breaking" /> means you may need to change your code or config when upgrading.

### v0.1.0-alpha.6
_October 11, 2026_
* Table filters get `DefaultValueFn` and `DefaultValueArrFn`, and time filters `MinDateFn`, `MaxDateFn` and `WhitelistDatesFn`. They run on every request,
  so a default of "today" stays today in a long-running server. See [Default Value](../tables/filters/index.md#default-value) and [time filter bounds](../tables/filters/time.md#min-max-date).
* A table's [`DriverFn`](../tables/data_source.md#driverfn) now runs after your filters' defaults are applied, so on a first visit it sees a filter's default as if your user picked it.
* A time filter's picker shows its current value (its default, or a date from a shared link) instead of rendering empty.
* Table, form, record and custom pages leave a gap between [header widgets](../widgets/index.md#adding-widgets-to-a-page) and the content below them.

### v0.1.0-alpha.5
_October 6, 2026_
* [`LogoutUser`](../authentication/logins/user_auth.md#signing-out) sends the user to your panel's login page instead of reloading the current one.
* An unknown URL inside a panel (a 404 or 405 from the router) now goes through your panel's middleware, so it gets your panel's [error pages](../advanced/overriding/static_views.md#error-pages).
* Small visual fixes: compact toolbar filters are centred, and stacked toasts are clipped neatly behind the front one.

### v0.1.0-alpha.4
_October 5, 2026_

The big one: a long hardening pass over the whole framework. Read this one carefully if you're coming from alpha.3 or earlier.

<Badge type="danger" text="Breaking" />

* Iridium is secure by default. Only an `AppEnv` of `development`, `dev`, `local` or `test` relaxes the defaults; anything else,
  **unset included**, gets production settings (Secure cookies, cached assets, HSTS, asserts off, login throttling). Set `AppEnv` to `"development"` for local work. See [Environment](./global_config.md#environment).
* The app refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32. See [Keys](./global_config.md#keys).
* The default upload folders moved from `./test_files/storage` and `./test_files/tmp` to `./storage/files` and `./storage/tmp`.
  Move your files, or set the old paths in your [config](./global_config.md#file-storage-paths).
* Widget builders are named like the rest of the API: `SetName`/`SetNameFn` (and the chart's `WidgetName`/`WidgetNameFn`) are now
  `Label`/`LabelFn`, `SetHidden`/`SetHiddenFn` are `Hidden`/`HiddenFn` (with `Visible`/`VisibleFn`), and `SetLazyLoad` is gone. See [widgets](../widgets/index.md#common-methods).
* `Panel.Widgets` is removed (nothing ever rendered those widgets). List widgets in a page's `HeaderWidgets` or `FooterWidgets` instead.
* Layouts' `Attributes` and `AttributesFn` take `templ.Attributes`. A map literal still compiles; a callback declared to return `map[string]any` has to return `templ.Attributes`.
* A table's `PerPageFn` and `PaginationStyleFn` take a column context callback, and a column's `CellAttributesFn` a table cell context callback.
  (The old signatures were refused at runtime anyway.)
* The `Button` block renders `type="button"` unless you give it a type. If you built a submit button from it, set `type="submit"` in its attributes.
* `Rules(...)` adds to a field's rules instead of replacing them, so a rule set earlier in the chain (like `Email()`) now stays on the field.
* Removed: the form's unused `FooterActions` field and `Shortcut.ToJavaScript`. Iridium's request-context keys have their own type (`ctxkeys.Key`), so
  reading them with a plain string key no longer works.
* Outside development, a busy port makes `Serve` return an error instead of quietly moving to the next port.

**Behaviour changes**

* A [`Halt`](../forms/index.md#halt) returned from `BeforeAction`, `Action` or `AfterAction` answers like a failed validation (a `422`): the form re-renders with the user's input kept, instead of a `500`.
* Date-only [time fields](../forms/components/fields/time.md) hold a calendar date, stored as midnight UTC whatever the zones, and `MinDate`/`MaxDate` compare dates, so `MinDate(time.Now())` allows today.
  Time-only values are stored on year 0, so midnight is no longer read as "no value".
* [Text inputs](../forms/components/fields/text.md#max-length) have no default maximum length (it was 100 characters).
* An action whose [`Can`](../actions/index.md#authorization) refuses the request has its button hidden, not just its route refused (bulk actions excepted).
* Active filter chips show the [filter's label](../tables/filters/index.md#active-filters) instead of its key.
* A table's first `PerPage` option is its default page size (it was always 10). See [pagination](../tables/index.md#pagination).
* Upload fields have no storage folder size limit by default (it was 100 MB, shared app-wide). See [Storage Max Dir Size](../forms/components/fields/file_upload.md#storage-max-dir-size).
* A [colour field](../forms/components/fields/color.md) only accepts `#rrggbb` values.
* A hidden browser tab closes its SSE stream and refreshes its live tables and forms when it's shown again; bursts of refreshes are sent once. See [SSE](../forms/sse.md#what-a-refresh-does) and [notifications](../notifications/index.md#how-notifications-reach-the-browser).
* Calling `CanAccess` more than once adds checks instead of replacing the earlier one.
* `LoginUser` limits failed sign-ins and concurrent password checks outside development. See [Login Throttle](./global_config.md#login-throttle).
* `SecurityHeadersMiddleware` only sends its Content-Security-Policy in CSPMode, the new `SecurityHeaders` sends the other security headers without one, and HSTS no longer
  includes subdomains or preload by default. See [security](../security.md#secure-headers).
* Stored uploads are served as downloads unless they're images, PDFs or plain text.
* `gormdriver.Get` builds a new driver on every call, so a scope set on one table no longer leaks into another; `SetGlobalDB` alone sets its database. See the [GORM driver](../drivers/data/gorm.md#global-queries).

**New**

* Config options: [`NotificationPosition`](./global_config.md#notification-position), [`ReadTimeout`](./global_config.md#read-timeout), [`TrustedProxies`](./global_config.md#trusted-proxies),
  [`LoginThrottle`](./global_config.md#login-throttle), [`StrictTransportSecurity`](./global_config.md#strict-transport-security) and [`BulkActionMaxSelection`](./global_config.md#bulk-action-max-selection).
* Stats, table and form widgets show their `Label` as a heading.
* Table pages register their model's table views themselves, so a table page works without an explicit registration call.
* Bulk actions load their selected rows in one query with the built-in drivers. See [custom drivers](../drivers/data/custom.md#building-on-a-built-in-driver) if yours embeds one.
* Accessibility work: toasts are announced to screen readers, labels and validation messages are tied to their controls, icon-only buttons are named, and the page title names the page.
* Hundreds of smaller fixes across forms, repeaters, uploads, validation rules, tables, shortcuts and the CLI's scaffolding.

### v0.1.0-alpha.3
_September 25, 2026_
* A form whose custom `Action` succeeds is left clean, so your users don't get an unsaved-changes warning afterwards.
* Fixes for forms that stayed stuck "saving", the loading bar, and a disabled date picker losing its value.

### v0.1.0-alpha.2
_September 25, 2026_
* `Serve` returns an error instead of exiting the process when the server can't start. Check it: `log.Fatal(app.Serve(mux))`.
* A new default theme (sunset orange), with `--success`, `--warning` and `--info` colour tokens. See [theming](../customization/themes.md).
* Text columns get [`Numeric`](../tables/columns/text.md#numeric): right-aligned figures with your user's thousands separator.
* The panel's [SSE](../panels/index.md#sse) stream sits behind the panel's middleware, so anonymous clients no longer receive broadcasts.
* Navigating to another panel does a full page load, so the old panel's sidebar and theme don't stick around.
* Fixes: `StartCollapsed` on cards, wizards open the step holding a validation error, hidden tabs and widgets stay hidden, a failing widget no longer breaks its page,
  the slice driver assigns IDs to new rows with a zero integer ID (and refuses duplicates), and a table left past its last page shows the last page.

### v0.1.0-alpha.1
_September 22, 2026_

The first tagged alpha: panels, resources, forms, tables, widgets, actions, notifications, the slice and GORM drivers, and the `iridium` CLI.
