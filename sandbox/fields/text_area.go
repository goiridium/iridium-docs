package fields

import "github.com/goiridium/iridium/core/context/ctxform"

// Examples for v1/docs/forms/components/fields/text_area.md. Each region is
// what the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormTextArea("Notes")
		// #endregion basic
	demo("text-area-basic", basic)

	placeholder :=
		// #region placeholder
		FormTextArea("Notes").
			Placeholder("Write your notes here")
		// #endregion placeholder
	demo("text-area-placeholder", placeholder)

	resizable :=
		// #region resizable
		FormTextArea("Notes").
			Resizable()
		// #endregion resizable
	demo("text-area-resizable", resizable)

	rows :=
		// #region rows
		FormTextArea("Notes").
			Rows(8)
		// #endregion rows
	demo("text-area-rows", rows)

	maxLength :=
		// #region max-length
		FormTextArea("Notes").
			MaxLength(100)
		// #endregion max-length
	demo("text-area-max-length", maxLength)

	minLength :=
		// #region min-length
		FormTextArea("Notes").
			MinLength(10)
		// #endregion min-length
	demo("text-area-min-length", minLength)

	spellCheck :=
		// #region spell-check
		FormTextArea("Notes").
			SpellCheck()
		// #endregion spell-check
	demo("text-area-spell-check", spellCheck)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func textAreaCallbacks() {
	// #region placeholder-fn
	FormTextArea("Notes").
		PlaceholderFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "Write your notes here", nil
		})
	// #endregion placeholder-fn

	// #region resizable-fn
	FormTextArea("Notes").
		ResizableFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return false, nil
		})
	// #endregion resizable-fn

	// #region rows-fn
	FormTextArea("Notes").
		RowsFn(func(ctx *ctxform.Field[Account]) (uint, error) {
			return 4, nil
		})
	// #endregion rows-fn

	// #region max-length-fn
	FormTextArea("Notes").
		MaxLengthFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 200, nil
		})
	// #endregion max-length-fn

	// #region min-length-fn
	FormTextArea("Notes").
		MinLengthFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 10, nil
		})
	// #endregion min-length-fn

	// #region spell-check-fn
	FormTextArea("Notes").
		SpellCheckFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion spell-check-fn
}

var _ = textAreaCallbacks
