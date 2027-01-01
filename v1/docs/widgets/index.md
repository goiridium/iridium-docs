# Widgets
Widgets are the blocks you put above or below a page's content: a row of key numbers, a chart, a table, a small form. They're how you build a [dashboard](../panels/dashboard.md), but they work on any panel page.

Iridium ships with four kinds of widgets:
1. [Stats widgets](stats.md): a row of key numbers.
2. [Chart widgets](charts.md): area, line, bar, pie & donut charts.
3. [Table widgets](table.md): any table definition, with its search, filters & actions.
4. [Form widgets](#form-widgets): any form definition.

And you can build your [own widgets](custom.md) with templ.

## Adding widgets to a page
Every panel page (custom, table, form & record pages, including the ones under your [resources](../resources/index.md)) takes widgets:

* `HeaderWidgets` shows them between the page's header and its content.
* `FooterWidgets` shows them below the content (beneath the submit button of a form page).

Here's a dashboard with stats, a chart, a [custom widget](custom.md) and a table:

<<< @/sandbox/widgets/index.go#layout{go}

<IridiumDemo id="widgets-overview" :min-height="620" />

`StatWidget`, `Stat` & `TableWidget` are [code gen](../getting-started/code_gen.md) aliases for your model. Charts have no alias, see [chart widgets](charts.md).

Widgets are resolved on every request: the callbacks above (`DescriptionFn`, the chart's `ChartDataFn`, ...) read the data as it is when the page renders.

:::warning One page per widget
A widget object belongs to one page: its routes are nested under that page's route. Build a new widget (and table or form definition) for each page you show it on, a function returning the widget is the easy way.
:::

## Loading together
A page loads its widgets at the same time, up to eight at once, so it takes as long as its slowest widget. A dashboard of six charts that each wait a second for another service opens in about a second, not six.

This means that the callbacks of two widgets can run at the same moment. Each widget has its own copy of the request, its form values and cookie sessions included, but look out for what they share beyond that:
* **A database transaction, or a cache, that your middleware puts in the request's context**, or a variable of your own: guard it with a lock. Go ends the whole program when two goroutines write to one map at once.
* **A field your user model fills in the first time it's asked for**, like the user's roles.
* **A header, cookie or session**: when two widgets set the same one, the later widget on the page wins.

If your widgets can't share what they need, call `WidgetsOneAtATime()` on the page, and they load one after another:

```go
PanelCustomPage("Dashboard").
	HeaderWidgets(sales, orders, stock).
	WidgetsOneAtATime()
```

:::tip Tests on SQLite's `:memory:`
Each connection to a `:memory:` database gets an empty database of its own. Call `SetMaxOpenConns(1)` on your `*sql.DB`, so every widget reads the one you filled.
:::

## When a widget fails
When a widget's callback returns an error or panics (the service behind a chart is down, say), your users see "We encountered an error rendering this component." under that widget's label, and the rest of the page as usual. The error goes to your log and your [error reporter](../getting-started/global_config.md#error-reporter), with the widget it came from: `widget "/dashboard/sales" failed: ...`.

* The page still answers `200`. If something should stop the whole page (the record it's about doesn't exist, say), check it in the page's [Authorize](../pages/common_methods.md#access), and return `auth.DenyAsNotFound()`, `auth.Deny(...)` or an error.
* A widget is left out instead when its `HiddenFn` or `VisibleFn` failed, or the error declares a 401 or a 403, so your users don't learn of a widget they may not see.
* A widget's own routes (a table's data, a form's submit) still answer with the error.

## Layout
By default, widgets are stacked, each taking the page's full width.

`HeaderColumns` (and `FooterColumns`) turns the widget area into a grid, with a number of columns per breakpoint (`xs`, `sm`, `md`, `lg`, `xl`, `2xl`). A breakpoint you leave out takes the value of the one below it, starting from `1`, so `map[string]int{"md": 2}` is one column on phones and two from `md` up. `HeaderColumnsFixed(n)` & `FooterColumnsFixed(n)` use the same count at every size.

In a grid, each widget takes one column unless you say otherwise:

* `SpanFixed(n)` takes `n` columns at every size.
* `Span(map[string]int{"lg": 2})` takes a number of columns per breakpoint.
* `SpanFull()` takes the whole row.

Spans larger than the grid are clamped to it. Spans do nothing without `HeaderColumns`/`FooterColumns`: the widgets stay stacked.

## Common methods
Every built-in widget has these:

* `Label(string)` / `LabelFn`: a heading above the widget (a chart's title). Leave it empty for a table or form that has a title of its own.
* `Hidden()` / `HiddenFn`, `Visible()` / `VisibleFn` (`Hidden(false)` and `Visible(false)` turn them around): hide the widget, from some users say. A hidden widget isn't rendered, and its routes (a table's data & actions, a form's submit) answer `403`, so it also keeps its data from users who can't see it. `HiddenFn` is checked again on every request.
* `Span`, `SpanFixed` & `SpanFull`: see [layout](#layout).

The `Fn` variants receive a `*ctxwidget.Widget` (from `github.com/goiridium/iridium/core/context/ctxwidget`), which carries the request (`ctx.Request`), the response writer, and the usual context helpers.

## Form widgets
A form widget puts a [form](../forms/index.md) on a page next to your other content: a quick-add form above a table, a settings form on a dashboard. Build it with `formwidget.New(slug, form)` from `github.com/goiridium/iridium/core/widget/formwidget` (there's no generated alias yet):

<<< @/sandbox/widgets/index.go#form{go}

<IridiumDemo id="widgets-form" :min-height="560" />

*Add a book: it shows up in the table below.*

The form's `Action` runs on submit, as on a form page, and `ctx.Save()` creates the record through the form's driver. `ctx.RefreshWidget("books")` then renders the table below again, so it shows the new book. The rest of the page stays as it is.

## Refreshing a widget
Widgets render with the page, they don't poll or stream. When a callback changes what one of them shows, call `ctx.RefreshWidget` with the widget's name, the first argument it was built with:

```go
ctx.RefreshWidget("books")
```

* It works in any callback of the page: a header, row or bulk action's, a hook of the page's form, or one of a widget's. Call it once for each widget to refresh.
* Only that widget is replaced. A table keeps its page, sort, search and selection, and a form starts afresh. What your user entered in another form stays.
* The browser asks the widget's own route for it, so its `HiddenFn` and the page's access checks run again. A widget that's hidden by now leaves the page. One that was hidden when the page loaded has no place on it yet: call `ctx.Reload()` to show it.
* A name that none of the page's header and footer widgets has fails the request in development, and the error names the ones there are. In production it's logged.

`ctx.Reload()` renders the whole page again, and starts every form on it afresh. Text your user typed in another form's inputs stays, but a date, a choice in a select and a repeater row they added are gone.

A form reloads its page after a save [by default](../forms/index.md#after-a-submit). One whose hook calls `ctx.RefreshWidget` doesn't: it leaves the page in place, and a create form comes back empty, ready for the next record.

To help build more widgets, see [contributing](../contributing.md).
