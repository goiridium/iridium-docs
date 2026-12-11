package displayfields

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/display"
)

func init() {
	demo("display-badge-basic",
		// #region badge-basic
		DisplayBadge("Status"),
		DisplayBadge("Tags"), // a badge per tag
		// #endregion badge-basic
	)

	demo("display-badge-variant",
		// #region badge-variant
		DisplayBadge("Light").Variant(display.BadgePrimary), // the default
		DisplayBadge("Status").Variant(display.BadgeSecondary),
		DisplayBadge("SKU").Variant(display.BadgeDestructive),
		DisplayBadge("Tags").Variant(display.BadgeOutline),
		// #endregion badge-variant
	)

	demo("display-badge-variant-fn",
		// #region badge-variant-fn
		DisplayBadge("Status").
			VariantFn(func(value string, ctx *ctxform.Field[Plant]) display.BadgeVariant {
				switch value {
				case "sold_out":
					return display.BadgeDestructive
				case "low_stock":
					return display.BadgeWarning
				}
				return display.BadgeSuccess
			}),
		// #endregion badge-variant-fn
	)

	demo("display-badge-color",
		// #region badge-color
		DisplayBadge("Status").
			Color("#16a34a"), // black or white text, whichever reads better
		DisplayBadge("Tags").
			ColorFn(func(value string, ctx *ctxform.Field[Plant]) string {
				switch value {
				case "tropical":
					return "background: #fef3c7; color: #92400e"
				case "easy care":
					return "#0ea5e9"
				}
				return "" // keeps the badge's variant
			}),
		// #endregion badge-color
	)

	demo("display-badge-icon",
		// #region badge-icon
		DisplayBadge("Light").
			IconFn(func(value string, ctx *ctxform.Field[Plant]) *icon.Icon {
				if value == "bright" {
					return icons.Sun
				}
				return nil // no icon
			}),
		DisplayBadge("Tags").
			Icon(icons.Tag).
			Variant(display.BadgeOutline),
		// #endregion badge-icon
	)

	demo("display-badge-copyable",
		// #region badge-copyable
		DisplayBadge("SKU").
			Variant(display.BadgeOutline).
			Copyable(), // click a badge to copy its text
		// #endregion badge-copyable
	)
}
