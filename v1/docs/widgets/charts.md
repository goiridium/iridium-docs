# Chart Widgets
Chart widgets draw a chart in a card on your page. They're rendered with [Chart.js](https://www.chartjs.org/) (MIT), which ships with Iridium and is loaded only on pages that have a chart, so there's nothing to install and no CDN involved.

## Creating a chart widget
There's no generated alias for charts yet: build one with `chart.New[*ctxwidget.Widget](slug)`, from `github.com/goiridium/iridium/core/widget/chart` (and `ctxwidget` from `github.com/goiridium/iridium/core/context/ctxwidget`):

<<< @/sandbox/widgets/charts.go#basic{go}

<IridiumDemo id="widgets-charts" :min-height="700" />

Then add it to a page with `HeaderWidgets` or `FooterWidgets` (see [widgets](index.md#adding-widgets-to-a-page)).

`Label` is the chart's title (it falls back to "Chart"). The type parameter is the context your callbacks receive: use `*ctxwidget.Widget`, it's the one pages render widgets with.

## Chart data
`ChartData` takes a map, read by Iridium (it isn't passed to Chart.js as is). These keys are used:

| Key | Type | |
|-----|------|-|
| `categories` | `[]string` | The x-axis labels. |
| `series` | `[]map[string]any` | The series, each with a `name` and its `data` (`[]int`, `[]float64`, ...), one value per category. |
| `height` | a number | The chart's height in pixels (an `int`, a `float64` or a numeric string). Defaults to `280`. |
| `description` | `string` | A line under the title. |

A chart whose series have no values shows "No data to show" in its place, at the same height. Zeros are values, so a chart of zeros is drawn. A `NaN` or an infinity (a rate of 0/0, say) leaves a gap in its series.

Other keys are ignored: the rest of the chart's options (colours, grid, tooltips, animations, dark mode) are set by Iridium so charts match your [theme](../customization/themes.md). Each series (or slice) takes the next of your theme's chart colours, `--chart-1` to `--chart-5`.

## Chart types
`ChartType` sets the kind of chart. It defaults to `area`, a line filled down to the axis; `line`, `bar`, [`pie` & `donut`](#pie-donut-charts), `polarArea` and `radar` are drawn too. Any other type draws an area chart, with a warning in the browser's console. Here are the first three:

<<< @/sandbox/widgets/charts.go#types{go}

<IridiumDemo id="widgets-charts-types" :min-height="620" />

Give `series` several entries to draw several series on one chart.

### Pie & donut charts
`pie` and `donut` charts take the same data, with one value per category: the categories label the slices, and the chart gets a legend and a percentage on each slice it fits on. A negative value's slice is drawn at its size, and counts for that size in the percentages.

<<< @/sandbox/widgets/charts.go#pie{go}

<IridiumDemo id="widgets-charts-pie" :min-height="620" />

## Dynamic charts
`ChartDataFn` builds the data on every request, from your database say. `ChartTypeFn` & `LabelFn` do the same for the type and the title:

<<< @/sandbox/widgets/charts.go#dynamic{go}

<IridiumDemo id="widgets-charts-dynamic" :min-height="720" />

*Toggle a book's stock in the table: its row action calls `ctx.Reload()`, which re-renders the page and redraws the chart.*

## Sizing
Charts take the full width of the page by default. Put them side by side with the page's `HeaderColumns`/`FooterColumns` and the chart's `Span`, `SpanFixed` & `SpanFull`. The chart types demo above sets `HeaderColumns(map[string]int{"md": 3})` on its page. See [layout](index.md#layout).

## Live charts
Chart widgets are drawn when the page renders: they don't poll or stream. `ChartDataFn` builds their data again on every render, so an action that calls [`ctx.RefreshWidget("in-stock")`](index.md#refreshing-a-widget) redraws that chart with fresh data. `ctx.Reload()` redraws the whole page, as in the dynamic example above.
