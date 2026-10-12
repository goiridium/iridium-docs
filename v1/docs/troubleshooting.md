# Troubleshooting
Something's not working? Find the message you got (or what you're seeing) below. Each entry says why it happens and how to fix it, and links to the page that explains more.

Most of these start in your server's log, so keep an eye on it. Iridium logs at the `debug` level unless you change [`InternalLogLevel`](getting-started/global_config.md#internal-log-level), which is what you want while you're figuring something out.

Not here? Ask us on [discord](https://discord.gg/WpCQ3EVRwg).

## Starting up

### `app_key and app_encryption_key must be set in config to secure random values`
Or one of its friends:
* `app_key could not be base64 decoded: ...`
* `app_key is 5 bytes; it signs every session cookie and must be at least 32 random bytes`
* `app_encryption_key is 5 bytes; it must be exactly 32 random bytes`

`NewIridiumApp` checks your keys and panics if one is missing, isn't base64, or has the wrong length. They have no defaults. Generate them once:

```sh
openssl rand -base64 64 # AppKey
openssl rand -base64 32 # AppEncryptionKey
```

and load them from the environment (`cfg.AppKey = os.Getenv("APP_KEY")`). A `could not be base64 decoded` usually means a stray quote or space made it into the value, or the variable isn't set where the app runs.

Keep your keys the same across restarts and instances: new keys sign every user out, and break every form that's open. See [Keys](getting-started/global_config.md#keys).

### `pattern "..." conflicts with pattern "..."`
```text
panic: pattern "POST /accounts/actions/table/actions/{id}/ping" (registered at ...) conflicts with
pattern "POST /accounts/actions/table/actions/{id}/ping" (registered at ...)
```

That's Go's `http.ServeMux` refusing to register the same route twice. Iridium builds routes from names, so this means two things got the same name in the same place:
* Two actions with the same name on one table or page. The last part of the pattern (`ping`) is the action's name. See [actions routing](actions/index.md#routing).
* `Callback` called twice on one action. Each call registers another route, so give each action one `Callback`.
* Two pages or resources with the same name (or slug) in one panel, or two panels on the same [path](panels/index.md#path).

Rename one of them.

### `iridium: localhost:3333 is already in use (AppHost/AppPort)`
Something else (often another copy of your app) is using the port. Stop it, or change [`AppPort`](getting-started/global_config.md#app-port).

In development (`AppEnv` set to `development`), Iridium moves to the next free port instead, and says so in the startup banner:

```text
Front-end: http://localhost:3334 due to port 3333 not being available
```

It tries ten ports before giving up with `iridium: ports 3333 to 3342 on localhost are all in use`. In production it never moves: your proxy only knows the one port. See [Environment](getting-started/global_config.md#environment).

### `table model "X" has no exported ID field`
Tables need an exported `ID` (or `Id`) field on your model, to tell rows apart. Embed `gorm.Model`, or add an `ID` field. See [IDs](drivers/data/index.md#ids).

### Other panics while building your app
Iridium panics on purpose when a misconfiguration would only break later, so you find it before your users do. The message says what's wrong, for example:
* combining `ClickURL`, `ClickRecordPage`, `Click`, ... on one [table](tables/index.md),
* a [repeater](forms/components/layouts/repeater.md) inside a repeater,
* anything but a `FormTab` in [FormTabs](forms/components/layouts/tabs.md) (or a `WizardStep` in a [wizard](forms/components/layouts/wizard.md)),
* calling two of `Single()`, `Multiple()` & `Range()` on a [time field](forms/components/fields/time.md).

These panic whatever your `AppEnv`, as your app is built. Iridium's [internal asserts](getting-started/global_config.md#enable-internal-asserts) are different: they only panic in development, and are logged as errors in production.

## Config

### A config change has no effect
Iridium takes your config when you create your app with `iridium.NewIridiumApp(cfg)`, and some parts of it are copied even earlier, when you build things:
* [`InputDebounceMs`](getting-started/global_config.md#input-debounce) is read when a field is built,
* your app's name, description & icon when `panel.NewPanel` runs ([branding](panels/index.md#branding)),
* the [file storage paths](getting-started/global_config.md#file-storage-paths) when a file upload field is built.

Something built before `NewIridiumApp` (in a package-level `var`, or an `init`) keeps Iridium's defaults. So set up your config, create your app, and only then build your panels:

<<< @/sandbox/troubleshooting/troubleshooting.go#order{go}

Logging (`EnableInternalLogging`, `InternalLogLevel`) and the key checks run in `NewIridiumApp` too, so changing those afterwards does nothing.

## Pages & panels

### Visiting `/admin` gives a 404
Your panel has no page at its root. The dashboard is just whichever page you register at `/`, and there isn't one by default.
Add `example.GetDefaultDashboard()` to your panel's items (or a page of your own with `Route("/")`). See [Dashboard](panels/dashboard.md).

### Pages show up unstyled, with no navigation
Your panel is missing `middleware.Spa`. It's what wraps your pages in the panel (the HTML document, Iridium's CSS & scripts, the navigation); without it each page is a bare fragment. Put it in `PanelMiddleware`:

<<< @/sandbox/troubleshooting/troubleshooting.go#panel{go}

See [middleware](panels/index.md#middleware).

### Every page redirects to itself
Your panel is mounted at the root of your site (`Path("")` or `Path("/")`). That doesn't work for now: only the root page is served. Give the panel a [path](panels/index.md#path) like `/admin`.

### Buttons and forms do nothing
If you turned on [CSP mode](security.md#csp-mode), your panel needs `middleware.SecurityHeadersMiddleware` (in place of `SecurityHeaders`). Without its nonce, htmx refuses to run.

### An external page answers with a 404
`RegisterExternalPages` stores your pages but doesn't register their routes yet. Register them on your mux yourself, see [External pages](pages/index.md#external-pages).

### The sidebar is in a strange order
Entries without a `NavigationOrder` get a stable, but arbitrary, position picked from their name, not the order you registered them in. Give them a `NavigationOrder` (0 - 999 sits above the defaults). See [Panel items](panels/index.md#panel-items).

### "We encountered an error rendering this component."
A piece of your page failed to render, and Iridium put this in its place so the rest of the page still works. The log says why, in a `failed:` line:

```text
[ERROR] MustResolveConcreteWithRequest failed: table requires a driver: pass one to NewTable/Table, call .Driver(...), or configure .DriverFn(...) to return a driver
[ERROR] MustResolveTypedView failed: can not resolve named view "table::view:base" for type *table.TableInstance[...] with a nil payload
```

Read the **first** one. The `can not resolve named view ... with a nil payload` that follows just means the step before it failed. The usual first lines:
* **`table requires a driver`**: your table has no [driver](drivers/data/index.md), or its `DriverFn` returned `nil`.
* **`no named view registered for type ... needs batch.RegisterUserType[Model]() at startup`** (or `no resolver registered for type=... Did you forget to batch register your type`): a table, column, filter or widget of a model that has no table page of its own, and no generated aliases. Register the model at startup:

  <<< @/sandbox/troubleshooting/troubleshooting.go#register-type{go}

  `batch` is `github.com/goiridium/iridium/bootstrap/batch`. Your generated aliases file does this for you in its `init`. See [table widgets](widgets/table.md#a-table-per-page).
See [When something fails](advanced/overriding/index.md#when-something-fails).

### My view (or resolver) override isn't used
Overrides are keyed by name **and** Go types, and the last registration wins:
* Registered from an `init` in a package that doesn't import `core/iridium`? Iridium's defaults can run after it and replace yours. Register from `main`, before you serve.
* Registered for a slightly different type (another concrete, another context)? That's a separate entry that nothing looks up. Registering a non-pointer type panics with `Iridium Bootstrap Error: ... requires a POINTER`.

See [Where to register](advanced/overriding/index.md#where-to-register).

### The navigation stays in English after switching language
`middleware.Lang` has to come before `middleware.Spa` in `PanelMiddleware`. `Spa` renders the page around your content itself, so middleware after it only reaches the content. See [Translations](customization/translations.md#per-reader-language).

### My Tailwind classes do nothing
Iridium's stylesheet only contains the classes its own views use. Classes like `text-red-500` need a stylesheet of your own, see [Compiling your own Tailwind CSS](customization/assets.md#compiling-your-own-tailwind-css).

## Forms

### "This form can no longer be continued. Reload it to continue."
Your user gets this as an error toast, and the request fails with a 400.

Iridium keeps each form's state in an encrypted token (encrypted with your `AppEncryptionKey`) that travels with the form. The token is tied to the browser's session cookie, the signed-in user, the form and its record, and every submit (and every [live](forms/reactivity.md) request) is checked against it, and against the fields the form rendered. When either check fails, Iridium refuses the whole request.

Your log has two lines about it. The `debug` one says why:

```text
[DEBUG] form state rejected request=- form=/contact/form ... stage=complete_submission ... reason=undeclared_control ...
[ERROR] form action resolve failed: This form can no longer be continued. Reload it to continue.
```

| `reason=` | What happened |
|---|---|
| `checkpoint_authentication` | The token doesn't belong to this browser (any more). See below. |
| `undeclared_control` | The browser posted an input the form didn't render, like an `<input name="...">` in a custom component or view of yours. |
| `editable_control_omitted` | A field posted nothing at all. Usually a [custom field](forms/components/fields/custom.md#component) without an input of its own. |
| `multiple_values` | A single value field posted several values (two inputs of yours with the field's name, say). |
| `changed_non_editable` | A [read-only](forms/components/fields/index.md#readonly) field came back with a different value, changed by a script. |

`checkpoint_authentication` means one of:
* **The session cookie didn't come back.** In production, cookies are `Secure`, so a browser drops them over plain HTTP (browsers make an exception for `localhost`, except Safari). Serve your app over HTTPS, or set `AppEnv` to `development` for local work. See [the next section](#signing-in-sends-me-back-to-the-login-page).
* **Your keys changed** since the form was opened: new keys at a restart, or several instances that don't share the same keys.
* **The user signed in or out** (in another tab, say) since the form was opened.
* **The form was left open too long:** idle (no live request or submit) for more than `FormStateTokenLifetime` (8 hours), or open for more than `FormStateDraftLifetime` (24 hours) in all.

Reloading the page starts the form over with a fresh token. The other two messages from the same check are `Form state is too large. Reload it to continue.` (the form went over `FormStateLimits`) and `Form state is unavailable. Contact an administrator.` (a configuration problem, check the log).

### A field stays empty, or its value never reaches my model
* **The field's name must be the Go field's name, exactly**: `FormInput("Name")` for `Name`, case included, and `Customer.Name` for a nested one. Unexported fields are skipped, and so is a field with a `form:"..."` struct tag of its own (Iridium decodes your model with [go-playground/form](https://github.com/go-playground/form), which reads those tags). There's no error for a name that doesn't match: the field just stays empty.
* **Disabled, hidden and read-only fields are never written to your model.** A read-only field is, once it's also [Dehydrated](forms/components/fields/index.md#dehydrated). See [Disabled](forms/components/fields/index.md#disabled).
* **With GORM**, `Update` only saves the record's own table, not related records. See [Saving related records](drivers/data/gorm.md#saving-related-records).

### `fatal error: stack overflow`
A callback is reading its own field's value without validating it, for example a [custom field](forms/components/fields/custom.md#component-callback) calling `GetRaw` on itself from its `ComponentFn`. That resolves the field again, which runs your callback again, forever, and takes your whole server down. Only read **other** fields from a field's own callbacks.

### "Invalid CSRF token"
A `POST` came without the token `middleware.CSRFMiddleware` expects, and got a 403:
* Your own `fetch` calls (or plain HTML forms) have to send the `X-CSRF-Token` header themselves. Iridium only adds it to HTMX requests.
* The CSRF cookie was dropped, for the same reasons as the session cookie above (a `Secure` cookie over plain HTTP).
* The user signed in or out in another tab, which replaces the token. Reloading the page fixes it.

See [CSRF](security.md#csrf).

## Tables

### `table "..." rendered rows with duplicate IDs`
Two of your rows have the same ID, so selecting, acting on and refreshing rows mixes them up. Make your IDs unique. With the slice driver, this happens when you append records to the slice yourself after creating the driver, see [Slice IDs](drivers/data/slice.md#ids).

### An action runs against another page's table
```text
[WARN] action "Delete" is registered at /customers/... and at /archive/...: its buttons on both pages post to ...
```

A table or form definition (and its actions) shared between two pages posts to the last page's routes. Build a new one for each page, from a function. See [Creating a new table](tables/index.md#creating-a-new-table). Widgets log a similar warning.

### A text filter finds nothing
Without a query of your own, a text filter only matches the **exact** text. Register a "contains" query on your driver, see [Partial matches](tables/filters/text.md#partial-matches).

### `ambiguous column name: id`
A `Joins` in a GORM driver's global query. Use `Preload` for now, see [Global queries](drivers/data/gorm.md#global-queries).

## Notifications

### Toasts don't show
Toasts reach the browser over your panel's [SSE stream](panels/index.md#sse), so a toast only shows on a page that's listening when it's sent:
* **The tab was hidden.** Iridium closes the stream while a tab is hidden, and toasts sent meanwhile are lost.
* **It's a standalone page.** [Standalone pages](pages/index.md#standalone-pages) don't open the stream. If you give one a `View` of your own, wrap its content in an element with `x-data="global_sse"` and `data-sse-route="/admin/ir/sse"` (your panel's path), like Iridium's login page does.
* **You called `Send` after the request ended**, from a goroutine say. The user gets a *Something went wrong* toast instead, and your log says `notification render failed: context canceled`. Use [SendTo](notifications/index.md#sending-to-other-users) for work that finishes later.
* **You run several instances** without sticky sessions. A toast goes to the streams of the instance that sent it. See [Behind a reverse proxy](deployment/index.md#behind-a-reverse-proxy).

See [How notifications reach the browser](notifications/index.md#how-notifications-reach-the-browser).

## Signing in

### Signing in sends me back to the login page
The session cookie isn't coming back:
* **Plain HTTP in production.** With `AppEnv` unset (or anything but `development`, `dev`, `local` or `test`), Iridium's cookies are `Secure`, and browsers only send those over HTTPS. Signing in "works", but the next page has no session. Serve your app over HTTPS ([deployment](deployment/index.md#production-checklist)), or set `AppEnv` to `development` on your machine. Safari doesn't keep `Secure` cookies from `http://localhost` either.
* **Your keys change**, at each restart or between instances. A cookie signed with the old key can't be read, and you'll see `Failed to load session, clearing stale cookie` or `CSRF: session decode error` in your log.
* **Your cookie options don't fit**: a `CookieDomain` or `CookiePath` that doesn't cover your panel. See [Cookie options](getting-started/global_config.md#cookie-options).

### `no user type is registered (user.RegisterType)`
Every page behind `RequireUserAccount` answers with a 500 and this in your log: it needs your user model registered. See [Registering your user type](authentication/logins/user_auth.md#registering-your-user-type).

### `RequireUserAccount` sends me to a 404
It sends visitors to your panel's `/login`, so your panel needs a login page there. See [Securing your panel](authentication/logins/user_auth.md#securing-your-panel).

## Building

### `Form redeclared in this block`
You generated aliases for two models in one package. The generated names are fixed (`Form`, `Table`, `FieldContext`, ...), so give each model its own package. See [code gen](getting-started/code_gen.md#what-gets-generated).

### The generated aliases don't compile after upgrading Iridium
Run `go generate ./...` again: the aliases are generated against the Iridium version you had at the time. See [Running your code gen](getting-started/code_gen.md#running-your-code-gen).

### My binary is huge
Two things make Iridium apps big:
* **Generics.** Every model you build forms and tables for gets its own copy of Iridium's generic code. That's the price of the type safety, see [Other considerations](getting-started/index.md#other-considerations). Strip your builds with `go build -ldflags="-s -w"`.
* **Policy checks.** Iridium calls policy methods by name through reflection, which stops Go's linker from dropping unused methods, and can add tens of megabytes. Anything that can reach a gate check (`gate.Can` & co, or a select column's default authorization) brings it in.
  Build without `-s -w` and run `go tool nm ./yourapp | grep MethodByName` to check. See [Binary size](authentication/permissions/policies.md#binary-size).
