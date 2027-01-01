# Custom Page
A custom panel page is useful when your page does not fit a table, form, or resource. You provide the body as a `templ.Component`, while Iridium still provides the panel navigation, header, actions, widgets, and page tabs.

## Creating a custom page
Build one with `pages.NewCustomPanelPage(name, slug)` from `github.com/goiridium/iridium/core/page/pages`, and hand your component to `Content`:

<<< @/sandbox/pages/custom.go#custom{go}

<<< @/sandbox/pages/custom.templ#report-templ{templ}

<IridiumDemo id="p/pages-custom/reports" :min-height="420" />

*Add a book under **Books**, then come back to the report: the counts follow.*

`Content` accepts any `templ.Component`. Your component should render only the page's content area; Iridium wraps it in the surrounding panel layout.
The component is rendered on every request, so it can read fresh data (and the request's context, `ctx`) as it renders.

Plain HTML in it needs no classes: headings, paragraphs, lists, links, `code` and `pre` look like the rest of the panel. To style an element yourself, give it a `class` or a `style`: Iridium then leaves it, and everything inside it, alone. A rule for a whole kind of element in your own [stylesheet](../customization/assets.md), such as `h2 { ... }`, wins too.

Register the page with your panel's `PanelItems`, like any [panel page](index.md#panel-pages):

<<< @/sandbox/pages/custom.go#register-custom{go}

The generated `PanelCustomPage(name)` alias is a shortcut for `pages.NewCustomPanelPage(name, name)`: the slug comes from the name (`PanelCustomPage("Reports")` is served at `/reports`). Use `Route("/somewhere/else")` to serve a page elsewhere.

## Page configuration
Custom panel pages support the same shared page API as table and form panel pages: titles & descriptions, header actions, header & footer widgets, content size, navigation, page tabs, access checks and middleware. See [Common Methods](common_methods.md).

Functions ending in `Fn` receive a `*ctxpanel.PanelPage`, allowing the value to be resolved for the current request.

## Custom Routes
Custom content often needs a bit of backend: a button loading something with htmx, a download, a form posting somewhere. `CustomRoutes` hands you a mux to register routes beneath the page's own route, behind its middleware (and its `Authorize` checks). Above, `GET /pick` is served at `<panel>/reports/pick`, and answers with another templ component:

<<< @/sandbox/pages/custom.templ#pick-templ{templ}

The button in the report builds the route's URL with `helper.PanelPath(ctx)` (from `github.com/goiridium/iridium/core/context/helper`), which returns the current panel's path, `/admin` say.

`mux` is a `wrapper.IMux` (`github.com/goiridium/iridium/network/wrapper`): it has the familiar `Handle` & `HandleFunc` methods, with Go's [routing patterns](https://pkg.go.dev/net/http#hdr-Patterns) (`"GET /pick"`, `"POST /items/{id}"`, ...).

:::tip
`CustomRoutes` is available on every panel page, not just custom ones: use it for the routes of a custom component you've added to a table or form page.
:::
