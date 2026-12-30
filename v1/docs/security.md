# Security
Securing your Iridium app is up to you: Iridium mounts no middleware and doesn't make anyone sign in until you set it up. And because htmx and Alpine.js run code from HTML attributes, your own markup can open holes if you don't know how they handle it.

Read this page before you deploy your Iridium application, and again when you start writing custom components or plugins.

## Secure Middleware
Iridium doesn't mount any middleware by itself: your panels get what you give them. This is the stack we recommend (the [iridium CLI](./getting-started/first_steps/cli.md)'s admin panel starts with most of it):

<<< @/sandbox/auth/security.go#middleware{go}

Our middleware is fairly tight, and could be too tight for your application's requirements. We don't provide many hooks to change it: instead, read through and fork our implementations (in `github.com/goiridium/iridium/network/middleware`), then register your variants with your panels.

See [panel middleware](./panels/index.md#middleware) for the order the tiers run in.

### Secure Headers
`middleware.SecurityHeaders` sends, on every response:
* `X-Frame-Options: SAMEORIGIN`: only your own site can frame your panel (against clickjacking),
* `X-Content-Type-Options: nosniff`,
* `X-XSS-Protection: 0` (turns off legacy browser XSS filters),
* `Referrer-Policy: strict-origin-when-cross-origin`,
* `Cross-Origin-Opener-Policy: same-origin`,
* `Permissions-Policy: camera=(), microphone=(), geolocation=()`,
* `Strict-Transport-Security` in production (see [`StrictTransportSecurity`](./getting-started/global_config.md#strict-transport-security)).

It sends no `Content-Security-Policy`: that's `SecurityHeadersCSP`'s job, see [CSP mode](#csp-mode).

### CSRF
`middleware.CSRF` gives each browser a random token (kept in a signed, encrypted cookie) and refuses, with a 403, any request other than a `GET`, `HEAD`, `OPTIONS` or `TRACE` that doesn't carry it in an `X-CSRF-Token` header.
Iridium's pages put the token in a `<meta name="csrf-token">` tag, and add the header to every htmx request to your own origin, so your forms and actions are covered.

* Your own `fetch` calls must send the header themselves (read the token from the meta tag). Plain HTML forms can't send headers, so post them with htmx.
* `GET` (and `HEAD`, `OPTIONS`, `TRACE`) requests aren't checked, so never change anything in a `GET` handler (in a page's `CustomRoutes`, say).
* The token is replaced when a user signs in and out. A page still open from before that is refused, and tells its user "This page is out of date. Reload it to continue."

### CORS
`middleware.CORS` allows cross-origin requests (with credentials) from the origins listed in [`AllowedOrigins`](./getting-started/global_config.md#allowed-origins), and from nowhere else. `null` is never allowed. Only add it if another site really needs to call your panel.

### Max Payloads
`middleware.MaxRequestBodySize` refuses request bodies over [`MaxMultiPartFormSizeBytes`](./getting-started/global_config.md#max-multipart-form-size) (32 MB by default) with a 413, and stops reading a body that lies about its size once it reaches that limit.

Iridium's own forms, uploads and actions stop at that limit with a 413 too, with or without the middleware. A URL-encoded body (how a form without files is usually posted) stops at 10 MB, or at your limit if it's lower. If your app takes larger uploads, raise `MaxMultiPartFormSizeBytes`.

### Panic Recovery
`middleware.Recovery` turns a panic into a logged 500, whose message says nothing of the panic. If part of the response has already been sent, it closes the connection instead, so the client sees a failed request rather than a garbled page. Put it first.

With [`ErrorPages`](./panels/index.md#middleware) in your `PanelMiddleware`, a page that panics shows the panel's 500 page, and `Recovery` handles the panics `ErrorPages` can't.

### Require User Account
`middleware.RequireUserAccount` sends anyone who isn't signed in to your panel's login page. See [authentication](./authentication/logins/user_auth.md#securing-your-panel).

## CSP Mode
Iridium ships with the standard [Alpine.js](https://alpinejs.dev) build by default.
This reduces the barrier to working with Iridium's [attribute system](./advanced/attributes.md), as you can directly inline complex
statements, rather than being required to register custom Alpine data components to do complicated work.

If your application requires a strict Content Security Policy, or you want to reduce your attack surface with a single flag, you can enable
[CSP mode](./getting-started/global_config.md#csp-mode) in your global config:

<<< @/sandbox/auth/security.go#csp{go}

This will:
- swap Alpine.js for Alpine's [CSP build](https://alpinejs.dev/advanced/csp), which doesn't evaluate expressions with `eval`,
- load htmx's CSP extension: htmx attributes only work on elements carrying the page's nonce,
- have `SecurityHeadersCSP` send a policy without `'unsafe-eval'`: scripts and styles must come from your own site or carry the page's nonce.
  Images (`data:` URLs aside), fonts and `fetch` calls are limited to your own site too. Inline `style` attributes are still allowed.

So under CSP mode, avatars from another host, Google Fonts and calls to outside APIs are blocked, unless you send a policy of your own that allows them.

:::warning
CSP mode needs `middleware.SecurityHeadersCSP` on your panel, in place of `SecurityHeaders`: it creates each request's nonce and sends the policy. Without it, htmx refuses to run and nothing in your panel responds.

Certain Alpine expressions **will no longer work**, in both the attribute system and your custom templ components: template literals, globals (`window`, `document`, `JSON`, ...), `new`, arrow functions, `?.` and `??`, DOM calls that write markup or attributes (`setAttribute`, `appendChild`, ...), and assigning to a DOM object's property (`$el.textContent = ...`).
Such behaviour must instead be registered with `Alpine.data()` in a registered script. Your own inline `<script>` and `<style>` tags need the page's nonce, and hand-written htmx elements need `csp.HTMXNonceAttrs(ctx)`.

Give each of those elements its own nonce, as `hx-nonce:inherited` is ignored. htmx runs the script in its attributes (`js:` values, `hx-on` handlers and trigger filters) only as your server wrote it, so write it in the attribute itself instead of binding it with Alpine. Binding a URL or JSON (`:hx-post`, `:hx-vals`) works.
An Alpine expression can't read an htmx event's `$event.detail.ctx` either: pass `$event` to a method of your `Alpine.data()` component, and read it there.

htmx runs the `<script>` tags in the HTML it swaps in. Under CSP mode they only run if they come from your own site or carry the page's nonce, so never serve user uploads as JavaScript from your own domain.

If you heavily rely on the attribute system for scripting, or have heavy inline scripting in your custom components,
CSP mode may not be suitable for your use case. See [assets](./customization/assets.md#content-security-policy) for the details.
:::

:::info CSP is not a silver bullet
CSP mode meaningfully reduces your XSS attack surface, but it is not a complete defence on its own.
You should still sanitize user input, avoid `@templ.Raw()` with untrusted content, and follow
general web security best practices alongside it.
:::

Whatever the mode, Iridium configures htmx to only send requests to your own origin.

## Keys & Sessions
Your [`AppKey`](./getting-started/global_config.md#app-key) signs Iridium's session and CSRF cookies, and [`AppEncryptionKey`](./getting-started/global_config.md#app-encryption-key) encrypts them. Anyone who has them can sign in as any of your users. Keep them out of source control, and load them from your environment:

<<< @/sandbox/auth/security.go#keys{go}

Leave [`AppEnv`](./getting-started/global_config.md#environment) unset (or set it to `config.EnvProduction`) when you deploy: development values send cookies without `Secure`, turn login throttling off, and more.

Sign-ins are protected against password guessing with [login throttling](./authentication/logins/login_page.md#login-throttling). Behind a proxy or load balancer, set [`TrustedProxies`](./getting-started/global_config.md#trusted-proxies) so it counts your users rather than your proxy.

## Logging Users out
Use the base context's `LogoutUser` method to log users out. It clears the session cookie in that browser, replaces the CSRF token, and (for an htmx request) clears what the panel saved in the browser for the user, like each table's search and filters. The browser's other tabs stop receiving the user's notifications and live updates.

It doesn't revoke the session: sessions live only in the cookie, so a copy of it taken earlier keeps working until it expires. Keep [`SessionMaxAge`](./getting-started/global_config.md#session-lifetime) short, and rotate your `AppKey` to sign everyone out after a suspected leak. See [signing out](./authentication/logins/user_auth.md#signing-out).

## Recommended Reading
* htmx's security section. [Link](https://htmx.org/docs/#security)
* Alpine.js CSP docs. [Link](https://alpinejs.dev/advanced/csp)
* Web Security Basics with htmx - Alexander Petros. [Link](https://htmx.org/essays/web-security-basics-with-htmx/)

## Reporting Security Vulnerabilities
Did you find a vulnerability? Please report it privately to the maintainers through GitHub's private vulnerability reporting, on the [Iridium repository's Security tab](https://github.com/goiridium/iridium/security), rather than in a public issue.
* Please don't share your findings publicly until we've released a fix.
* Tell us how you found the issue and how we can reproduce it.
