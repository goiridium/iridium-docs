package fields

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/field/components/config"
)

// Examples for v1/docs/forms/components/fields/text.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormInput("Name")
		// #endregion basic
	demo("text-basic", basic)

	demo("text-types",
		// #region types
		FormInput("Name").Text(), // default, not required
		FormInput("Email").Email(),
		FormInput("Website").URL(),
		FormInput("Password").Password(),
		FormInput("Quantity").Number(),
		FormInput("Phone").Telephone(),
		// #endregion types
	)

	typeFn :=
		// #region type-fn
		FormInput("Birthday").
			TypeFn(func(ctx FieldContext) config.InputType {
				return "date"
			})
		// #endregion type-fn
	demo("text-type-fn", typeFn)

	step :=
		// #region step
		FormInput("Quantity").
			Number().
			NumericStep(10)
		// #endregion step
	demo("text-step", step)

	maxValue :=
		// #region max-value
		FormInput("Seats").
			Number().
			MaxValue(100)
		// #endregion max-value
	demo("text-max-value", maxValue)

	minValue :=
		// #region min-value
		FormInput("Budget").
			Number().
			MinValue(100)
		// #endregion min-value
	demo("text-min-value", minValue)

	prefix :=
		// #region prefix-icon
		FormInput("Name").
			PrefixIcon(icons.Users)
		// #endregion prefix-icon
	postfix :=
		// #region postfix-icon
		FormInput("Website").
			PostfixIcon(icons.Star)
		// #endregion postfix-icon
	demo("text-icons", prefix, postfix)

	maxLength :=
		// #region max-length
		FormInput("Username").
			MaxLength(12)
		// #endregion max-length
	demo("text-max-length", maxLength)

	minLength :=
		// #region min-length
		FormInput("Username").
			MinLength(3)
		// #endregion min-length
	demo("text-min-length", minLength)

	length :=
		// #region length
		FormInput("Code").
			Length(6)
		// #endregion length
	demo("text-length", length)

	placeholder :=
		// #region placeholder
		FormInput("Name").
			Placeholder("Ada Lovelace")
		// #endregion placeholder
	demo("text-placeholder", placeholder)
}

// The callback forms and the options that don't change what you see. They
// aren't served, but they compile with everything above so they can't drift.
func textCallbacks() {
	// #region step-fn
	FormInput("Quantity").
		Number().
		NumericStepFn(func(ctx FieldContext) float64 {
			return 100
		})
	// #endregion step-fn

	// #region max-value-fn
	FormInput("Seats").
		Number().
		MaxValueFn(func(ctx FieldContext) float64 {
			return 1000
		})
	// #endregion max-value-fn

	// #region min-value-fn
	FormInput("Budget").
		Number().
		MinValueFn(func(ctx FieldContext) float64 {
			return -1000
		})
	// #endregion min-value-fn

	// #region modes
	FormInput("Name").
		ModeText(). // default, not required
		ModeDecimal().
		ModeEmail().
		ModeNone().
		ModeNumeric().
		ModeSearch().
		ModeTelephone().
		ModeURL()
	// #endregion modes

	// #region mode-fn
	FormInput("Name").
		ModeFn(func(ctx FieldContext) config.InputMode {
			return "numeric"
		})
	// #endregion mode-fn

	// #region autocomplete
	FormInput("Name").
		Autocomplete()
	// #endregion autocomplete

	// #region autocomplete-fn
	FormInput("Name").
		AutocompleteFn(func(ctx FieldContext) bool {
			return true
		})
	// #endregion autocomplete-fn

	// #region max-length-fn
	FormInput("Username").
		MaxLengthFn(func(ctx FieldContext) int {
			return 1000
		})
	// #endregion max-length-fn

	// #region min-length-fn
	FormInput("Username").
		MinLengthFn(func(ctx FieldContext) int {
			return 1
		})
	// #endregion min-length-fn

	// #region length-fn
	FormInput("Code").
		LengthFn(func(ctx FieldContext) int {
			return 24
		})
	// #endregion length-fn

	// #region placeholder-fn
	FormInput("Name").
		PlaceholderFn(func(ctx FieldContext) string {
			return "Your placeholder text"
		})
	// #endregion placeholder-fn
}

var _ = textCallbacks
