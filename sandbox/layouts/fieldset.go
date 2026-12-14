package layouts

import "github.com/goiridium/iridium/core/context/ctxform"

// Examples for v1/docs/forms/components/layouts/fieldset.md. Each region is
// what the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormFieldSet("contact").
			Schema(
				FormInput("Email"),
				FormInput("Phone"),
			)
		// #endregion basic
	demo("fieldset-basic", basic)

	label :=
		// #region label
		FormFieldSet("contact").
			Label("How can we reach you?").
			SchemaColumnsFixed(2).
			Schema(
				FormInput("Email"),
				FormInput("Phone"),
			)
		// #endregion label
	demo("fieldset-label", label)

	hideBorder :=
		// #region hide-border
		FormFieldSet("contact").
			Label("How can we reach you?").
			HideBorder().
			Schema(
				FormInput("Email"),
				FormInput("Phone"),
			)
		// #endregion hide-border
	demo("fieldset-hide-border", hideBorder)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func fieldsetCallbacks() {
	// #region label-fn
	FormFieldSet("contact").
		LabelFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			return "How can we reach you?", nil
		})
	// #endregion label-fn

	// #region hide-border-fn
	FormFieldSet("contact").
		HideBorderFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return false, nil
		})
	// #endregion hide-border-fn
}

var _ = fieldsetCallbacks
