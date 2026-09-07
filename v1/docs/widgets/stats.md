# Statistic Widgets
Statistic widgets are designed to show certain key stats. They are a single row of grouped pieces of data you can control.

## Creating a stats widget
To get started, create a new go file to contain your widget. <Tooltip tip="Please see our <a href='../getting-started/best_practices'>Best Practices</a> section."/>

<<<<<<< Updated upstream
```shell
touch my_stats.go
=======
```go
import (
    "github.com/goiridium/iridium/core/widget/stats"
    "github.com/goiridium/iridium-icons/icons"
)

func NewOverviewStats() *stats.StatsWidgetResolvable {
    return stats.NewStatsWidgetResolvable("overview").
        Stats(
            stats.NewStatResolvable("users").
                Title("Users").
                Description("1,240").
                Icon(icons.Users),
            stats.NewStatResolvable("revenue").
                Title("Revenue").
                Description("$32,500").
                Icon(icons.DollarSign),
        ).
        SpanFull()
}
>>>>>>> Stashed changes
```

Then include the following at the top of your Go file and generate some better types for your widgets.

```go
//
package widgets
```