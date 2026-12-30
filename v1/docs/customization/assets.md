# Asset management
Iridium has a shared asset system that lets your application (or a plugin) register CSS and JavaScript files, and a favicon, which Iridium then **serves** and **injects into the `<head>`** of every page, with the [CSP](#content-security-policy) nonce applied for you.

This is how you ship the JS/CSS your custom templ components need, a favicon, or a compiled Tailwind stylesheet.

:::info There's no build step
Go embeds your files at compile time, so you register an `fs.FS` (normally a `//go:embed`) and Iridium serves the bytes straight from it. Your whole app, assets included, still ships as a single binary.
:::

## Where to register
Register your assets during start up, **before your app starts serving**:

<<< @/sandbox/customization/assets.go#embed{go}

<<< @/sandbox/customization/assets.go#main{go}

That's it. `app.css` and `app.js` now load in the `<head>` of every page, and your favicon is served at `/favicon.ico`.

Each asset has an **id**, unique within its [package](#assets-for-a-plugin) & kind (CSS or JS), which becomes its served file name. Registering the same package, kind & id twice keeps the first one (and logs a warning).

:::tip
Our live examples use this exact mechanism: the docs' blue accent is a stylesheet the sandbox registers in its `main.go`.
:::

## CSS
`asset.CSS` serves a stylesheet from your file system at `/static/registered/app/<id>.css`. `asset.CSSURL` links an external stylesheet (a CDN, say) without serving it.

<<< @/sandbox/customization/assets.go#css{go}

## JavaScript
`asset.JS` & `asset.JSURL` work the same way for scripts. `Module()` and `Defer()` add `type="module"` / `defer` to the tag, and `Attr` adds any other attribute (`integrity`, `crossorigin`, `data-*`, ...) to a CSS or JS tag.

<<< @/sandbox/customization/assets.go#js{go}

### Alpine components
Alpine starts once the page's scripts have run, whether a script is plain, `Module()` or `Defer()`. Add your components when Alpine fires `alpine:init`:

```js
document.addEventListener('alpine:init', () => {
    Alpine.data('counter', () => ({
        count: 0,
        add() { this.count++ },
    }));
});
```

The panel is hidden until Alpine has started. A script that measures or draws in the page does it after that, on `DOMContentLoaded`:

```js
document.addEventListener('DOMContentLoaded', () => {
    drawMap(document.getElementById('map'));
});
```

A script that's still loading after three seconds (from a slow CDN, say) no longer holds the page up.

Iridium's bundle has Alpine's Collapse, Focus and Sort plugins, and an `x-anchor` of its own in place of the [Anchor](https://alpinejs.dev/plugins/anchor) plugin, with the same modifiers and the same `$anchor`. It differs in one thing: a popup that fits on neither side of its trigger moves over the trigger when that shows it whole, unless you add `.noflip`.

For another of Alpine's plugins, such as [Persist](https://alpinejs.dev/plugins/persist), register the CDN script from its page: it adds itself on `alpine:init`.

## Assets for a plugin
If you're writing a plugin, namespace your assets with `Package` so your ids never clash with the host app's or another plugin's. Without one, assets belong to the `app` package.

<<< @/sandbox/customization/assets.go#plugin{go}

These are served under `/static/registered/acme/blog/...`.

## Loading on request
By default every registered asset loads on every page. Mark heavy or page-specific assets with `LoadedOnRequest` and they're served, but **not** added to the `<head>`:

<<< @/sandbox/customization/assets.go#lazy{go}

Then link them where you need them. `asset.StyleHref(id, pkg...)` and `asset.ScriptSrc(id, pkg...)` return an asset's served URL (an empty string when it isn't registered):

<<< @/sandbox/customization/assets.templ#lazy-templ{templ}

## Per-request head tags
The registry above is static: the same tags on every page. `asset.RegisterHead` adds a function that runs on **every** render with the request's context, so it can read the signed in user, their [locale](./translations.md), a cookie, etc. Return `nil` to add nothing to that request. These run after the registered assets, so they can override their styles.

<<< @/sandbox/customization/assets.go#head{go}

<<< @/sandbox/customization/assets.templ#stylesheet{templ}

Anything inline you render here (a `<style>` or `<script>`) needs the nonce, as above. See [CSP](#content-security-policy).

## CSS variables
Expose backend values to your CSS as `:root` custom properties:

<<< @/sandbox/customization/assets.go#css-vars{go}

```css
.btn-brand { background: var(--brand-color); }
body       { background-image: var(--background-image); }
```

They're rendered into a `<style>:root{ ... }</style>` block in the `<head>`. A name that isn't a valid custom property name (letters, digits, `-` and `_`) is skipped with a warning.

## Favicon
`asset.Favicon` serves your icon at `/favicon.ico` and links it in the `<head>`; `asset.FaviconURL` only links it. Without a registered file, Iridium leaves `/favicon.ico` alone, so your app can serve its own there.

<<< @/sandbox/customization/assets.go#favicon{go}

## Other files
For anything else your app needs at a fixed URL (`robots.txt`, a web app manifest, a service worker, `.well-known` files), `asset.File` serves an embedded file at exactly the URL you give it, without adding anything to the `<head>`. The content type comes from the file's extension; override it with `ContentType`, and add response headers with `Header`.

<<< @/sandbox/customization/assets.go#file{go}

To also link it from the `<head>` (e.g. `<link rel="manifest">`), use [`RegisterHead`](#per-request-head-tags) or the [`RootTags`](../getting-started/global_config.md#root-tags) config.

:::info Caching
Each registered file gets a version from its content, and the URLs Iridium links (`StyleHref`, `ScriptSrc`, the `<head>` tags, the theme list) end in `?v=<hash>`. A URL with the current version is cached for a year: a changed file gets a new version, so a deploy still reaches browsers on their next page load.
The plain path without `?v=` is cached for an hour in production, and not at all while `AppEnv` is a development value.

Link your files with `StyleHref`/`ScriptSrc` rather than writing their paths by hand, so the version is on the URL.

Pages that were open before a deploy [move to the new files](../deployment/index.md#shipping-a-new-version) too.
:::

## Themes
A theme is just a stylesheet, so you can register one like any other asset. Iridium also lets you register several and switch between them in the browser. See [Themes](./themes.md).

## Custom templ components with their own JS/CSS
A templ component doesn't bundle assets. Register the component's CSS/JS once at boot (as in [Where to register](#where-to-register)), then write the component normally. The stylesheet and script are already in every page's `<head>`, so the component just renders its markup. Use [Loading on request](#loading-on-request) when only a few pages need them.

:::tip Alpine components in live markup
Live form updates and live table refreshes morph the new markup onto the page, so an Alpine component keeps its state and an input keeps its focus. Render the same `x-data` on an element every time: Alpine sets a component up once, and an element that gains or loses `x-data` between renders is replaced rather than morphed.

A replaced element loses its focus and whatever the user typed into it. So when a component is only needed some of the time, render an empty `x-data` rather than none.
:::

## Content Security Policy
Iridium sends no Content-Security-Policy by itself: the policy, and the per-request nonce, come from `middleware.SecurityHeadersCSP`, which [CSP Mode](../security.md#csp-mode) needs.

* **Registered assets are handled for you.** Every `<link>`/`<script>` the asset system adds gets the request's nonce, and is served from your own origin, so it satisfies the policy. So do the `RegisterCSSVariables` block and `<script>`/`<style>` tags in `RootTags`.
* **Inline scripts and styles in your own templ components are not.** Add `nonce={ csp.Nonce(ctx) }` (from `github.com/goiridium/iridium/core/security/csp`) yourself, or they're blocked. Prefer registering a real `.js` file over an inline script.
* **External origins** (`CSSURL`/`JSURL`) must be allowed by the policy's `script-src`/`style-src`, which means sending your own policy. Self-hosting with `asset.CSS`/`asset.JS` avoids this.

## Compiling your own Tailwind CSS
Iridium ships its styles pre-compiled (`iridium.css`, plus its colour tokens in `ir-theme.css`), and that file only contains the utility classes Iridium's own views use. If you want Tailwind classes in **your** components, build your own stylesheet and register it. Iridium doesn't run Tailwind for you.

Iridium is built with Tailwind 4. Point Tailwind at your templ files (and the generated Go, which covers class strings), map Iridium's [theme tokens](./themes.md#theme-variables) to colours so `bg-primary` & co. follow the theme, and make `dark:` follow Iridium's dark mode:

```css
/* assets/app.css */
@import "tailwindcss";

@source "../**/*.templ";
@source "../**/*_templ.go";

@custom-variant dark (&:is(.dark *));

@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-muted-foreground: var(--muted-foreground);
  --color-destructive: var(--destructive);
  --color-border: var(--border);
  /* ...any other token you use */
}
```

Install Tailwind's CLI and build it:

```bash
npm install --save-dev tailwindcss @tailwindcss/cli
npx @tailwindcss/cli -i ./assets/app.css -o ./assets/app.build.css --minify
```

Then embed and register the **compiled** output (`asset.CSS("app", appAssets, "assets/app.build.css")`). Anything using `@theme`, `@apply` or other Tailwind directives must be compiled before you register it.

### Notes for plugin authors
* **Don't ship a pre-built Tailwind file from a plugin** unless you have to. Tailwind output is specific to each app's class usage. Ship your templ files and tell users to add them to their `@source` list so their build picks up your classes.
  A Go module's files live in the module cache, outside the app, so that `@source` line usually points at a vendored copy (`go mod vendor`).
* The exception: if your plugin uses classes the host app's build would never see (e.g. classes only present in compiled Go strings the user can't point at), compile and register a stylesheet in the plugin instead.

## Reference

| Function | Purpose |
| --- | --- |
| `asset.CSS(id, fsys, path)` | A served stylesheet |
| `asset.CSSURL(id, url)` | An external stylesheet (linked only) |
| `asset.JS(id, fsys, path)` | A served script |
| `asset.JSURL(id, url)` | An external script (linked only) |
| `.Package(name)` | Namespace the asset (plugins) |
| `.Module()` / `.Defer()` | `type="module"` / `defer` on a script |
| `.Attr(k, v)` | Extra tag attribute (`integrity`, `crossorigin`, ...) |
| `.LoadedOnRequest()` | Serve it, but don't add it to the `<head>` |
| `.Theme(name)` / `.DefaultTheme()` | A [switchable theme](./themes.md#switchable-themes) |
| `asset.Register(...)` | Add assets to the registry |
| `asset.RegisterHead(fn)` | Per-request `<head>` markup |
| `asset.RegisterCSSVariables(map)` | `:root` CSS variables |
| `asset.Favicon(fsys, path)` / `asset.FaviconURL(url)` | A favicon |
| `asset.File(url, fsys, path)` | Any file at a fixed URL |
| `asset.StyleHref(id, pkg...)` / `asset.ScriptSrc(id, pkg...)` | An asset's served URL |
