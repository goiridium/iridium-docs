# Testing
An Iridium app is just an `http.Handler`, so we test it like any other Go web app: with `net/http/httptest` and `go test`. No browser, no running server.

Every test on this page is real and passes. They live in [`sandbox/testguide`](https://github.com/goiridium/iridium-docs/tree/main/sandbox/testguide) if you want the whole files.

## Build the app in a function
The trick is to build your app in a function that both `main` and your tests call. Tests then hand it a test config and an in-memory driver. It returns `iridium.NewApp`'s error, and wraps the mux in `app.Middleware`, which gives every request the app (`app.Serve` does that for you; a handler served any other way, like a test's, needs it):

<<< @/sandbox/testguide/app.go#app{go}

Your `main` passes it the real config, with its [guard](./authentication/logins/user_auth.md#setting-the-guard), and driver:

<<< @/sandbox/testguide/app.go#main{go}

The app we'll test is one book resource. Its create form tidies the book up, refuses a duplicate title, and warns live about a year in the future:

<<< @/sandbox/testguide/app.go#resource{go}

## A test config
<<< @/sandbox/testguide/helpers_test.go#config{go}

* `AppEnv` is `config.EnvTest`, a [development value](./getting-started/global_config.md#environment). [Internal asserts](./getting-started/global_config.md#enable-internal-asserts) panic, which is what you want in a test: a misconfigured form or table fails loudly instead of being logged. The [login throttle](./getting-started/global_config.md#login-throttle) is off too.
* The keys are fixed and fake. They only need the right size: at least 32 bytes for `AppKey`, exactly 32 for `AppEncryptionKey`. Never put your real keys in a test.
* Logging is off to keep the output clean. When a test fails and you can't tell why, turn it back on (`EnableInternalLogging = true`, `InternalLogLevel = config.LogLevelDebug`): Iridium logs why it refused a request.
* `TimeZone` is pinned so time fields render the same on your machine and in CI.

## A tiny browser
Pages are just a GET away, but forms take a little more. Iridium binds each rendered form to the visitor's session, and `CSRF` wants its token back on every POST. So we wrap `httptest.NewServer` in a small helper that keeps cookies and the CSRF token, the way a browser and Iridium's JS do:

<<< @/sandbox/testguide/helpers_test.go#browser{go}

`CSRF` sends the session's token in an `X-CSRF-Token` header on every response, so we pick it up there. If your panel doesn't mount `CSRF`, the header is never set.

## Testing a page
With that, testing a page is a GET and a look at the HTML:

<<< @/sandbox/testguide/app_test.go#list{go}

Each test builds its own app with its own rows, so tests never see each other's data. `newApp` is a small helper that builds one on the test config, with the guard the test asks for:

<<< @/sandbox/testguide/helpers_test.go#new-app{go}

## Signed-in pages
Behind `RequireUserAccount`, a request without a session is sent to the login page. Rather than sign in through the login form in every test, give the test's config a guard of its own. Who is signed in is the guard's to say (`cfg.Guard`): `main` uses `sessionguard`, and tests a guard (a `guard.Guard`, from `github.com/goiridium/iridium/core/auth/guard`) that names the user outright, keeping the panel's real `RequireUserAccount`:

<<< @/sandbox/testguide/helpers_test.go#signed-in{go}

Your pages, menus and access checks then see `u` through `ctx.User()` and `ctx.UserAs`, so one test per role shows what each can open. The tests on this page pass `signedInAs{editor}`.

To check the panel really is protected, use the real guard with nobody signed in and look for the redirect:

<<< @/sandbox/testguide/app_test.go#signed-out{go}

The login page itself still needs a test of its own, through its form.

## Submitting forms
Here's what a browser sends when someone submits an Iridium form:

* It posts to the form's action route: `<page>/form/action?feid=<form id>`. The rendered `<form>` has it in its `hx-post`.
* It sends every field, plus a hidden `_iridium_state`: the form's state, sealed with your keys and bound to the session, the form and the record. Send it back untouched.
* htmx adds `HX-Request: true` and `HX-Current-URL` (the page's URL, which Iridium uses to reload or redirect). Iridium's JS also sends `_iridium_meta` (which fields were touched, repeater moves), but that one is optional, so we leave it out.

So `submit` opens the page, reads the form, changes the fields you name and posts the rest as rendered. `live` does the same against `<page>/form/live`, with an `X-Iridium-Field` header naming the field that changed, just like a [live field](./forms/reactivity.md#live) does:

<<< @/sandbox/testguide/helpers_test.go#submit{go}

::: details Reading the form
No HTML parser needed: Iridium's markup is regular enough for a few regular expressions. If you'd rather use [`golang.org/x/net/html`](https://pkg.go.dev/golang.org/x/net/html), go for it.

<<< @/sandbox/testguide/helpers_test.go#form{go}
:::

### Saving a record
Submit the create form, then check the response and the rows the slice driver saved into:

<<< @/sandbox/testguide/app_test.go#create{go}

### Validation errors
A form that fails validation answers `422` (with an `X-Iridium-Validation: true` header) and re-renders with the messages under each field:

<<< @/sandbox/testguide/app_test.go#invalid{go}

`ctx.Halt` in an action answers `422` too, with an `X-Iridium-Halt: true` header so you can tell it from a validation failure. Its message is a toast, which the response carries encoded in its last comment, for Iridium's script to show. Assert on the header and on what didn't happen, and test the message with the logic itself ([below](#testing-your-logic)):

<<< @/sandbox/testguide/app_test.go#halt{go}

### Live fields
`ctx.Fail` in a live callback works the same way: a `422`, with the message under the field.

<<< @/sandbox/testguide/app_test.go#live{go}

### When a post comes back 400 or 403
* **403**: the CSRF token is missing or wrong. Did the test GET a page before posting?
* **400**: Iridium refused the submission itself: `_iridium_state` is missing or from another session, or the post has a field the form didn't render (or changed one it rendered read-only), or it's a submit or live update of a `view` form. Iridium logs which one when logging is on.

## Testing your logic
Most of what's worth testing is your own code, not Iridium's. Keep it out of your callbacks, in functions that take what they need:

<<< @/sandbox/testguide/app.go#logic{go}

Then test it straight against a driver, no requests involved. You can call the driver yourself too, to check what was stored:

<<< @/sandbox/testguide/logic_test.go#logic{go}

The slice driver is handy here even when your app runs on GORM: anything that takes a `driver.IDriver[T]` takes either.

## Testing a custom driver
If you wrote your own [driver](./drivers/data/custom.md), run it through Iridium's own behavioural suite in `core/driver/drivertest`:

<<< @/sandbox/drivers/mapdriver_test.go#conformance{go}

`drivertest.RunScopedSuite` covers drivers that scope records. See [Testing your driver](./drivers/data/custom.md#testing-your-driver) for what the suites check.

## In a browser
The tests above check what the server sends, not what the page does with it: modals opening, a repeater's drag and drop, toasts. For that, run your app and drive it with a browser tool like [Playwright](https://playwright.dev). Iridium tests itself that way too.

Find things by their role and name, as your users do. A menu's items are `menuitem`s, and a [confirmation](./actions/index.md#requires-confirmation) is a dialog named by its title, whose button says the action's label. Here's a test deleting Ada from a table:

```js
await page.getByRole('row', { name: 'Ada' }).getByRole('button', { name: 'Row actions' }).click();
await page.getByRole('menuitem', { name: 'Delete' }).click();
await page.getByRole('dialog', { name: 'Delete?' }).getByRole('button', { name: 'Delete' }).click();
```

A field's input and a table's search box, filters and page size select also have ids that stay the same: see [fields](./forms/components/fields/index.md#element-ids) and [tables](./tables/index.md#element-ids).

## Tips
* **Run with `-race`.** `go test -race ./...` catches the data races a server hides until it's busy.
* **Give each test an app of its own.** It's fast, and each app keeps its own config, sessions and broker, so `t.Parallel()` works too. What the whole process shares is the logger's level and [asserts](./other/logger.md#assert), and what you register at startup (views, assets, translations): set those up once, in `TestMain`.
* **Pin the time zone.** Set `TimeZone` in the test config, and run with `TZ=UTC go test ./...` if your own code uses `time.Local`.
