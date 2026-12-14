package fields

import "github.com/goiridium/iridium/core/context/ctxform"

// Examples for v1/docs/forms/components/fields/switch.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormSwitch("Active")
		// #endregion basic
	demo("switch-basic", basic)

	checkbox :=
		// #region checkbox
		FormSwitch("Active").
			Checkbox()
		// #endregion checkbox
	demo("switch-checkbox", checkbox)

	accepted :=
		// #region accepted
		FormSwitch("Terms").
			Label("I accept the terms and conditions").
			Checkbox().
			Accepted()
		// #endregion accepted
	demo("switch-accepted", accepted)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func switchCallbacks() {
	// #region checkbox-fn
	FormSwitch("Active").
		CheckboxFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion checkbox-fn
}

var _ = switchCallbacks
