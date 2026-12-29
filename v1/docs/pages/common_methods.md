# Common Methods
Every [panel page](./index.md#panel-pages) (table, form, record and [custom](./custom.md) pages alike) shares the methods below.
Methods ending in `Fn` take a callback, resolved for each request, receiving a `*ctxpanel.PanelPage` (`*ctxpanel.PanelPageRecord[T]` on record pages, with the record in `ctx.Model`).

| Method | What it does | Details |
| --- | --- | --- |
| `Title`, `Description` | The heading and text at the top of the page | [Header Actions](#header-actions) |
| `HeaderActions`, `HeaderComponents` | Buttons, and components of your own, to the right of the title | [Header Actions](#header-actions) |
| `HeaderWidgets`, `FooterWidgets` | Widgets above and below the content | [Widgets](#widgets) |
| `HeaderColumns`, `HeaderColumnsFixed`, `FooterColumns`, `FooterColumnsFixed` | Lay those widgets out in a grid | [Widgets](#widgets) |
| `WidgetsOneAtATime` | Loads those widgets one after another, instead of at the same time | [Loading together](../widgets/index.md#loading-together) |
| `ContentSize` | The page's maximum width | [Content Size](#content-size) |
| `VerticalPadding`, `CompactVerticalPadding`, `NoVerticalPadding` | The spacing around and within the page | [Content Size](#content-size) |
| `Attributes`, `HeaderAttributes` | HTML attributes on the page and its header | [Attributes](#attributes) |
| `NavLabel`, `NavIcon`, `NavGroup`, `NavOrder`, `NavTooltip`, `NavHidden`, `NavVisible` | The page's sidebar entry | [Navigation](#navigation) |
| `SubPages` | Pages beneath this one, sharing a strip of tabs | [Page Tabs](#page-tabs) |
| `TabLabel`, `TabIcon`, `TabOrder`, `TabHidden`, `TabVisible`, `TabShortcut`, `TabShortcutHidden` | The page's tab | [Page Tabs](#page-tabs) |
| `NestedPages`, `Route`, `URL` | Pages beneath this one without tabs, the page's route, and links to it | [Nested Pages](#nested-pages) |
| `Authorize`, `NavShowDenied` | Who may open the page, and how a denied page shows | [Access](#access) |
| `Middleware`, `CustomRoutes`, `SkipAuth`, `SkipPanel` | The page's middleware and routes of your own | [Middleware & Routes](#middleware-routes) |

`Title`, `Description`, `ContentSize`, `VerticalPadding`, the `Nav` methods (except `NavShowDenied`) and the `Tab` methods (except the shortcut ones) have `Fn` variants: `TitleFn`, `NavIconFn`, `TabLabelFn`, and so on.

## Header Actions
Here's a table page with a title, a description, a header action and a header widget:

<<< @/sandbox/pages/pages.go#header{go}

<IridiumDemo id="p/pages-header/shelf" :min-height="520" />

* `Title` & `Description` (and `TitleFn` & `DescriptionFn`) sit at the top of the page. The title is also the browser tab's title.
* `HeaderActions` adds buttons to the right of the title. Build them with the generated `Action(name)` alias: they're regular [actions](../actions/index.md), with a callback, an icon, a confirmation, a modal form, ... Record pages take `RecordAction(name)` instead, whose callback receives the page's record (see [resources](../resources/index.md#linking-the-pages)). An action of the wrong kind (a table's row action, say) compiles here, but is left out of the page, with an error in your log (a panic in development). Pass them all in one call: calling it again replaces the first set.
* `HeaderComponents` renders templ components of your own after the header actions.

## Widgets
`HeaderWidgets` shows [widgets](../widgets/index.md) between the header and the content, and `FooterWidgets` below the content (beneath the submit button of a form page).
They're stacked by default: `HeaderColumns(map[string]int{"md": 2, "xl": 3})` (or `HeaderColumnsFixed(3)`) lays them out in a grid, `FooterColumns` & `FooterColumnsFixed` do the same for the footer.

A page loads its widgets [at the same time](../widgets/index.md#loading-together), and one that [fails](../widgets/index.md#when-a-widget-fails) doesn't take the page down.

## Content Size
`ContentSize` sets the page's maximum width, from `enum.PageSize3xs` up to `enum.PageSize12Xl`, or `enum.PageSizeFull`. It defaults to your config's `DefaultScreenSize` (`8xl`), the generated `ListPage` uses `6xl`. `ContentSizeFn` picks it per request.

`VerticalPadding(enum.PageVerticalPadding...)`, or its shortcuts `CompactVerticalPadding()` & `NoVerticalPadding()`, tightens the spacing around and within the page.

## Attributes
`Attributes(templ.Attributes{...})` adds HTML attributes to the page's root element, and `HeaderAttributes` to its header. Handy for Alpine (`x-data`, ...) or your own CSS hooks.

## Navigation
Panel pages are sidebar entries, configured with the same methods as resources: `NavLabel`, `NavIcon`, `NavGroup`, `NavOrder`, `NavTooltip`, `NavHidden` & `NavVisible`, and their `Fn` variants. See [resource navigation](../resources/index.md#navigation).

To nest pages under a parent entry without giving that parent a page, or to add a plain link to the sidebar, see navigation groups & links in [panels](../panels/index.md#panel-items).

## Page Tabs
`SubPages` mounts pages beneath a page (`/settings/billing`): they're listed under it in the sidebar, and the page & its sub-pages share a strip of tabs above their content.

<<< @/sandbox/pages/pages.go#tabs{go}

<IridiumDemo id="p/pages-tabs/settings" :min-height="420" />

*Billing's tab has a shortcut: press <kbd>Alt</kbd>+<kbd>B</kbd>.*

Each page's tab is configured separately from its sidebar entry:
* `TabLabel`, `TabIcon` & `TabOrder`: the tab's label (the page's name by default), icon, and position. Like sidebar entries, tabs are in registration order, and those without an order count as `1000`.
* `TabHidden` hides the page's tab while leaving it in the sidebar, `NavHidden` does the opposite. `TabVisible` shows it again.
* `TabShortcut("Alt+B")` opens the tab from the keyboard, `TabShortcutHidden` keeps the shortcut but hides its hint.

<kbd>Tab</kbd> stops once at the strip, on the open page's tab. <kbd>←</kbd> and <kbd>→</kbd> move between the tabs, and <kbd>Enter</kbd> or <kbd>Space</kbd> opens the one you're on.

All of them except the shortcut methods have `Fn` variants (`TabLabelFn`, `TabIconFn`, ...). The pages directly inside a [navigation group](../panels/index.md#panel-items) share a strip of tabs too.

### Nested Pages
`NestedPages("reviews", pages...)` mounts pages beneath a page too (`/books/{id}/edit/reviews/...`), but keeps them out of its tabs. It's meant for related records, like a book's reviews, while `SubPages` is for other views of the same thing.

Record pages use `RecordParam("book")` to rename their `{id}` parameter (so a nested page can have its own `{id}`, and a table's row callbacks can read the page's record beside the row's `id`), and any page can take `Route(pattern)` for a route other than its name. A page's `URL(r, ...)` method builds its path within the panel, filling route values from the current request.

Here a building's edit page lists its rooms, and each room opens in its own edit page, nested beneath the building:

```go
roomPage := room.PanelFormRecordPage("edit", room.GetRoomForm()).
	RecordParam("room")

buildingPage := building.PanelFormRecordPage("edit", building.GetBuildingForm()).
	RecordParam("building").
	Route("/campuses/{campus}/buildings/{building}/edit").
	FooterWidgets(
		room.TableWidget("rooms", room.GetRoomTable().ClickRecordPage(roomPage)),
	).
	NestedPages("rooms", roomPage)
```

That gives you two routes:

```text
/campuses/{campus}/buildings/{building}/edit
/campuses/{campus}/buildings/{building}/edit/rooms/{room}/edit
```

The room page didn't need a `Route`: `RecordParam("room")` turns its `/{id}/edit` into `/{room}/edit`, beneath the building's route. Only use `Route` when a page needs a different shape.

`ClickRecordPage(roomPage)` links each row of the rooms table to the room's page. It fills the room's `{room}` from the clicked row, and every parent value (`{campus}`, `{building}`) from the current request.

One page definition serves every building and every room, so your code has to pick the right data for the values in the URL. Read them in your [DriverFn](../drivers/data/index.md#picking-a-driver-per-request):

```go
Table().
	DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Room], error) {
		campusID, err := ctx.IntParam("campus", 1, maxCampuses)
		if err != nil {
			return nil, err
		}
		buildingID, err := ctx.IntParam("building", 1, maxBuildings)
		if err != nil {
			return nil, err
		}
		return roomsFor(campusID, buildingID), nil
	})
```

`ctx.Param(name)` returns a route value as text, and `ctx.IntParam(name, min, max)` reads it as a whole number between `min` and `max`. It returns an error when the value is missing, isn't a number, or is out of range. Return that error as it is, and the user gets a 404.

:::warning
Anyone can type any value into the URL. Check every parent or tenant value (that the building belongs to the campus, that the user may see that campus, ...) before you choose the data.
:::

To link to another room, override one value and keep the rest:

```go
nextURL, err := roomPage.URL(ctx.Request, routes.Set("room", nextRoomID))
if err != nil {
	return err
}
ctx.Redirect(nextURL)
```

## Access
`Authorize` decides who may open a page. Its check returns an `auth.Response` (from `github.com/goiridium/iridium/bootstrap/auth`) and an error. Deny and the request is answered with a 403:

<<< @/sandbox/pages/pages.go#access{go}

The response says how to answer:
* `auth.AllowIf(ok)` allows when `ok` is true and denies with a 403 otherwise; `auth.Allow()` always allows.
* `auth.Deny(message)` denies with a 403, and shows your message in place of the generic one (translate it for your users).
* `auth.DenyAsNotFound()` answers a 404, as though the page didn't exist, and leaves it out of the sidebar even with `NavShowDenied`: for what the user mustn't know exists, like another customer's record.
* `auth.DenyWithStatus(status, message)` denies with another client error (4xx).

Return an error when the check itself fails (a query for the user's roles that didn't run). The request fails as any [callback's error](../getting-started/concepts.md) fails it, and is never allowed, whatever the response says. A check that can't fail, a plain `func(ctx) bool`, becomes one with `auth.AllowWhen`: `Authorize(auth.AllowWhen(isAdmin))`.

`Authorize` also guards everything registered beneath the page (its sub-pages, actions, widgets, ...). Each call adds a check, a request must pass all of them.

Users the page refuses don't see it: it leaves their sidebar and page tabs, along with whatever sits beneath it. Call `NavShowDenied()` on the page to show it greyed out and not clickable instead (a denied page tab becomes a disabled button), or on the [panel](../panels/index.md#access) to do that for every page.

To restrict a whole section at once, put `Authorize` on its [navigation group or resource](../panels/index.md#access) rather than on each page.

On record pages the callback gets the record (`*ctxpanel.PanelPageRecord[T]`), so you can check who owns it. Every other page's callback gets the page's context (`*ctxpanel.PanelPage`), [standalone](./index.md#standalone-pages) pages included.

## Middleware & Routes
* `Middleware(...)` adds to the page's own middleware; calling it twice runs both lists, in order. It runs after the panel's middleware, on the page and everything beneath it.
* `CustomRoutes(func(mux wrapper.IMux) {...})` registers routes of your own beneath the page, behind its middleware. See [Custom Routes](#custom-routes) below.
* `SkipAuth()` serves the page without the panel's `AuthMiddleware`, and with it, `SkipPanel()` also skips the `PanelMiddleware`. See [panel middleware](../panels/index.md#middleware).
  These don't carry over to the page's sub-pages and nested pages: each one gets what its own `SkipAuth` & `SkipPanel` ask for. A public page's sub-pages are behind the login unless they call `SkipAuth()` too (they still run the parent's own middleware and `Authorize`).

### Custom Routes
`CustomRoutes` gives a page a backend of its own: a download, an endpoint for a button's htmx request, a form that posts somewhere. It hands you a `wrapper.IMux` (from `github.com/goiridium/iridium/network/wrapper`), which has the familiar `Handle` & `HandleFunc` methods and Go's [routing patterns](https://pkg.go.dev/net/http#hdr-Patterns) (`"GET /export.csv"`, `"POST /items/{id}"`, ...). Each route is served beneath the page's own route.

Here a table page gets a CSV export, with a header action linking to it:

<<< @/sandbox/pages/pages.go#custom-routes{go}

The routes sit behind everything that guards the page: the panel's middleware, the page's `Middleware`, and its `Authorize` checks. A user who can't open the page can't download its export either. For a full example on a [custom page](custom.md#custom-routes), with an htmx button loading a component from its route, see there.
