package columns

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column/columns/config"
)

// Examples for v1/docs/tables/columns/badge.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	demo("badge-intro",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			// #region intro
			BadgeColumn("Status"),
			// #endregion intro
			BadgeColumn("Category"),
		),
	)

	_ =
		// #region options
		BadgeColumn("Status").
			Options([]Pair{
				{Key: "active", Value: "For sale"},
				{Key: "draft", Value: "In progress"},
				{Key: "archived", Value: "Retired"},
			}).
			VariantFn(func(ctx *ctxdriver.TableCell[Product]) (config.BadgeVariant, error) {
				if ctx.Model.Status == "active" { // the key, not "For sale"
					return config.BadgeSuccess, nil
				}
				return config.BadgeSecondary, nil
			})
	// #endregion options

	prefix :=
		// #region prefix-icon
		BadgeColumn("Category").
			PrefixIcon(icons.Tag)
		// #endregion prefix-icon
	prefixFn :=
		// #region prefix-icon-fn
		BadgeColumn("Status").
			PrefixIconFn(func(ctx *ctxdriver.TableCell[Product]) (*icon.Icon, error) {
				switch ctx.Model.Status {
				case "active":
					return icons.CircleCheck, nil
				case "draft":
					return icons.Hourglass, nil
				}
				return icons.Archive, nil
			})
		// #endregion prefix-icon-fn
	demo("badge-prefix-icon", Table(getDriver()).Columns(TextColumn("Name"), prefixFn, prefix))

	postfix :=
		// #region postfix-icon
		BadgeColumn("Category").
			PostfixIcon(icons.Tag)
		// #endregion postfix-icon
	postfixFn :=
		// #region postfix-icon-fn
		BadgeColumn("Name").
			PostfixIconFn(func(ctx *ctxdriver.TableCell[Product]) (*icon.Icon, error) {
				if ctx.Model.Featured {
					return icons.Sparkles, nil
				}
				return nil, nil // no icon
			})
		// #endregion postfix-icon-fn
	demo("badge-postfix-icon", Table(getDriver()).Columns(postfixFn, postfix))

	demo("badge-variants",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			BadgeColumn("BadgeDefault").State("BadgeDefault").Variant(config.BadgeDefault),
			BadgeColumn("BadgePrimary").State("BadgePrimary").Variant(config.BadgePrimary),
			BadgeColumn("BadgeSecondary").State("BadgeSecondary").Variant(config.BadgeSecondary),
			BadgeColumn("BadgeDestructive").State("BadgeDestructive").Variant(config.BadgeDestructive),
			BadgeColumn("BadgeOutline").State("BadgeOutline").Variant(config.BadgeOutline),
			BadgeColumn("BadgeSuccess").State("BadgeSuccess").Variant(config.BadgeSuccess),
			BadgeColumn("BadgeWarning").State("BadgeWarning").Variant(config.BadgeWarning),
			BadgeColumn("BadgeInfo").State("BadgeInfo").Variant(config.BadgeInfo),
		),
	)

	variant :=
		// #region variant
		BadgeColumn("Category").
			Variant(config.BadgeOutline)
		// #endregion variant
	variantFn :=
		// #region variant-fn
		BadgeColumn("Status").
			VariantFn(func(ctx *ctxdriver.TableCell[Product]) (config.BadgeVariant, error) {
				switch ctx.Model.Status {
				case "active":
					return config.BadgeSuccess, nil
				case "draft":
					return config.BadgeSecondary, nil
				}
				return config.BadgeDestructive, nil
			})
		// #endregion variant-fn
	demo("badge-variant", Table(getDriver()).Columns(TextColumn("Name"), variantFn, variant))

	customColor :=
		// #region custom-color
		BadgeColumn("Category").
			CustomColor("background-color: #fef3c7; color: #92400e; border-color: #fcd34d")
		// #endregion custom-color
	customColorFn :=
		// #region custom-color-fn
		BadgeColumn("Name").
			CustomColorFn(func(ctx *ctxdriver.TableCell[Product]) (string, error) {
				return ctx.Model.Color, nil // a bare colour, e.g. "#2563eb"
			})
		// #endregion custom-color-fn
	demo("badge-custom-color", Table(getDriver()).Columns(customColorFn, customColor, TextColumn("Color")))
}
