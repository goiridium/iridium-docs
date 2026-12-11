package widgets

import (
	"strconv"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	irpages "github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/tablewidget"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/pages"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// Examples for v1/docs/widgets/stats.md. Each region is what the page shows,
// and the live example below it runs that exact code.

// demoPage is an empty custom page for an example to put its widgets on.
func demoPage(slug, title string) *irpages.CustomPanelPage {
	return irpages.NewCustomPanelPage(slug, slug).Title(title)
}

// bookList is a list page of the books, for examples that put their widgets
// above a table.
func bookList(slug, title string) *irpages.PanelTablePage[pages.Book] {
	return irpages.NewPanelTablePage[pages.Book](slug, slug, Table(booksDriver).
		Columns(
			TextColumn("Title"),
			TextColumn("Author"),
			BadgeColumn("Genre"),
		).
		PerPage(5)).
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
				DescriptionFn(func(ctx *ctxwidget.Widget) string {
					booksMu.RLock()
					defer booksMu.RUnlock()
					return strconv.Itoa(len(books))
				}),
			Stat("ready to ship").
				Title("In stock").
				DescriptionFn(func(ctx *ctxwidget.Widget) string {
					return strconv.Itoa(inStock())
				}).
				IconFn(func(ctx *ctxwidget.Widget) *icon.Icon {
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
// of stock, then re-renders the page so the stats above follow.
func restockTable() *tablewidget.TableWidgetResolvable[pages.Book] {
	// #region reload
	return TableWidget("books", Table(booksDriver).
		Columns(
			TextColumn("Title"),
			IconColumn("InStock").
				Label("In stock").
				IconFn(func(ctx *ctxdriver.TableCell[pages.Book]) *icon.Icon {
					if ctx.Model.InStock {
						return icons.CircleCheck
					}
					return icons.CircleX
				}),
		).
		RowActions(
			RowAction("Toggle stock").
				Callback(func(ctx *ctxtable.TableRowAction[pages.Book]) error {
					ctx.Model.InStock = !ctx.Model.InStock
					if _, err := booksDriver.Update(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					// Re-render the page, so the stats are resolved again.
					ctx.Reload()
					return nil
				}),
		))
	// #endregion reload
}
