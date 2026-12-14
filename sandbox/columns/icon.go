package columns

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// Examples for v1/docs/tables/columns/icon.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	static :=
		// #region icon
		IconColumn("Kind").
			Icon(icons.Package)
		// #endregion icon
	callback :=
		// #region icon-fn
		IconColumn("Status").
			IconFn(func(ctx *ctxdriver.TableCell[Product]) (*icon.Icon, error) {
				switch ctx.Model.Status {
				case "active":
					return icons.CircleCheck, nil
				case "draft":
					return icons.Hourglass, nil
				}
				return icons.Archive, nil
			})
		// #endregion icon-fn
	callback.CellTooltipFn(func(ctx *ctxdriver.TableCell[Product]) (string, error) { return ctx.Model.Status, nil })
	demo("icon-column-intro", Table(getDriver()).Columns(static, TextColumn("Name"), callback))

	styled :=
		// #region styled
		IconColumn("Featured").
			IconFn(func(ctx *ctxdriver.TableCell[Product]) (*icon.Icon, error) {
				if ctx.Model.Featured {
					return icons.Star.Stroke("#f59e0b").StrokeWidth("3"), nil
				}
				return icons.Star.Stroke("#cbd5e1"), nil
			})
		// #endregion styled
	attributes :=
		// #region component-attributes
		IconColumn("Status").
			IconFn(func(ctx *ctxdriver.TableCell[Product]) (*icon.Icon, error) {
				if ctx.Model.Status == "active" {
					return icons.CircleCheck, nil
				}
				return icons.CircleX, nil
			}).
			ComponentAttributesFn(func(ctx *ctxdriver.TableCell[Product]) (templ.Attributes, error) {
				if ctx.Model.Status == "active" {
					return templ.Attributes{"style": "color: #16a34a"}, nil
				}
				return templ.Attributes{"style": "color: #dc2626"}, nil
			})
		// #endregion component-attributes
	demo("icon-column-styling", Table(getDriver()).Columns(TextColumn("Name"), styled, attributes))
}
