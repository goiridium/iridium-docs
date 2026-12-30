# Panels
Panels are the staging ground for related resources & pages under a shared route.

They are the top level structure of your application, & allow you to customize route information, middleware, authentication, navigation, themes, etc. that are inherited by everything registered on them.

You can have multiple panels per application with different configurations, allowing you to, for example, have a designated area for administrators, and another for your users.

## Defining a panel
We recommend defining each panel in its own go file. A panel is created with `panel.New`, which takes the `*http.ServeMux` your app serves:

<<< @/sandbox/panels/panel.go#basic{go}

<IridiumDemo id="p/panels-basic" :min-height="520" />

*This is the whole panel: click around. The examples on this page run inside the docs, so their URLs start with `/sandbox/p/...` instead of `/admin`.*

Panels then need to be registered with your app, which registers all of their routes on the mux:

```go
app, err := iridium.NewApp(cfg)
if err != nil {
    log.Fatal(err)
}
mux := http.NewServeMux()
err = app.RegisterPanels(panels.NewAdminPanel(mux)).Serve(mux)
```

See [manual setup](../getting-started/first_steps/manual.md) for the rest of your `main`, or let the [CLI](../getting-started/first_steps/cli.md) generate it all for you. We'll break down each of the panel's methods (and more) below.

## ID
Your panel's unique identifier. It defaults to `admin`.

## Path
The URL prefix every route of your panel is registered beneath. It defaults to `/admin`.

Both `/admin` and `admin` are accepted, a leading slash is added if you leave it off.

:::warning
A panel needs a path of its own. Mounting one at the root of your site (`Path("")` or `Path("/")`) isn't supported, and `Path` panics.
:::

## Panel Items
`PanelItems` registers everything that lives inside your panel and shows up in its navigation. You can mix four kinds of items:

* **Pages**: [panel pages](../pages/index.md) such as custom pages, table pages or form pages.
* **Resources**: [resources](../resources/index.md) bring their own set of pages (list, create, edit, ...) beneath their slug.
* **Navigation groups** (`PanelNavGroup`): a parent entry in the sidebar with pages, links or other groups beneath it. The group doesn't have a page of its own, but its children's routes are nested beneath its slug (`/admin/settings/profile`), and sibling pages share a strip of page tabs. Call `NavigateToFirstChild()` to make clicking the group open its first child.
* **Navigation links** (`PanelNavLink`): a sidebar entry that just links somewhere. Relative URLs are prefixed with the panel's path, call `FullURL()` to use the URL as is (for other sites, or another panel). A link with route values (`/teams/{team}/members`) is filled in from the page being shown, and hidden on pages whose route doesn't have those values.

<<< @/sandbox/panels/panel.go#items{go}

<IridiumDemo id="p/panels-items" :min-height="520" />

`note(...)` stands in for a templ component of your own. `PanelCustomPage`, `PanelNavGroup` and `PanelNavLink` are aliases generated for you by [code gen](../getting-started/code_gen.md) (for `pages.NewCustomPanelPage`, `pages.NewPanelNavGroup` & `pages.NewPanelNavLink` from `github.com/goiridium/iridium/core/page/pages`).

`PanelItems` appends, so you can call it more than once.

Items are shown in the order you register them. To move one, give it a `NavOrder`: entries without one count as `1000`, so a lower number moves it up, a higher one down. Entries with the same order keep their registration order.

The same resource can be registered across multiple panels. Each time it is registered, its routes are registered for that panel, meaning a resource registered on an `admin` & a `staff` panel will have two sets of routes (`/admin/customers/...` & `/staff/customers/...`), each behind that panel's middleware. See [multiple panels](#multiple-panels).

### Navigation groups & ordering
Resources and pages can also be grouped under a heading in the sidebar with `NavGroup`, without changing their routes. `NavOrder`, `NavIcon`, `NavLabel` & `NavTooltip` control the entry itself.

Give each entry a `NavIcon`: a collapsed sidebar shows nothing else. An entry without one shows the first letter of its name instead, so *Customers* is a "C".

Groups are shown in the order they first appear, unless you pin them with `NavGroupOrder`. Lower numbers come first, groups you leave out count as `0` (that includes the entries with no group, under the name `""`), so use negative values to lift a group up and positive ones to push it down:

<<< @/sandbox/panels/panel.go#groups{go}

<IridiumDemo id="p/panels-groups/customers" :min-height="520" />

### Access
A [page's `Authorize`](../pages/common_methods.md#access) guards that page. To restrict a whole section, call `Authorize` on a `PanelNavGroup` or a resource: every page beneath it answers a 403 for users it refuses, on every [middleware tier](#middleware).

The checks stack like middleware: a request must pass the group's, any parent group's and the page's own. Each call adds a check.

<<< @/sandbox/panels/panel.go#access{go}

Users don't see what they can't open: a denied page, group or resource leaves the sidebar and the page tabs, and so does everything beneath it. `NavShowDenied()` on the panel shows denied entries greyed out and not clickable instead. A page, group or resource can call `NavShowDenied()` for itself while the panel hides the rest.

:::info
`NavGroup("...")` only groups entries under a heading in the sidebar, it has no `Authorize` of its own. Use a `PanelNavGroup` to restrict a section.
:::

:::warning Route values in sidebar callbacks
When the sidebar is refreshed without a page load (after `ctx.RefreshNavigation()`, to update a count in a label, say), it reuses the route values of the last page the user loaded, for up to an hour. A sidebar callback (a label, a badge, `Authorize`) that reads route values to show data should check the user can still see them itself.
:::

## Standalone Pages
`StandalonePages` registers pages that share your panel's path & middleware, but render *without* the panel around them (no navigation, no header). That's what you want for a login page, or a public landing page.

They run through your panel's middleware like any other page (`middleware.Spa` leaves them as they are). Call `SkipAuth()` on a public one, like a login page. See [standalone pages](../pages/index.md#standalone-pages).

```go
StandalonePages(example.UserLoginPage()) // served at /admin/login
```

Unlike `PanelItems`, `StandalonePages` replaces the list each time it's called. These pages don't show up in the navigation.

## Middleware
Iridium mounts no middleware on its own: what your panel's routes run through is up to you. Middleware is any function of the form:

```go
func(next http.Handler) http.Handler
```

Panels have three stacks of middleware. Every request runs them in this order:

1. `Middleware`: wraps *every* route of the panel, public pages included. Use it for cross-cutting concerns like recovering from panics, security headers or CSRF protection.
2. `PanelMiddleware`: wraps every route except pages that skip both the panel and auth tiers (`SkipPanel()` + `SkipAuth()`, like a bare login page). The request isn't authenticated yet at this point. This is where the response handling goes: `Spa`, `ErrorPages` & `Compression`.
3. `AuthMiddleware`: authenticates the request, on every route except pages marked `SkipAuth()`. Checks that need the signed in user go here (or in a page's `Authorize`).

<Tooltip tip="Each of these adds to its list: calling one twice runs both, in order."/>

This is the set the [CLI](../getting-started/first_steps/cli.md) starts your panel with, and what we recommend:

<<< @/sandbox/panels/panel.go#middleware{go}

| Middleware | What it does |
|---|---|
| `middleware.Spa` | **Required.** Wraps your pages in the panel (navigation, header, ...) on full page loads, and sends just the content to htmx requests. Without it your pages render bare. |
| `middleware.ErrorPages` | Replaces error responses (404, 403, 500, ...) with proper error pages, with a button back to the panel. A panic beneath it gets the 500 page too. `ErrorPagesWithHome(route)` points that button elsewhere ([error pages](../advanced/overriding/static_views.md#error-pages)). |
| `middleware.Compression` | Gzips larger responses. Place it before `Spa`. |
| `middleware.Recovery` | Turns a panic into a 500 with a plain message instead of a dropped connection (once part of the response is sent, it aborts the connection instead). List it first in `Middleware`: it catches what `ErrorPages` can't, such as a panic on a route `ErrorPages` doesn't wrap. |
| `middleware.SecurityHeaders` | Sends the usual security headers (no framing from other sites, no MIME sniffing, HSTS in production, ...). With `config.CSPMode` on, use `middleware.SecurityHeadersCSP` in its place: it also sends the Content-Security-Policy that mode needs. |
| `middleware.CSRF` | Protects your forms & actions against cross-site request forgery. |
| `middleware.RequireUserAccount` | Sends anyone who isn't signed in to the panel's `/login` page. Goes in `AuthMiddleware`. |

`middleware.Lang`, `middleware.CORS`, `middleware.MaxRequestBodySize` & `middleware.RemoveTrailingSlash` are also there if you need them. If you use `Lang`, list it before `Spa` in `PanelMiddleware`, see [translations](../customization/translations.md#per-reader-language).

:::info Your own middleware and panics
`ErrorPages` and `Recovery` both send a panic to your [`ErrorReporter`](../getting-started/global_config.md#error-reporter), once. A middleware of your own that recovers panics to report them only sees the ones from your pages when you list it after `ErrorPages`, so setting `ErrorReporter` is simpler.
:::

### Authentication
To make users sign in, register your user model, give the panel a login page and put `RequireUserAccount` in its auth middleware:

<<< @/sandbox/panels/panel.go#auth{go}

See [authentication](../authentication/index.md) for the user model and how the [login page](../authentication/logins/login_page.md) signs users in. *This one can't run in the docs: there are no real users here.*

## Navigation Style
Iridium supports two navigation layouts: a sidebar on the left (`panel.NavLeft`, the default) and a bar along the top (`panel.NavTop`). Set it with `NavStyle`:

<<< @/sandbox/panels/panel.go#nav-top{go}

<IridiumDemo id="p/panels-nav-top" :min-height="520" />

On phones the navigation always folds into a sidebar.

:::info Your users can switch
Unless you `HideSidebarSwitcher()`, the header has a button that lets users flip between the left & top layouts, and their choice is remembered in their browser, over your `NavStyle`.
:::

## Sidebar Style
With left navigation, the sidebar comes in two styles on a desktop. Pick one with `SidebarStyle`:

```go
panel.New(mux).
    ID("admin").
    Path("admin").
    SidebarStyle(panel.SidebarTraditional)
```

* `panel.SidebarModern` (the default) keeps the sidebar collapsed to its icons until the pointer rests beside it, then opens it over the content without moving it. It closes when the pointer leaves, or on Escape. There's no top bar: the sidebar's bottom row holds a pin button that keeps the sidebar open beside the content, then your [header actions](#header-actions) and the theme and sidebar position switchers. The [notifications](#persisted-notifications) bell sits above the user menu instead, so it stays in sight while the sidebar is collapsed.
* `panel.SidebarTraditional` keeps the sidebar beside the content, full width or collapsed to its icons, with a [top bar](#top-bar-header) above the content.

`SidebarStyleFn(func(ctx *ctxbase.Context) (panel.SidebarStyle, error))` picks the style for each request (from the signed-in user's settings, say) and takes precedence over `SidebarStyle`. Phones keep a top bar and a drawer in either style. On a phone a sideways swipe opens the drawer and a swipe back closes it. Add `data-no-swipe` to an element whose own touch gestures shouldn't open it.

## Top Bar & Header
With left navigation in the traditional [sidebar style](#sidebar-style), your pages get a header bar along the top. It holds the sidebar collapser, your [header actions](#header-actions), and the built-in theme (light/dark) & sidebar position switchers. You can trim it down:

<<< @/sandbox/panels/panel.go#top-bar{go}

<IridiumDemo id="p/panels-top-bar/customers" :min-height="520" />

*Move your pointer to the top of the example to bring the header in.*

* `HideTopBar()` removes the header from a desktop, and what it holds goes too: your [header actions](#header-actions), the notification bell, the theme & sidebar position switchers and the collapse button. Only the user menu, which is in the sidebar, stays. If your panel has header actions or a [notification inbox](../notifications/index.md#notification-inbox), Iridium logs a warning when it starts. `RevealTopBar()` keeps them within reach, and the modern [sidebar style](#sidebar-style) shows them in the sidebar. A phone keeps its header.
* `RevealTopBar()` keeps it collapsed until the pointer approaches the top of the page, or <kbd>Tab</kbd> reaches one of its controls. A touch screen has no pointer to approach with, so the header stays out there. `RevealTopBarFn(func(ctx *ctxbase.Context) (bool, error))` decides per request.
* `HideCollapser()`, `HideThemeSwitcher()` & `HideSidebarSwitcher()` remove the individual controls. In the modern style, `HideCollapser()` removes the pin button.

Each of these (apart from `RevealTopBarFn`) takes an optional bool, so `HideTopBar(false)` (or `HideTopBar(cond)`) turns it back off. `HideTopBar` and `RevealTopBar` only apply to the traditional style, since the modern style has no top bar on a desktop.

With top navigation, these controls sit at the right of the top bar instead.

### Header Actions
`HeaderActions` adds buttons to your panel's header, on every page. Create them with `panel.NewHeaderAction`, they're regular [actions](../actions/index.md):

<<< @/sandbox/panels/panel.go#header-actions{go}

<IridiumDemo id="p/panels-header-actions" :min-height="520" />

An action's name is also its route (`<panel>/header-actions/new-customer`), so keep names unique within the panel. `HeaderActions` replaces the panel's header actions each time it's called.

The header above your pages keeps to one line. When its controls don't all fit, as on a phone, some go into a **More** menu at its end, where one that has only an icon shows its name. Your header actions go first, starting with the last, then the theme and sidebar switchers and what you [add to the header](../advanced/overriding/static_views.md#view-hooks) yourself. The notifications bell always stays. An action's [shortcut](../actions/index.md#shortcut) works while it's in the menu.

`Priority()` keeps an action in sight:
* In that header, it's the last to go into the menu.
* In the modern [sidebar style](#sidebar-style), where header actions sit in the sidebar's bottom row, it becomes an entry above the user menu instead. Its icon shows while the sidebar is collapsed, so give it an `Icon`.

On a desktop with top navigation, it makes no difference.

### Branding
The top left of your navigation shows your app's icon, name & description, taken from your [config](../getting-started/global_config.md) (`AppIcon`, `AppName` & `AppDescription`). Clicking it goes to your panel's root. Each panel can override them:

<<< @/sandbox/panels/panel.go#brand{go}

<IridiumDemo id="p/panels-brand" :min-height="520" />

* `NavTopTitle`, `NavTopDescription` & `NavTopIcon` set the name, description & icon.
* `NavTopLink(url)` changes where clicking it goes. The URL is used as is, it isn't prefixed with the panel's path.
* `NavTopCallback` runs an action on the server instead of following a link (like the example).
* `NavTopAttributes` adds HTML attributes, and `NavTopHidden()` removes the whole block.

The defaults are read from your config each time the panel renders, so it doesn't matter whether you build your panels before or after `iridium.NewApp(cfg)`.

## User Menu
Your panel can have a menu for the signed in user, at the bottom of the sidebar (or the right of the top bar). See [user menu](menu.md).

## Dashboard
The page at your panel's root (`/admin`) is its dashboard. Without one, the root opens the first page of the sidebar that your user may open. See [dashboard](dashboard.md).

## Theme
*For more on theming, see [here](../customization/themes.md)*

Iridium supports shadcn & custom themes. You can give a panel its own stylesheet with `ThemePath`:

<<< @/sandbox/panels/panel.go#theme{go}

The path ends up as the `href` of a `<link rel="stylesheet">` on each of the panel's pages, so you'll need to serve that file yourself (and embed it if required). See [assets](../customization/assets.md).

## SSE
Every panel opens a server-sent events stream at `<path>/ir/sse`, which Iridium uses to push [notifications](../notifications/index.md) and refresh tables live. It's registered for you. `SSE` lets you add middleware that wraps just that stream:

<<< @/sandbox/panels/panel.go#sse{go}

The stream runs beneath your panel's `Middleware` only, so anyone can connect (your login page included). Iridium then runs your `PanelMiddleware` & `AuthMiddleware` against the connection: if they let it through, it also receives broadcasts, otherwise it only gets messages sent to its own session or user.

## Persisted Notifications
Panels can show an inbox of notifications kept for your signed in users. It's normally switched on for every panel at once, through your app:

```go
app.PersistedNotifications(centre) // app is what iridium.NewApp returned
```

`PersistedNotifications(centre)` on a panel does the same for just that panel, whose requests then carry it for `Persist`. The inbox button only appears for signed in users. See the [notification inbox](../notifications/index.md#notification-inbox).

## Multiple Panels
An app can serve as many panels as you like, each with its own path, navigation & middleware. Here's a second panel for your staff, sharing the customers resource with the admin panel:

<<< @/sandbox/panels/multi.go#staff{go}

Register them all with your app:

<<< @/sandbox/panels/multi.go#register{go}

The customers resource now has two sets of routes: `/admin/customers/...` behind the admin panel's middleware, and `/staff/customers/...` behind the staff panel's. Give each panel its own ID & path (two panels on the same path panic when their routes are registered).

Navigating from one panel to another (with a `PanelNavLink(...).FullURL()`, say) loads the whole page, so the other panel's navigation and theme come with it.
