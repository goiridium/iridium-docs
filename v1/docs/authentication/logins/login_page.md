# Customizing your Login Page
Your login page is a regular standalone page: register any page at `<panel>/login` with your panel's `StandalonePages`, in place of Iridium's example page.

<<< @/sandbox/auth/panel.go#panel{go}

<IridiumDemo id="p/auth-login/login" :min-height="520" />

*Sign in with **demo@example.com** / **password**, or get it wrong to see the error.*

:::info The path is fixed
With Iridium's session guard, `RequireUserAccount` always sends signed out users to `<panel>/login`, and `LogoutUser` back there, so your page must be served at `login`. (A [guard of your own](user_auth.md#setting-the-guard) says where its login page is.)
:::

## The page
A [form page](../../pages/index.md#standalone-pages) is a good fit:

<<< @/sandbox/auth/login.go#login-page{go}

* `SkipAuth()` serves the page without your panel's `AuthMiddleware`, so users who aren't signed in can reach it. (`RequireUserAccount` always lets the `login` route through, but any other check you add to `AuthMiddleware` wouldn't.)
* Standalone pages render without the panel's sidebar and top bar. Your panel's `PanelMiddleware` still runs (`Spa` leaves the page as it is), unless you also call `SkipPanel()`.
* `ViewFn` wraps the form in your own document.

## Signing in
The form's action passes what the user typed to `ctx.LoginUser(identifier, password)`:

<<< @/sandbox/auth/login.go#login-form{go}

`LoginUser` signs in through your app's guard: `sessionguard` finds the account through your provider's `FindByIdentifier`, checks the password against its hash, and writes the [session cookie](user_auth.md#sessions). It returns:
* the user, when the password matches,
* `ErrInvalidCredentials` for an unknown identifier and a wrong password alike, so the answer doesn't reveal which accounts exist,
* `ErrTooManyAttempts` when [login throttling](#login-throttling) refuses the attempt,
* `guard.ErrNoPasswordSignIn` when your app's guard doesn't sign in with passwords,
* any other error (writing the cookie, say) as it is. Return it from your action, rather than showing it as a wrong password.

Every call takes at least half a second, whatever the outcome, so its timing reveals as little as possible about the account. Signing in also starts a new session, and replaces the visitor's anonymous session and CSRF token. Someone who signs in again, with nobody else in between, gets back the ones they had, so the forms they left open in other tabs [still save](user_auth.md#when-a-session-ends).

After a refused sign-in, the form stays as it was (`RerenderAfterSubmit`), so a user who mistyped their password keeps their email. The `login-refused` event empties the password and puts the cursor in it: `ctx.Trigger` sends it, and the `Password` field listens for it with an [attribute](../../advanced/attributes.md#server-to-client).

[`Autocomplete`](../../forms/components/fields/text.md#autocomplete) names each field for browsers and password managers, so they fill in the right account: `username` for what your users sign in with, even when that's an email address, and `current-password`.

Once signed in, send the user on. A guest `RequireUserAccount` sent here came with the page they asked for (`/admin/login?return=...`): `ctx.ReturnPage()` gives it back, when there is one inside your panel, for `ctx.HardRedirectRaw(page)`. Otherwise `ctx.HardRedirect("/")` is a full page load of your panel's home page (the path is relative to the panel).

## The view
`ViewFn` returns the whole document:

<<< @/sandbox/auth/views.templ#login-templ{templ}

`root.Root()` (from `github.com/goiridium/iridium/view/root`) adds Iridium's `<html>`, `<head>`, scripts and styles around your content. `root.StandaloneShell()` gives your page what the panel gives its own pages: the `#content` element a form reloads after a submit, and the notification stream, for toasts the page's own requests didn't send.

Two lines tell people what they'd otherwise have to guess:
* `ctxkeys.SessionEnded` (from `github.com/goiridium/iridium/core/context/ctxkeys`) is true on the request's context when someone is asked to log in because their session ran out, and not when they signed out themselves.
* A script sends the form, so nobody can log in with JavaScript turned off. The `<noscript>` line says so.

Iridium's example page has both.

## Login Throttling
Outside development, `LoginUser` counts failed sign-ins in memory and refuses further ones once a limit is reached, with `ErrTooManyAttempts`. It refuses before checking any password, the same way for accounts that exist and ones that don't.

| `config.LoginThrottle` | Default | Counts |
|---|---|---|
| `MaxFailures` | 5 | one identifier from one client address. A successful sign-in clears it. |
| `MaxFailuresPerIdentifier` | 50 | one identifier from every address |
| `MaxFailuresPerAddress` | 100 | one client address, every identifier |
| `Window` | 15 minutes | how long a failure counts |
| `BlockDuration` | 15 minutes | how long a reached limit refuses sign-ins |
| `MaxEntries` | 10000 | identifiers, addresses and pairs tracked at once |
| `MaxConcurrentChecks` | `GOMAXPROCS` | password checks running at once (others wait up to 10 seconds) |

A setting left at zero takes its default, and a negative limit turns it off. `Disabled: true` turns the failure limits off (but not `MaxConcurrentChecks`):

<<< @/sandbox/auth/security.go#throttle{go}

A few things to keep in mind:
* Throttling is off when [`AppEnv`](../../getting-started/global_config.md#environment) is a development value, so you're never locked out while working locally.
* `MaxFailuresPerIdentifier` stops someone guessing one account's password from many addresses. When it's reached, that account can't sign in from anywhere until the block ends, so anyone able to send 50 failures can lock an account out for a while. Raise it, or turn it off, if that matters more to you.
* The counts live in your process's memory: they start over when your app restarts, and each instance behind a load balancer counts on its own. If you need more, put your own (shared) rate limiting in front of your login page's route.
* Behind a reverse proxy or load balancer, every request comes from the proxy, so all your users would share one address. List your proxies in [`TrustedProxies`](../../getting-started/global_config.md#trusted-proxies): requests from them are counted against the rightmost `X-Forwarded-For` address that isn't itself a trusted proxy.
* An IPv6 client is counted by its `/64`.
* A sign-in can also get `ErrTooManyAttempts` when the server is too busy checking other passwords (`MaxConcurrentChecks`) to take it within 10 seconds.

*The demo above runs with production settings: get the password wrong five times and it locks you out for 15 minutes (or until your browser restarts the docs' service worker).*
