package layouts

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"time"
)

// Examples for v1/docs/forms/components/layouts/card.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormCard("user_details").
			Schema(
				FormInput("Name"),
				FormInput("Email"),
			)
		// #endregion basic
	demo("card-basic", basic)

	label :=
		// #region label
		FormCard("user_details").
			Label("User Details").
			Schema(
				FormInput("Name"),
			)
		// #endregion label
	demo("card-label", label)

	description :=
		// #region description
		FormCard("user_details").
			Label("User Details").
			Description("How other people will see you.").
			Schema(
				FormInput("Name"),
			)
		// #endregion description
	demo("card-description", description)

	inline :=
		// #region inline
		FormCard("address").
			Label("Address").
			Description("Where we send your order.").
			Inline().
			Schema(
				FormInput("Street"),
				FormInput("City"),
			)
		// #endregion inline
	demo("card-inline", inline)

	aside :=
		// #region aside
		FormCard("address").
			Label("Address").
			Description("Where we send your order.").
			Aside().
			Schema(
				FormInput("Street"),
				FormInput("City"),
			)
		// #endregion aside
	demo("card-aside", aside)

	right :=
		// #region right-header
		FormCard("address").
			Label("Address").
			Description("Where we send your order.").
			Aside().
			RightHeader().
			Schema(
				FormInput("Street"),
				FormInput("City"),
			)
		// #endregion right-header
	demo("card-right-header", right)

	noHeader :=
		// #region no-header
		FormCard("address").
			Label("Address"). // not shown
			NoHeader().
			Schema(
				FormInput("Street"),
				FormInput("City"),
			)
		// #endregion no-header
	demo("card-no-header", noHeader)

	collapsible :=
		// #region collapsible
		FormCard("address").
			Label("Address").
			Collapsible().
			Schema(
				FormInput("Street"),
				FormInput("City"),
			)
		// #endregion collapsible
	demo("card-collapsible", collapsible)

	startCollapsed :=
		// #region start-collapsed
		FormCard("address").
			Label("Address").
			Collapsible().
			StartCollapsed().
			Schema(
				FormInput("Street"),
				FormInput("City").Required(),
			)
		// #endregion start-collapsed
	demo("card-start-collapsed", startCollapsed)

	duration :=
		// #region collapse-duration
		FormCard("address").
			Label("Address").
			Collapsible().
			CollapseDuration(1500*time.Millisecond). // 500ms is the default
			Schema(
				FormInput("Street"),
				FormInput("City"),
			)
		// #endregion collapse-duration
	demo("card-collapse-duration", duration)

	minPx :=
		// #region collapse-min
		FormCard("bio").
			Label("Bio").
			Collapsible().
			StartCollapsed().
			CollapseMinPx(40). // 0px, fully closed, is the default
			Schema(
				FormTextArea("Bio"),
			)
		// #endregion collapse-min
	demo("card-collapse-min", minPx)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func cardCallbacks() {
	// #region label-fn
	FormCard("user_details").
		LabelFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			return "User Details", nil
		})
	// #endregion label-fn

	// #region description-fn
	FormCard("user_details").
		DescriptionFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			if model, err := ctx.GetModel(); err == nil && model.Name != "" {
				return "Details for " + model.Name, nil
			}
			return "Your details", nil
		})
	// #endregion description-fn

	// #region inline-fn
	FormCard("address").
		InlineFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return true, nil
		})
	// #endregion inline-fn

	// #region aside-fn
	FormCard("address").
		AsideFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return true, nil
		})
	// #endregion aside-fn

	// #region left-header
	FormCard("address").
		Aside().
		LeftHeader() // the default
	// #endregion left-header

	// #region header-position
	// static
	FormCard("address").
		Aside().
		HeaderPosition("right") // "left" or "right"

	// callback
	FormCard("address").
		Aside().
		HeaderPositionFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			return "right", nil
		})
	// #endregion header-position

	// #region no-header-fn
	FormCard("address").
		NoHeaderFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return true, nil
		})
	// #endregion no-header-fn

	// #region collapsible-fn
	FormCard("address").
		CollapsibleFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return false, nil
		})
	// #endregion collapsible-fn

	// #region start-collapsed-fn
	FormCard("address").
		Collapsible().
		StartCollapsedFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			// start collapsed when editing an existing record
			model, err := ctx.GetModel()
			return err == nil && model.ID != 0, nil
		})
	// #endregion start-collapsed-fn

	// #region collapse-duration-fn
	FormCard("address").
		Collapsible().
		CollapseDurationFn(func(ctx *ctxform.Field[Profile]) (time.Duration, error) {
			return 1500 * time.Millisecond, nil
		})
	// #endregion collapse-duration-fn

	// #region collapse-min-fn
	FormCard("bio").
		Collapsible().
		CollapseMinPxFn(func(ctx *ctxform.Field[Profile]) (int, error) {
			return 245, nil
		})
	// #endregion collapse-min-fn
}

var _ = cardCallbacks
