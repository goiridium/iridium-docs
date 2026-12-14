package columns

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/notification"
)

// Examples for v1/docs/tables/columns/custom.md. Each region is what the page
// shows, and the live example below it runs that exact code. stockMeter and
// clickButtons live in custom.templ.

func init() {
	component :=
		// #region component
		CustomColumn("Note").
			Component(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, `<em>This is a custom cell.</em>`)
				return err
			}))
		// #endregion component
	demo("custom-column-component", Table(getDriver()).Columns(TextColumn("Name"), component))

	componentFn :=
		// #region component-fn
		CustomColumn("Contact").
			ComponentFn(func(ctx *ctxdriver.TableCell[Product]) (templ.Component, error) {
				return templ.Raw(fmt.Sprintf(
					`<a href="mailto:sales@example.com?subject=%s">Ask about %s</a>`,
					templ.EscapeString(ctx.Model.SKU), templ.EscapeString(ctx.Model.Name),
				)), nil
			})
		// #endregion component-fn
	demo("custom-column-component-fn", Table(getDriver()).Columns(TextColumn("Name"), componentFn))

	meter :=
		// #region templ-column
		CustomColumn("Stock").
			Sortable().
			ComponentFn(func(ctx *ctxdriver.TableCell[Product]) (templ.Component, error) {
				return stockMeter(ctx.Model.Stock), nil
			})
		// #endregion templ-column
	demo("custom-column-templ", Table(getDriver()).Columns(TextColumn("Name"), meter))

	demo("custom-column-click",
		// #region click
		Table(getDriver()).
			Click(func(ctx *ctxtable.TableRowAction[Product]) error {
				notification.New("Row clicked").
					Description(ctx.Model.Name).
					Send(ctx)
				return nil
			}).
			Columns(
				TextColumn("Name"),
				CustomColumn("Actions").Component(clickButtons()),
			),
		// #endregion click
	)
}

// meterStyle sizes and colours the bar inside stockMeter.
func meterStyle(stock int) string {
	width := min(stock, 1000) / 10 // 0-100%
	color := "#16a34a"
	if stock < 50 {
		color = "#dc2626"
	}
	return fmt.Sprintf("height: 100%%; width: %d%%; background: %s;", width, color)
}
