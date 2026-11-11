package widgets

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxTable"
	widgetTable "github.com/goiridium/iridium/core/widget/table"

	"github.com/goiridium/iridium-specs/sandbox/examples"
	"github.com/goiridium/iridium-specs/sandbox/pages"
)

// Examples for v1/docs/widgets/table.md.

func init() {
	catalogue :=
		// #region basic
		TableWidget("catalogue", Table(booksDriver).
			Title("Catalogue").
			Columns(
				TextColumn("Title").Searchable(),
				TextColumn("Author").Searchable(),
				BadgeColumn("Genre"),
			).
			Filters(
				SelectFilter("Genre").Options([]Pair{
					{Key: "sci-fi", Value: "Sci-fi"},
					{Key: "fantasy", Value: "Fantasy"},
					{Key: "mystery", Value: "Mystery"},
					{Key: "non-fiction", Value: "Non-fiction"},
				}),
			).
			PerPage([]uint{5, 10}))
		// #endregion basic
	examples.Add("widgets-table", demoPage("widgets-table", "Bookshop").HeaderWidgets(catalogue))
}

// stockTable lists the books with a row action that flips a book in or out of
// stock. A widget belongs to one page, so each page calls this for its own.
func stockTable() *widgetTable.TableWidgetResolvable[pages.Book] {
	// #region actions
	return TableWidget("stock", Table(booksDriver).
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
					ctx.Reload() // re-render the page, its other widgets included
					return nil
				}),
		)).
		Label("Stock")
	// #endregion actions
}
