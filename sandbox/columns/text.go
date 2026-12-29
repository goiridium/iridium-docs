package columns

import (
	"fmt"
	"strconv"
	"time"

	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// Examples for v1/docs/tables/columns/text.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	demo("text-column-intro",
		Table(getDriver()).Columns(
			// #region intro
			TextColumn("Name"),
			// #endregion intro
			TextColumn("Category"),
			TextColumn("SKU"),
		),
	)

	demo("text-column-numeric",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			// #region numeric
			TextColumn("Stock").
				Numeric(),
			// #endregion numeric
			TextColumn("Price").Numeric(),
			TextColumn("StockPlain").
				Label("Stock (not numeric)").
				StateFn(func(value string, ctx *ctxdriver.TableCell[Product]) (string, error) {
					return strconv.Itoa(ctx.Model.Stock), nil
				}),
		),
	)

	// #region options
	// The options the form's Status select offers too
	statuses := []Pair{
		{Key: "active", Value: "For sale"},
		{Key: "draft", Value: "In progress"},
		{Key: "archived", Value: "Retired"},
	}

	TextColumn("Status").Options(statuses) // "draft" shows as "In progress"
	// #endregion options

	demo("text-column-formatting",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			// #region format-price
			TextColumn("Price").
				Numeric().
				StateFn(func(value string, ctx *ctxdriver.TableCell[Product]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Price), nil
				}),
			// #endregion format-price
			// #region format-date
			TextColumn("CreatedAt").
				Label("Added").
				StateFn(func(value string, ctx *ctxdriver.TableCell[Product]) (string, error) {
					return ctx.Model.CreatedAt.Format("Jan 2, 2006"), nil
				}),
			// #endregion format-date
			// #region format-bool
			TextColumn("Featured").
				StateFn(func(value string, ctx *ctxdriver.TableCell[Product]) (string, error) {
					if featured, _ := strconv.ParseBool(value); featured {
						return "Yes", nil
					}
					return "No", nil
				}),
			// #endregion format-bool
		),
	)

	demo("text-column-computed",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			// #region computed
			// "Listed" isn't a field on Product, so value is always ""
			TextColumn("Listed").
				StateFn(func(value string, ctx *ctxdriver.TableCell[Product]) (string, error) {
					days := int(time.Since(ctx.Model.CreatedAt).Hours() / 24)
					return fmt.Sprintf("%d days ago", days), nil
				}),
			// #endregion computed
		),
	)
}
