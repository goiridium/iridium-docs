package fields

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields/config"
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
			TypeFn(func(ctx *ctxform.Field[Account]) (config.InputType, error) {
				return "date", nil
			})
		// #endregion type-fn
	demo("text-type-fn", typeFn)

	demo("text-numeric-types",
		// #region numeric-types
		FormInput("Quantity").
			Integer(), // whole numbers only
		FormInput("Price").
			Float(), // decimals allowed
		// #endregion numeric-types
	)

	clearable :=
		// #region clearable
		FormInput("Search").
			Clearable()
		// #endregion clearable
	demo("text-clearable", clearable)

	visualPassword :=
		// #region visual-password
		FormInput("Code").
			VisualPassword()
		// #endregion visual-password
	demo("text-visual-password", FormInput("Password").Password(), visualPassword)

	pattern :=
		// #region pattern
		FormInput("Code").
			Pattern("[A-Z]{3}-[0-9]{3}"). // e.g. ABC-123
			Placeholder("ABC-123")
		// #endregion pattern
	demo("text-pattern", pattern)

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
	// #region type
	FormInput("Birthday").
		Type("date")
	// #endregion type

	// #region nullable-numbers
	// Inputs that may be empty. An As callback that reads them as a
	// *int / *float32 gets nil for an empty input.
	FormInput("Quantity").
		NullableInteger()
	FormInput("Price").
		NullableFloat()
	// #endregion nullable-numbers

	// #region clearable-fn
	FormInput("Search").
		ClearableFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion clearable-fn

	// #region visual-password-fn
	FormInput("Code").
		VisualPasswordFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion visual-password-fn

	// #region pattern-fn
	FormInput("Code").
		PatternFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "[0-9]+", nil // return "" for no pattern
		})
	// #endregion pattern-fn

	// #region mode
	FormInput("Name").
		Mode("numeric")
	// #endregion mode

	// #region step-fn
	FormInput("Quantity").
		Number().
		NumericStepFn(func(ctx *ctxform.Field[Account]) (float64, error) {
			return 100, nil
		})
	// #endregion step-fn

	// #region max-value-fn
	FormInput("Seats").
		Number().
		MaxValueFn(func(ctx *ctxform.Field[Account]) (float64, error) {
			return 1000, nil
		})
	// #endregion max-value-fn

	// #region min-value-fn
	FormInput("Budget").
		Number().
		MinValueFn(func(ctx *ctxform.Field[Account]) (float64, error) {
			return -1000, nil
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
		ModeFn(func(ctx *ctxform.Field[Account]) (config.InputMode, error) {
			return "numeric", nil
		})
	// #endregion mode-fn

	// #region autocomplete
	FormInput("Email").
		Autocomplete("email")

	FormInput("Phone").
		Autocomplete("shipping", "tel")
	// #endregion autocomplete

	// #region autocomplete-fn
	FormInput("Name").
		AutocompleteFn(func(ctx *ctxform.Field[Account]) (string, error) {
			if ctx.HasModel() {
				return "off", nil // editing somebody else's account
			}
			return "name", nil
		})
	// #endregion autocomplete-fn

	// #region keep-spaces
	FormInput("Code").
		KeepSpaces()
	// #endregion keep-spaces

	// #region keep-spaces-fn
	FormInput("Code").
		KeepSpacesFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return ctx.HasModel(), nil
		})
	// #endregion keep-spaces-fn

	// #region max-length-fn
	FormInput("Username").
		MaxLengthFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 1000, nil
		})
	// #endregion max-length-fn

	// #region min-length-fn
	FormInput("Username").
		MinLengthFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 1, nil
		})
	// #endregion min-length-fn

	// #region length-fn
	FormInput("Code").
		LengthFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 24, nil
		})
	// #endregion length-fn

	// #region placeholder-fn
	FormInput("Name").
		PlaceholderFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "Your placeholder text", nil
		})
	// #endregion placeholder-fn
}

var _ = textCallbacks
