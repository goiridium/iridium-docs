# Panel Dashboard
Your panel's dashboard is the 'home' page users see when they visit your panel's path (`/admin`). It's generally where you give your users an overview of your application, with [widgets](../widgets/index.md).

There's nothing special about it: the dashboard is whichever page you register at the panel's root, `/`. Without one, visiting `/admin` opens the first page of the sidebar that your user may open.

## The default dashboard
Iridium ships with a welcome page you can use while you get started (the [CLI](../getting-started/first_steps/cli.md) adds it to new panels). Register `example.GetDefaultDashboard()` from `github.com/goiridium/iridium/core/page/example` with your panel's items:

<<< @/sandbox/panels/panel.go#basic{go}

<IridiumDemo id="p/panels-basic" :min-height="520" />

## Your own dashboard
To replace it, register your own page at `/`. Any panel page will do, but a [custom page](../pages/custom.md) is the usual pick. A dashboard is built like any other page:

* `Route("/")` puts it at the panel's root (the page would otherwise live at `/admin/dashboard`, after its name).
* `NavOrder(-1000)` keeps it at the top of the navigation, the way the default dashboard does.
* `HeaderWidgets` & `FooterWidgets` add widgets above & below the page's content, and `Content` takes a templ component of your own for the middle.

<<< @/sandbox/panels/dashboard.go#custom{go}

<IridiumDemo id="p/dashboard-custom" :min-height="560" />

`StatWidget`, `Stat` & `TableWidget` are [code gen](../getting-started/code_gen.md) aliases. See [widgets](../widgets/index.md) for the stats, chart & table widgets, and the page's `HeaderColumns`/`FooterColumns` to lay them out in a grid.

Stats built with `DescriptionFn` are computed on each request, so the numbers follow your data: add a customer above, then come back to the dashboard.

## Your own content
`Content` renders a templ component of your own below the header widgets: a welcome message, quick links, a chart, anything. Here's a book shop's dashboard, with a welcome panel that links to its other pages:

<<< @/sandbox/pages/dashboard.go#dashboard{go}

<<< @/sandbox/pages/custom.templ#dashboard-templ{templ}

<IridiumDemo id="p/pages-dashboard" :min-height="420" />

*Add a book under **Books**, then come back: the counts follow.*

* The page's slug, `"/"`, serves it at the panel's root. With the generated `PanelCustomPage("Dashboard")` alias, chain `Route("/")` instead, as in the example above.
* `helper.PanelPath(ctx)` (from `github.com/goiridium/iridium/core/context/helper`) gives your component the panel's path, for links to your other pages.
* Any panel page can be the dashboard: a table page at `/` works just as well. See [custom pages](../pages/custom.md) for more on templ content.

The dashboard is a regular page of your panel, so it runs through the panel's [middleware](index.md#middleware): with authentication on, users have to sign in to see it.
