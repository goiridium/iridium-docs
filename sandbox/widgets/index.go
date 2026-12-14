package widgets

import (
	"strconv"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget/formwidget"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/pages"
)

// Examples for v1/docs/widgets/index.md.

func init() {
	// #region layout
	dashboard := PanelCustomPage("Dashboard").
		Title("Dashboard").
		HeaderColumns(map[string]int{"md": 2}). // a 2 column grid from md up
		HeaderWidgets(
			StatWidget("totals").
				Stats(
					Stat("in the catalogue").
						Title("Books").
						Icon(icons.Library).
						DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
							booksMu.RLock()
							defer booksMu.RUnlock()
							return strconv.Itoa(len(books)), nil
						}),
					Stat("ready to ship").
						Title("In stock").
						Icon(icons.PackageCheck).
						DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
							return strconv.Itoa(inStock()), nil
						}),
				).
				SpanFull(), // the whole row
			inStockChart(), // one column each
			NewGoalWidget("stock-goal", 10, func(ctx *ctxwidget.Widget) int {
				return inStock()
			}).Label("Stock goal"),
		).
		FooterWidgets(
			TableWidget("books", Table(booksDriver).
				Columns(
					TextColumn("Title"),
					TextColumn("Author"),
					BadgeColumn("Genre"),
				)).
				Label("Books"),
		)
	// #endregion layout
	examples.Add("widgets-overview", dashboard.Route("/widgets-overview"))

	addBook :=
		// #region form
		formwidget.New("add-book", Form(booksDriver).
			Schema(
				FormInput("Title").Required(),
				FormInput("Author").Required(),
			).
			SubmitLabel("Add book").
			Action(func(ctx *ctxform.FormSubmit[pages.Book]) error {
				if _, err := ctx.Save(); err != nil { // create the book through the driver
					return err
				}
				ctx.Reload() // re-render the page, so the table shows it
				return nil
			})).
			Label("Add a book")
		// #endregion form
	examples.Add("widgets-form", demoPage("widgets-form", "Books").
		HeaderWidgets(addBook).
		FooterWidgets(TableWidget("books", Table(booksDriver).
			Columns(
				TextColumn("Title"),
				TextColumn("Author"),
			))))
}
