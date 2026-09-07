# Chart Widgets
<<<<<<< Updated upstream
=======
Chart widgets render ApexCharts-compatible data inside a panel page.

## Creating a chart widget
Chart widgets are generic over the context used to resolve them. For a normal page widget, use `*ctxWidget.Widget`:

```go
import (
    "github.com/goiridium/iridium/core/context/ctxWidget"
    "github.com/goiridium/iridium/core/widget/chart"
)

func NewRevenueChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
    return chart.NewResolvableChartWidget[*ctxWidget.Widget]("revenue").
        WidgetName("Revenue").
        ChartType("bar").
        ChartData(map[string]any{
            "series": []map[string]any{
                {"name": "Revenue", "data": []int{12, 18, 14, 24}},
            },
            "xaxis": map[string]any{
                "categories": []string{"Jan", "Feb", "Mar", "Apr"},
            },
        }).
        SpanFull()
}
```

`ChartType` accepts ApexCharts chart types such as `area`, `bar`, and `line`. `ChartData` is passed through as the chart's options map, so its shape should follow the options expected by ApexCharts.

## Dynamic charts
Use `ChartDataFn`, `ChartTypeFn`, or `WidgetNameFn` when a value depends on the current request:

```go
chart.NewResolvableChartWidget[*ctxWidget.Widget]("revenue").
    ChartType("line").
    ChartDataFn(func(ctx *ctxWidget.Widget) map[string]any {
        return revenueChartData(ctx.Request.Context())
    })
```

These callbacks use the same context type supplied to `NewResolvableChartWidget`.

## Sizing
Chart widgets support `Span`, `SpanFixed`, and `SpanFull`. The page's `HeaderColumns` or `FooterColumns` determines the containing grid.
>>>>>>> Stashed changes
