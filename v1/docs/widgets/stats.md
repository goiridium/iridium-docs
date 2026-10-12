# Stats Widgets
Stats widgets show a row of key numbers: revenue this month, open orders, new sign ups. Each number is a card with a title, the value, an icon and a short caption.

## Creating a stats widget
Build one with the generated `StatWidget(slug)` alias, and give it its stats with `Stats`, each built with `Stat(name)`. <Tooltip tip="Both are <a href='../getting-started/code_gen'>code gen</a> aliases for <code>stats.NewStatsWidgetResolvable</code> & <code>stats.NewStatResolvable</code>, from <code>github.com/goiridium/iridium/core/widget/stats</code>."/>

<<< @/sandbox/widgets/stats.go#basic{go}

<IridiumDemo id="widgets-stats" :min-height="540" />

Then add it to a page with `HeaderWidgets` or `FooterWidgets` (see [widgets](index.md#adding-widgets-to-a-page)).

The stats sit side by side in one row and share its width, so a handful (two to four) reads best. `Label` adds a heading above the row.

## Stat options
* `Stat(name)`: the name is shown as the small caption under the value, so use it for context ("up 12% on last month", "this week"). It's also the stat's identifier.
* `Title`: the label above the value.
* `Description`: the value itself. It's a string, so format it as you like (`"$12,480"`, `"98.5%"`). A plain number (`"342"`, `"98.5"`) counts up from zero when the page loads.
* `Icon`: an icon on the stat's right, from [Iridium Icons](../customization/icons.md).

Each has an `Fn` variant (`TitleFn`, `DescriptionFn`, `IconFn`) taking a callback that receives a `*ctxWidget.Widget` and runs on every request.

## Dynamic stats
Stats are usually computed from your data. Use `DescriptionFn`, and the numbers are read each time the page renders:

<<< @/sandbox/widgets/stats.go#dynamic{go}

`IconFn` swaps the icon when stock runs low. Toggle a few books out of stock below:

<IridiumDemo id="widgets-stats-dynamic" :min-height="560" />

The table under the stats is a [table widget](table.md) whose row action loads the page again, so the stats are resolved again:

<<< @/sandbox/widgets/stats.go#reload{go}

:::warning Refreshing stats
Stats don't update when the page is re-rendered in place with `ctx.Reload()`: the new value reaches the page, but the counter keeps showing the old one. Load the page again instead (`ctx.HardRedirect` to the page's panel-relative path, as above), or reload the browser. [Charts](charts.md) and [custom widgets](custom.md) do follow `ctx.Reload()`.
:::

## Missing something?
Stats are simple for now: there's no trend arrow, sparkline, colour or link per stat. If you need one, build a [custom widget](custom.md), or [override the stats view](../advanced/overriding/component_views.md) (`views.StatWidget`).
