# Chart Widgets
Chart widgets draw a chart in a card on your page. They're rendered with [ApexCharts](https://apexcharts.com/), which ships with Iridium (`/static/assets/js/charts.js`, loaded on every panel page), so there's nothing to install and no CDN involved.

## Creating a chart widget
There's no generated alias for charts yet: build one with `chart.NewChartWidgetResolvable[*ctxWidget.Widget](slug)`, from `github.com/goiridium/iridium/core/widget/chart` (and `ctxWidget` from `github.com/goiridium/iridium/core/context/ctxWidget`):

<<< @/sandbox/widgets/charts.go#basic{go}

<IridiumDemo id="widgets-charts" :min-height="700" />

Then add it to a page with `HeaderWidgets` or `FooterWidgets` (see [widgets](index.md#adding-widgets-to-a-page)).

`Label` is the chart's title (it falls back to "Chart"). The type parameter is the context your callbacks receive: use `*ctxWidget.Widget`, it's the one pages render widgets with.

## Chart data
`ChartData` takes a map, read by Iridium (it isn't passed to ApexCharts as is). These keys are used:

| Key | Type | |
|-----|------|-|
| `categories` | `[]string` | The x-axis labels. |
| `series` | `[]map[string]any` | The series, each with a `name` and its `data` (`[]int`, `[]float64`, ...), one value per category. |
| `height` | a number | The chart's height in pixels (an `int`, a `float64` or a numeric string). Defaults to `280`. |
| `description` | `string` | A line under the title. |

Other keys are ignored: the rest of the chart's options (colours, grid, tooltips, animations, dark mode) are set by Iridium so charts match your [theme](../customization/themes.md). Each series (or slice) takes the next of your theme's chart colours, `--chart-1` to `--chart-5`.

## Chart types
`ChartType` sets the chart's [ApexCharts type](https://apexcharts.com/docs/options/chart/type/). It defaults to `area`. Iridium's options are made for `area`, `line` & `bar`, and for [pie & donut charts](#pie-donut-charts). Here are the first three:

<<< @/sandbox/widgets/charts.go#types{go}

<IridiumDemo id="widgets-charts-types" :min-height="620" />

Give `series` several entries to draw several series on one chart.

### Pie & donut charts
`pie` and `donut` charts take the same data, with one value per category: the categories label the slices, and the chart gets a legend and a percentage on each slice.

<<< @/sandbox/widgets/charts.go#pie{go}

:::warning Chart colours
In v0.1.0-alpha.15 every series and slice is still drawn in `--chart-1`: the charts read the colours from `--color-chart-1` to `--color-chart-5`, and Iridium's stylesheet only ships the first.
Until that's fixed, add the others to your own [CSS](../customization/assets.md#css), and each series gets its own colour:

```css
:root {
    --color-chart-2: var(--chart-2);
    --color-chart-3: var(--chart-3);
    --color-chart-4: var(--chart-4);
    --color-chart-5: var(--chart-5);
}
```
:::

## Dynamic charts
`ChartDataFn` builds the data on every request, from your database say. `ChartTypeFn` & `LabelFn` do the same for the type and the title:

<<< @/sandbox/widgets/charts.go#dynamic{go}

<IridiumDemo id="widgets-charts-dynamic" :min-height="720" />

*Toggle a book's stock in the table: its row action calls `ctx.Reload()`, which re-renders the page and redraws the chart.*

## Sizing
Charts take the full width of the page by default. Put them side by side with the page's `HeaderColumns`/`FooterColumns` and the chart's `Span`, `SpanFixed` & `SpanFull`, as in the chart types example above. See [layout](index.md#layout).

## Live charts
Chart widgets are drawn when the page renders. For charts that update live, streaming new points over server-sent events, see the separate [iridium-live-charts](https://github.com/goiridium/iridium-live-charts) package.
