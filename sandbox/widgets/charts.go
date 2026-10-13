package widgets

import (
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget/chart"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/widgets/charts.md.

func init() {
	sales :=
		// #region basic
		chart.NewChartWidgetResolvable[*ctxWidget.Widget]("sales").
			Label("Sales").
			ChartType("bar").
			ChartData(map[string]any{
				"description": "Books sold per month",
				"categories":  []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				"series": []map[string]any{
					{"name": "Books sold", "data": []int{31, 40, 28, 51, 42, 64}},
				},
			})
		// #endregion basic
	examples.Add("widgets-charts", bookList("widgets-charts", "Books").HeaderWidgets(sales))

	// #region types
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	visitors := []map[string]any{{"name": "Visitors", "data": []int{120, 180, 150, 220, 260, 240}}}

	area := chart.NewChartWidgetResolvable[*ctxWidget.Widget]("area").
		Label("Area").
		ChartData(map[string]any{"categories": months, "series": visitors, "height": 200})
	line := chart.NewChartWidgetResolvable[*ctxWidget.Widget]("line").
		Label("Line").
		ChartType("line").
		ChartData(map[string]any{"categories": months, "series": visitors, "height": 200})
	bar := chart.NewChartWidgetResolvable[*ctxWidget.Widget]("bar").
		Label("Bar").
		ChartType("bar").
		ChartData(map[string]any{"categories": months, "series": visitors, "height": 200})
	// #endregion types
	examples.Add("widgets-charts-types", bookList("widgets-charts-types", "Books").
		HeaderColumns(map[string]int{"md": 3}).
		HeaderWidgets(area, line, bar))

	pie :=
		// #region pie
		chart.NewChartWidgetResolvable[*ctxWidget.Widget]("genres").
			Label("Books per genre").
			ChartType("donut"). // or "pie"
			ChartData(map[string]any{
				// One value per category: the categories label the slices.
				"categories": []string{"Sci-fi", "Fantasy", "Mystery", "Non-fiction"},
				"series":     []map[string]any{{"name": "Books", "data": []int{12, 9, 7, 4}}},
				"height":     320,
			})
		// #endregion pie
	examples.Add("widgets-charts-pie", bookList("widgets-charts-pie", "Books").HeaderWidgets(pie))

	examples.Add("widgets-charts-dynamic", demoPage("widgets-charts-dynamic", "Stock").
		HeaderWidgets(inStockChart()).
		FooterWidgets(stockTable()))
}

// inStockChart counts the books in stock per genre, on every request.
func inStockChart() *chart.ChartWidgetResolvable[*ctxWidget.Widget] {
	// #region dynamic
	return chart.NewChartWidgetResolvable[*ctxWidget.Widget]("in-stock").
		Label("In stock, per genre").
		ChartType("bar").
		ChartDataFn(func(ctx *ctxWidget.Widget) map[string]any {
			booksMu.RLock()
			defer booksMu.RUnlock()
			genres := []string{"sci-fi", "fantasy", "mystery", "non-fiction"}
			counts := make([]int, len(genres))
			for _, b := range books {
				for i, g := range genres {
					if b.Genre == g && b.InStock {
						counts[i]++
					}
				}
			}
			return map[string]any{
				"categories": genres,
				"series":     []map[string]any{{"name": "In stock", "data": counts}},
			}
		})
	// #endregion dynamic
}
