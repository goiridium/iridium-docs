package columns

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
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
			IconFn(func(ctx TableCellContext) *icon.Icon {
				switch ctx.Model.Status {
				case "active":
					return icons.CircleCheck
				case "draft":
					return icons.Hourglass
				}
				return icons.Archive
			})
		// #endregion icon-fn
	callback.CellTooltipFn(func(ctx TableCellContext) string { return ctx.Model.Status })
	demo("icon-column-intro", Table(getDriver()).Columns(static, TextColumn("Name"), callback))

	styled :=
		// #region styled
		IconColumn("Featured").
			IconFn(func(ctx TableCellContext) *icon.Icon {
				if ctx.Model.Featured {
					return icons.Star.Stroke("#f59e0b").StrokeWidth("3")
				}
				return icons.Star.Stroke("#cbd5e1")
			})
		// #endregion styled
	attributes :=
		// #region component-attributes
		IconColumn("Status").
			IconFn(func(ctx TableCellContext) *icon.Icon {
				if ctx.Model.Status == "active" {
					return icons.CircleCheck
				}
				return icons.CircleX
			}).
			ComponentAttributesFn(func(ctx TableCellContext) templ.Attributes {
				if ctx.Model.Status == "active" {
					return templ.Attributes{"style": "color: #16a34a"}
				}
				return templ.Attributes{"style": "color: #dc2626"}
			})
		// #endregion component-attributes
	demo("icon-column-styling", Table(getDriver()).Columns(TextColumn("Name"), styled, attributes))
}
