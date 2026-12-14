package fields

import "github.com/goiridium/iridium/core/context/ctxform"

// Examples for v1/docs/forms/components/fields/range.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormRange("Volume")
		// #endregion basic
	demo("range-basic", basic)

	maximum :=
		// #region max
		FormRange("Volume").
			Max(250)
		// #endregion max
	demo("range-max", maximum)

	minimum :=
		// #region min
		FormRange("Volume").
			Min(25)
		// #endregion min
	demo("range-min", minimum)

	step :=
		// #region step
		FormRange("Volume").
			Step(5)
		// #endregion step
	demo("range-step", step)

	decimal :=
		// #region decimal
		FormRange("Price").
			Min(0).
			Max(1).
			Step(0.05)
		// #endregion decimal
	demo("range-decimal", decimal)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func rangeCallbacks() {
	// #region max-fn
	FormRange("Volume").
		MaxFn(func(ctx *ctxform.Field[Account]) (float64, error) {
			return 250, nil
		})
	// #endregion max-fn

	// #region min-fn
	FormRange("Volume").
		MinFn(func(ctx *ctxform.Field[Account]) (float64, error) {
			return -100, nil
		})
	// #endregion min-fn

	// #region step-fn
	FormRange("Volume").
		StepFn(func(ctx *ctxform.Field[Account]) (float64, error) {
			return 10, nil
		})
	// #endregion step-fn
}

var _ = rangeCallbacks
