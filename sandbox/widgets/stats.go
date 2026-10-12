package widgets

import (
	"strconv"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/page/panel"
	widgetTable "github.com/iridiumgo/iridium/core/widget/table"

	"github.com/goiridium/iridium-specs/sandbox/examples"
	"github.com/goiridium/iridium-specs/sandbox/pages"
)

// Examples for v1/docs/widgets/stats.md. Each region is what the page shows,
// and the live example below it runs that exact code.

// demoPage is an empty custom page for an example to put its widgets on.
func demoPage(slug, title string) *panel.CustomPanelPage {
	return panel.NewCustomPanelPage(slug, slug).Title(title)
}

// bookList is a list page of the books, for examples that put their widgets
// above a table.
func bookList(slug, title string) *panel.PanelTablePage[pages.Book] {
	return panel.NewPanelTablePage[pages.Book](slug, slug, Table(booksDriver).
		Columns(
			TextColumn("Title"),
			TextColumn("Author"),
			BadgeColumn("Genre"),
		).
		PerPage([]uint{5})).
		Title(title)
}

func init() {
	overview :=
		// #region basic
		StatWidget("overview").
			Label("This month").
			Stats(
				Stat("up 12% on last month").
					Title("Revenue").
					Description("$12,480").
					Icon(icons.DollarSign),
				Stat("across 3 shops").
					Title("Orders").
					Description("342").
					Icon(icons.ShoppingCart),
				Stat("since the 1st").
					Title("New members").
					Description("27").
					Icon(icons.Users),
			)
		// #endregion basic
	examples.Add("widgets-stats", bookList("widgets-stats", "Books").HeaderWidgets(overview))

	stock :=
		// #region dynamic
		StatWidget("stock").Stats(
			Stat("in the catalogue").
				Title("Books").
				Icon(icons.Library).
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					booksMu.RLock()
					defer booksMu.RUnlock()
					return strconv.Itoa(len(books))
				}),
			Stat("ready to ship").
				Title("In stock").
				DescriptionFn(func(ctx *ctxWidget.Widget) string {
					return strconv.Itoa(inStock())
				}).
				IconFn(func(ctx *ctxWidget.Widget) *icon.Icon {
					if inStock() < 4 {
						return icons.TrendingDown
					}
					return icons.PackageCheck
				}),
		)
		// #endregion dynamic

	examples.Add("widgets-stats-dynamic", demoPage("widgets-stats-dynamic", "Stock").
		HeaderWidgets(stock).
		FooterWidgets(restockTable()))
}

// restockTable lists the books with a row action that flips a book in or out
// of stock, then loads the page again so the stats above follow.
func restockTable() *widgetTable.TableWidgetResolvable[pages.Book] {
	// #region reload
	return TableWidget("books", Table(booksDriver).
		Columns(
			TextColumn("Title"),
			IconColumn("InStock").
				Label("In stock").
				IconFn(func(ctx TableCellContext) *icon.Icon {
					if ctx.Model.InStock {
						return icons.CircleCheck
					}
					return icons.CircleX
				}),
		).
		RowActions(
			RowAction("Toggle stock").
				Callback(func(ctx *ctxTable.TableRowAction[pages.Book]) error {
					ctx.Model.InStock = !ctx.Model.InStock
					if _, err := booksDriver.Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					// Load the page again (its panel-relative path), so the
					// stats are resolved again.
					ctx.HardRedirect("/widgets-stats-dynamic")
					return nil
				}),
		))
	// #endregion reload
}
