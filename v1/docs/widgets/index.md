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

The `Fn` variants receive a `*ctxWidget.Widget` (from `github.com/goiridium/iridium/core/context/ctxWidget`), which carries the request (`ctx.Request`), the response writer, and the usual context helpers.

## Form widgets
A form widget puts a [form](../forms/index.md) on a page next to your other content: a quick-add form above a table, a settings form on a dashboard. Build it with `formwidget.New(slug, form)` from `github.com/goiridium/iridium/core/widget/formwidget` (there's no generated alias yet):

<<< @/sandbox/widgets/index.go#form{go}

<IridiumDemo id="widgets-form" :min-height="560" />

*Add a book: it shows up in the table below.*

The form's `Action` runs on submit, as on a form page, and `ctx.Save()` creates the record through the form's driver. `ctx.Reload()` re-renders the page, so the other widgets show the change.

## Live widgets
Widgets render with the page, they don't poll or stream. To refresh them after a change, re-render the page from your action (`ctx.Reload()`, as above). For charts that update live over server-sent events, see the separate [iridium-live-charts](https://github.com/goiridium/iridium-live-charts) package.

Want to help build more widgets? [See here](../contributing.md).
