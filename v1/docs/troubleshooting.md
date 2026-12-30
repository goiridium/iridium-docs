# Troubleshooting
Something's not working? Find the message you got (or what you're seeing) below. Each entry says why it happens and how to fix it, and links to the page that explains more.

Most of these start in your server's log, so keep an eye on it. Iridium logs at the `info` level by default. While you're figuring something out, set [`InternalLogLevel`](getting-started/global_config.md#internal-log-level) to `config.LogLevelDebug`: several of the reasons below are only logged at `debug`.

Not here? Ask in [GitHub Discussions](https://github.com/goiridium/iridium/discussions).

## Starting up

### `app_key and app_encryption_key must be set in config to secure random values`
Or one of these:
* `app_key could not be base64 decoded: ...`
* `app_key is 5 bytes; it signs every session cookie and must be at least 32 random bytes`
* `app_encryption_key is 5 bytes; it must be exactly 32 random bytes`

`NewApp` checks your keys and panics if one is missing, isn't base64, or has the wrong length. They have no defaults. Generate them once:

```sh
openssl rand -base64 64 # AppKey
openssl rand -base64 32 # AppEncryptionKey
```

and load them from the environment (`cfg.AppKey = os.Getenv("APP_KEY")`). A `could not be base64 decoded` usually means a stray quote or space made it into the value, or the variable isn't set where the app runs.

Keep your keys the same across restarts and instances: new keys sign every user out, and break every form that's open. See [Keys](getting-started/global_config.md#keys).

### `pattern "..." conflicts with pattern "..."`
```text
panic: pattern "POST /accounts/actions/table/actions/{iridiumRow}/ping" (registered at ...) conflicts with
pattern "POST /accounts/actions/table/actions/{iridiumRow}/ping" (registered at ...)
```

That's Go's `http.ServeMux` refusing to register the same route twice. Iridium builds routes from names, so this means two things got the same name in the same place:
* Two actions with the same name on one table or page. The last part of the pattern (`ping`) is the action's name. See [actions routing](actions/index.md#routing).
* Two pages or resources with the same name (or slug) in one panel, or two panels on the same [path](panels/index.md#path).

Rename one of them.

### `the route "..." names {id} twice` {#the-route-names-id-twice}
A record page nested beneath another record's page has both records in its route, so one of them needs a name of its own: `RecordParam("order")` on a record page, or `{order}` in the slug of any other page. See [nested pages](pages/common_methods.md#nested-pages).

Up to v0.4.0-alpha.2, a table on a page at `{id}` stops your app the same way, as the table's own routes name its row `{id}`, and the message is Go's: `duplicate wildcard name "id"`. Give the page's record another name there too.

### `action "..." opens a form for X from a record of Y, and the form sets no operation`
The form would load, and save over, the `X` that happens to have the ID of the `Y`. Set `Operation("create")` on the form to add a new `X`, or `Operation("edit")` if both structs are the same record.
See [a form for another model](tables/actions/row_actions.md#a-form-for-another-model).

### `iridium: localhost:3333 is already in use (AppHost/AppPort)`
Something else (often another copy of your app) is using the port. Stop it, or change [`AppPort`](getting-started/global_config.md#app-port).

When `AppEnv` is `config.EnvDevelopment` or `config.EnvTest`, Iridium tries the next port instead (up to 10 ports), and says so in the startup banner:

```text
Front-end: http://localhost:3334 due to port 3333 not being available
```

It tries ten ports before giving up with `iridium: ports 3333 to 3342 on localhost are all in use`. In production it never moves: your proxy only knows the one port. See [Environment](getting-started/global_config.md#environment).

### `table model "X" has no exported ID field`
Tables need an exported `ID` (or `Id`) field on your model, to tell rows apart. Embed `gorm.Model`, or add an `ID` field. If your key has another name in the database, a tag keeps that name: ``ID string `gorm:"primaryKey;column:code"` ``. `GetID` and `SetID` methods don't replace the field. See [IDs](drivers/data/index.md#ids).

### `Model X has an interface field at X.Y` {#model-x-has-an-interface-field}
Iridium turns your model into form values, and can't tell what an interface field holds, so it panics the first time you build a form, table or page for the model. Tag the field `form:"-"`, and Iridium skips it. If your form shows it, map it to typed fields yourself.

A `map[string]any` holds interfaces too, so it stops your app the same way. A map type with JSON methods of its own, such as `datatypes.JSONMap`, doesn't: a [text area](forms/components/fields/text_area.md) edits it as its JSON.

`Model X embeds itself at X.Y` comes from the same check: a struct that embeds a pointer to its own type has no end of fields. Give the pointer a field name (`Parent *X`), or tag it `form:"-"`.

### `model X holds itself: X.Y is X again`
A page fails, or shows an error in place of its table, because the record it loaded links back to itself: a category that is its own `Parent`, say. Turning it into form values would never end. Link the two records one way, or tag one of the fields `form:"-"`. See [Relationships that point back](forms/relationships.md#relationships-that-point-back).

Models that only *can* link back to themselves, like `Book.Reviews []Review` and `Review.Book *Book`, are fine. (Up to v0.4.0-alpha.2, they stopped your app with `Model X has a self-referential shape`.)

### Other panics while building your app
Iridium panics on purpose when a misconfiguration would only break later, so you find it before your users do. The message says what's wrong, for example:
* combining `ClickURL`, `ClickRecordPage`, `Click`, ... on one [table](tables/index.md),
* a [repeater](forms/components/layouts/repeater.md) inside a repeater,
* anything but a `FormTab` in [FormTabs](forms/components/layouts/tabs.md) (or a `WizardStep` in a [wizard](forms/components/layouts/wizard.md)),
* calling two of `Single()`, `Multiple()` & `Range()` on a [time field](forms/components/fields/time.md).

These panic whatever your `AppEnv`, as your app is built. Iridium's [internal asserts](getting-started/global_config.md#enable-internal-asserts) are different: they only panic in development, and are logged as errors in production.

## Config

### A config change has no effect
Iridium takes your config when you create your app with `iridium.NewApp(cfg)`, which returns an error (`iridium: invalid config: ...`) instead of an app when the config can't run: a missing or short key, a bad cookie prefix. Most settings are read when they're used, so a form, table or panel you built earlier (in a package-level `var`, or an `init`) still gets your [`InputDebounceMs`](getting-started/global_config.md#input-debounce), your app's [name, description & icon](panels/index.md#branding), your [file storage paths](getting-started/global_config.md#file-storage-paths) and a page's [`DefaultScreenSize`](getting-started/global_config.md#default-screen-size). Logging (`EnableInternalLogging`, `InternalLogLevel`) and the key checks aren't: they run in `NewApp`, so changing them afterwards does nothing.

So set up your config, create your app, and then build your panels:

<<< @/sandbox/troubleshooting/troubleshooting.go#order{go}

## Pages & panels

### Visiting `/admin` gives a 404
Your panel has no page at its root, and none in its sidebar that this user may open, so there's nowhere to send them. A page with `NavHidden()`, a page whose `Authorize` refuses the user and a link of your own (`PanelNavLink`) don't count.
Add `example.GetDefaultDashboard()` to your panel's items (or a page of your own with `Route("/")`). See [Dashboard](panels/dashboard.md).

### Pages show up unstyled, with no navigation
Your panel is missing `middleware.Spa`. It's what wraps your pages in the panel (the HTML document, Iridium's CSS & scripts, the navigation); without it each page is a bare fragment. Put it in `PanelMiddleware`:

<<< @/sandbox/troubleshooting/troubleshooting.go#panel{go}

See [middleware](panels/index.md#middleware).

### The panel has no styles behind a proxy
Your proxy forwards the panel's path, but not `/static/assets/` and `/static/registered/`, where Iridium's scripts and styles are. Forward those too: see [under a path of your site](deployment/index.md#under-a-path-of-your-site).

### `panel.Path("/"): a panel needs a path such as "admin"; it can't be mounted at the site root`
You gave your panel `Path("")` or `Path("/")`, so it panics as it's built. That isn't supported: a panel needs a [path](panels/index.md#path) of its own, like `/admin`.

### Buttons and forms do nothing
If you turned on [CSP mode](security.md#csp-mode), your panel needs `middleware.SecurityHeadersCSP` (in place of `SecurityHeaders`). Without its nonce, htmx refuses to run.

### "We encountered an error rendering this component."
A piece of your page failed to render, and Iridium put this in its place so the rest of the page still works. A [widget that fails](widgets/index.md#when-a-widget-fails) shows it too. The log says why, in a `failed:` line:

```text
[ERROR] MustResolveConcreteWithRequest failed: table requires a driver: pass one to table.New/Table, call .Driver(...), or configure .DriverFn(...) to return a driver
[ERROR] MustResolveTypedView failed: can not resolve named view "table::view:base" for type *table.TableInstance with a nil payload
```

Read the **first** one. The `can not resolve named view ... with a nil payload` that follows just means the step before it failed. The usual first lines:
* **`table requires a driver`**: your table has no [driver](drivers/data/index.md), or its `DriverFn` returned `nil`.
See [When something fails](advanced/overriding/index.md#when-something-fails).

### My view (or resolver) override isn't used
Overrides are keyed by name **and** Go types:
* Registered with `RegisterNamedView`, `RegisterStaticView` or `RegisterContextResolver`? Those are registrations, and the last one wins: Iridium registers its own as it starts (and some lazily, when the first field of a type is built), so it can replace yours. Use `bootstrap.OverrideView`, `OverrideStaticView` or `OverrideResolver`: an override wins whenever you make it.
* A resolver, or the view of a column or a tab filter, registered for a slightly different type (another concrete, another context)? That's a separate entry that nothing looks up. (For any other view, [the compiler refuses](advanced/overriding/component_views.md#the-type-has-to-match) another type.) Registering a non-pointer type panics with `Iridium Bootstrap Error: ... requires a POINTER`.

See [Where to register](advanced/overriding/index.md#where-to-register).

### The navigation stays in English after switching language
`middleware.Lang` has to come before `middleware.Spa` in `PanelMiddleware`. `Spa` renders the page around your content itself, so middleware after it only reaches the content. See [Translations](customization/translations.md#per-reader-language).

### My Tailwind classes do nothing
Iridium's stylesheet only contains the classes its own views use. Classes like `text-red-500` need a stylesheet of your own, see [Compiling your own Tailwind CSS](customization/assets.md#compiling-your-own-tailwind-css).

## Forms

### "This form can no longer be continued. Reload it to continue."
Your user gets this as an error toast, and the request fails with a 400.

Iridium keeps each form's state in an encrypted token (with a key derived from your `AppEncryptionKey`) that travels with the form. The token is tied to the browser's session cookie, the signed-in user, the form and its record, and every submit (and every [live](forms/reactivity.md) request) is checked against it, and against the fields the form rendered. When either check fails, Iridium refuses the whole request.

Your log has two lines about it. The `debug` one, shown once you set `InternalLogLevel` to `config.LogLevelDebug`, says why:

```text
[DEBUG] form state rejected request=- form=/contact/form ... stage=complete_submission ... reason=undeclared_control control=Kind ...
[ERROR] form action resolve failed: This form can no longer be continued. Reload it to continue.
```

| `reason=` | What happened |
|---|---|
| `checkpoint_authentication` | The token doesn't belong to this browser (any more). See below. |
| `undeclared_control` | The browser posted an input the form didn't render, like an `<input name="...">` in a custom component or view of yours. `control=` is the input's name. In a [repeater](forms/components/layouts/repeater.md)'s row, a [custom field](forms/components/fields/custom.md)'s input needs the row in its name: `Phones[0].Kind`, not `Kind`. |
| `editable_control_omitted` | A field posted nothing at all, usually a built-in one whose input was removed from the page. (A [custom field](forms/components/fields/custom.md#component) that posts nothing just keeps its value.) |
| `multiple_values` | A single value field posted several values (two inputs of yours with the field's name, say). |
| `changed_non_editable` | A [read-only](forms/components/fields/index.md#readonly) field came back with a different value, changed by a script. |

`checkpoint_authentication` means one of:
* **The session cookie didn't come back.** In production, cookies are `Secure`, so a browser drops them over plain HTTP (browsers make an exception for `localhost`, except Safari). Serve your app over HTTPS, or set `AppEnv` to `config.EnvDevelopment` for local work. See [the next section](#signing-in-sends-me-back-to-the-login-page).
* **Your keys changed** since the form was opened: new keys at a restart, or several instances that don't share the same keys.
* **Someone else signed in** on that browser (in another tab, say) since the form was opened, or it was opened before anyone had signed in. The same user signing in again [carries on with it](authentication/logins/user_auth.md#when-a-session-ends).
* **The form was left open too long:** idle (no live request or submit) for more than `FormStateTokenLifetime` (8 hours), or open for more than `FormStateDraftLifetime` (24 hours) in all.

Reloading the page starts the form over with a fresh token. The other two messages from the same check are `This form holds too much. Shorten or remove some of it and try again.` (the form as a whole went over [`FormStateLimits`](forms/advanced.md#configuration): too many values or rows, or too much text; the log names the limit) and `Form state is unavailable. Contact an administrator.` (a configuration problem, check the log).

### A field stays empty, or its value never reaches my model
* **The field's name must be the Go field's name, exactly**: `FormInput("Name")` for `Name`, case included, and `Customer.Name` for a nested one. Unexported fields and fields tagged `form:"-"` are skipped, and a field with a `form:"other"` tag is named `other` instead (Iridium decodes your model with [go-playground/form](https://github.com/go-playground/form), which reads those tags). A name that doesn't match is an [orphaned name](./forms/index.md#orphaned-names): it saves without an error and the field stays empty.
* **Disabled, hidden and read-only fields are never written to your model.** A read-only field is, once it's also [Dehydrated](forms/components/fields/index.md#dehydrated). See [Disabled](forms/components/fields/index.md#disabled).
* **With GORM**, an edit form's save writes the relationships its fields read, one level deep, but calling `Update` yourself saves only the record's own columns unless you name the relationships. See [Saving related records](drivers/data/gorm.md#saving-related-records).

### "form contains duplicate data paths"
Two fields have the same name at the same level (two `FormInput("Name")` in one schema, say), so Iridium panics when it renders the form. Give each field its own name.

### "This page is out of date. Reload it to continue."
A `POST` came without the token `middleware.CSRF` expects, and got a 403:
* Your own `fetch` calls (or plain HTML forms) have to send the `X-CSRF-Token` header themselves. Iridium only adds it to htmx requests.
* The CSRF cookie was dropped, for the same reasons as the session cookie above (a `Secure` cookie over plain HTTP).
* Someone else signed in, in another tab, or the page was opened before anyone had signed in: signing in replaces the token. Reloading the page fixes it. The same user signing in again gets theirs back.

See [CSRF](security.md#csrf).

## Tables

### `table "..." rendered rows with duplicate IDs`
Two of your rows have the same ID, so selecting, acting on and refreshing rows mixes them up. Make your IDs unique. With the slice driver, check the records you put in the slice yourself (your seed data, or an `append`): the driver hands new records an ID past all of them, but it doesn't change yours. See [Slice IDs](drivers/data/slice.md#ids).

### An action runs against another page's table
```text
[WARN] action "Delete" is registered at /customers/... and at /archive/...: its buttons on both pages post to ...
```

A table or form definition (and its actions) shared between two pages posts to the last page's routes. Build a new one for each page, from a function. See [Creating a new table](tables/index.md#creating-a-new-table). Widgets log a similar warning.

### A text filter finds nothing
Without a query of your own, a text filter only matches the **exact** text. Register a "contains" query on your driver, see [Partial matches](tables/filters/text.md#partial-matches).

### `slicedriver: filter "..." names no exported field of ...`
Or `... is on a time field, which the default filter can't compare`. A table checks its filters against its driver when its routes are registered, so this stops your app in development (and is logged in production). The filter's name isn't a field the driver can filter on by itself: name an exported field, or give the driver a query of its own with `WithFilter`. See [Custom filters](drivers/data/slice.md#custom-filters).

The GORM driver can't see your database at that point, so it only reports time fields, relation paths and names that aren't safe in a query.

## Notifications

### Toasts don't show
The page whose request sent a toast gets it with the response. Every other toast (from another page or user, a goroutine, a job, or a request htmx didn't make) reaches the browser over your panel's [SSE stream](panels/index.md#sse), so it only shows on a page that's listening when it's sent:
* **The tab was hidden.** Iridium closes the stream while a tab is hidden, and toasts sent meanwhile are lost.
* **It's a page with a `ViewFn` of its own.** A [standalone page](pages/index.md#standalone-pages)'s default view listens on its panel's stream. The view your `ViewFn` returns has to wrap its content in `root.StandaloneShell`, inside `root.Root`, to do the same.
* **It's an [external page](pages/index.md#external-pages).** It sits outside every panel, so there's no stream to send to.
* **You run several instances** without sticky sessions. A toast goes to the streams of the instance that sent it. See [Behind a reverse proxy](deployment/index.md#behind-a-reverse-proxy).

See [How notifications reach the browser](notifications/index.md#how-notifications-reach-the-browser).

## Signing in

### Signing in sends me back to the login page
The session cookie isn't coming back:
* **Plain HTTP in production.** With `AppEnv` unset (or `config.EnvProduction`), Iridium's cookies are `Secure`, and browsers only send those over HTTPS. Signing in "works", but the next page has no session. Serve your app over HTTPS ([deployment](deployment/index.md#production-checklist)), or set `AppEnv` to `config.EnvDevelopment` on your machine. Safari doesn't keep `Secure` cookies from `http://localhost` either.
* **Your keys change**, at each restart or between instances. A cookie signed with the old key can't be read, and you'll see `Failed to load session, clearing stale cookie` or `CSRF: session decode error` in your log.
* **Your cookie options don't fit**: a `CookieDomain` or `CookiePath` that doesn't cover your panel. See [Cookie options](getting-started/global_config.md#cookie-options).

### `RequireUserAccount needs the app's guard (config Guard)`
Every page behind `RequireUserAccount` answers with a 500 and this in your log: your config has no guard to say who is signed in. Set `cfg.Guard = sessionguard.New(users)` before `iridium.NewApp(cfg)`. See [Setting the guard](authentication/logins/user_auth.md#setting-the-guard).

### Every page answers 500 with `finding the request's user failed`
Your provider's `FindByID` returned an error. Return `nil, nil` for a user that doesn't exist (map GORM's `gorm.ErrRecordNotFound` to it): an error means the lookup itself failed. See [Finding your users](authentication/logins/user_auth.md#finding-your-users).

### `RequireUserAccount` sends me to a 404
It sends visitors to your panel's `/login`, so your panel needs a login page there. See [Securing your panel](authentication/logins/user_auth.md#securing-your-panel).

## Building

### `Form redeclared in this block`
You generated aliases for two models in one package. The generated names are fixed (`Form`, `Table`, `FieldContext`, ...), so give each model its own package. See [code gen](getting-started/code_gen.md#what-gets-generated).

### The generated aliases don't compile after upgrading Iridium
Run `go generate ./...` again: the aliases are generated against the Iridium version you had at the time. See [Running your code gen](getting-started/code_gen.md#running-your-code-gen).

### My binary is huge
Mostly **generics**: every model you build forms and tables for gets its own copy of Iridium's generic code. That's the price of the type safety, see [Trade-offs](getting-started/index.md#trade-offs). Strip your builds with `go build -ldflags="-s -w"`, and reuse a model where you can rather than declaring a near-copy.

If your own code (or a library) calls `reflect.Value.MethodByName` with a name it only knows at run time, Go's linker has to keep every exported method of every type, which can add tens of megabytes. Build without `-s -w` and run `go tool nm ./yourapp | grep MethodByName` to check. Iridium itself doesn't call it.
