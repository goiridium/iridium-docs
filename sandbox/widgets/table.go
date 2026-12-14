package widgets

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/widget/tablewidget"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/pages"
	"github.com/goiridium/iridium/core/context/ctxdriver"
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
			PerPage(5, 10))
		// #endregion basic
	examples.Add("widgets-table", demoPage("widgets-table", "Bookshop").HeaderWidgets(catalogue))
}

// stockTable lists the books with a row action that flips a book in or out of
// stock. A widget belongs to one page, so each page calls this for its own.
func stockTable() *tablewidget.TableWidgetResolvable[pages.Book] {
	// #region actions
	return TableWidget("stock", Table(booksDriver).
		Columns(
			TextColumn("Title"),
			IconColumn("InStock").
				Label("In stock").
				IconFn(func(ctx *ctxdriver.TableCell[pages.Book]) (*icon.Icon, error) {
					if ctx.Model.InStock {
						return icons.CircleCheck, nil
					}
					return icons.CircleX, nil
				}),
		).
		RowActions(
			RowAction("Toggle stock").
				Callback(func(ctx *ctxtable.TableRowAction[pages.Book]) error {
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
