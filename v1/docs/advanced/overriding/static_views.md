# Static Views
Static views are plain `templ.Component`s registered under a name. Unlike [component views](./component_views.md) they have no resolvable or concrete variant behind them: you're just swapping one component for another.

```go
bootstrap.OverrideStaticView(name string, component templ.Component)
```

`bootstrap.StaticViewFor(name)` returns the component your override replaces (Iridium's, or one registered with `RegisterStaticView`), so you can render it too.

There are two kinds: **hooks**, empty slots Iridium leaves in its layout for you to fill, and a few of Iridium's own components, like the error pages.

## View Hooks
Iridium has some basic view hooks dotted throughout its layout. They let you inject your own templ components into our templates without overriding them.

A typical example would be a banner at the top of your application for announcements or critical information:

<<< @/sandbox/advanced/resolvers.go#hook-simple{go}

where `banner` is your own templ component:

<<< @/sandbox/advanced/views.templ#banner{templ}

The hook names are constants in `github.com/goiridium/iridium/bootstrap/views/defaults/hooks`. Each one is an empty component until you register yours:

| Hook | Where it renders |
|---|---|
| `RootTop`, `RootBottom` | The very top and bottom of `<body>`, on every page (panel pages, login pages and error pages alike) |
| `MainTop` | Above the header bar, the full width of the main area |
| `LeftHeaderActionsBefore`, `LeftHeaderActionsAfter` | In the header bar, either side of the sidebar collapse button |
| `CentreHeaderActions` | The middle of the header bar |
| `RightHeaderActionsBefore`, `RightHeaderActionsAfter` | In the header bar, on the right. When the bar runs out of room, as on a phone, each goes into its [More menu](../../panels/index.md#header-actions) as one piece, where a button or link looks like a menu item |
| `NavLeftTop`, `NavLeftBottom` | In the sidebar: below its branding, and above the user menu |
| `ContentWideTop`, `ContentWideBottom` | Above and below the page content, the full width of the main area |
| `ContentTop`, `ContentBottom` | Above and below the page content, inside its padding |
| `PersistedNotificationPanelHeaderActions`, `PersistedNotificationPanelContentBefore`, `PersistedNotificationPanelContentAfter` | In the [persisted notifications](../../panels/index.md#persisted-notifications) slide-over |

### Only on some pages
A hook renders on every page of every panel. Your component renders with the request's context, though, so it can decide for itself.
Here the banner only shows on the `helpdesk` panel. Below it goes what's registered under the hook (`StaticViewFor` returns it), so a component that a plugin put there with `RegisterStaticView` still shows:

<<< @/sandbox/advanced/views.go#hook{go}

<IridiumDemo id="p/overriding-hook/tickets" :min-height="420" />

A hook has one override, the last one made. If a plugin uses `OverrideStaticView` for the same hook, only one of the two shows.

The context holds the panel (`ctxkeys.Panel`), and everything else your middleware put there.

## Iridium's static views
Iridium registers a few of its own components as static views, under the constants in `github.com/goiridium/iridium/bootstrap/views`. Override them by name to replace them.

| Const | What it is |
|---|---|
| `ThemeSwitcher` | The light/dark toggle in the header (`HideThemeSwitcher()` on your panel removes it) |
| `SidebarSwitcher` | The sidebar/top navigation toggle in the header (`HideSidebarSwitcher()` removes it) |
| `SidebarCollapser` | The button that collapses the sidebar |
| `ErrorNotFoundView`, `ErrorForbiddenPageView`, `ErrorUnauthorizedView`, `ErrorBadRequestView`, `ErrorServiceUnavailableView`, `ErrorInternalServerErrorView` | The error pages (404, 403, 401, 400, 503, and 500 for every other error) |

### Error pages
The error pages are shown by the `middleware.ErrorPages` panel middleware, in place of the body of an error response. htmx requests don't get a page: the error's message shows as a toast instead.

Each error page has a button back to the root of your panel. To send it somewhere else, use `middleware.ErrorPagesWithHome("/admin/orders")` in place of `ErrorPages` (a path or a full URL). Outside a panel, that's the only way to get the button.

Like hooks, an error page can check the request's context, and hand over to the page it replaces:

<<< @/sandbox/advanced/views.go#not-found{go}

<<< @/sandbox/advanced/views.templ#not-found-templ{templ}

<IridiumDemo id="p/overriding-hook/missing" :min-height="300" />

:::tip Restyle every error page at once
Each default error page renders the named view `views.ErrorView` with a `*page.ErrorPageData` (`github.com/goiridium/iridium/view/root/page`) holding the status code, title and description, and `HomeURL`, where the button leads (in a per-status view, `page.ErrorHomeURL(ctx)` gives you the same). Override that [component view](./component_views.md) to change all of them in one go.
:::
