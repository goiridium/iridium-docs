package fields

import "github.com/goiridium/iridium/core/context/ctxform"

// Examples for v1/docs/forms/components/fields/radio.md. Each region is what
// the page shows, and the live example below it runs that exact code.

// #region drinks
// drinks keeps its options in the order they are listed.
func drinks() []Pair {
	return []Pair{
		{Key: "coffee", Value: "Coffee"},
		{Key: "tea", Value: "Tea"},
		{Key: "kombucha", Value: "Kombucha"},
	}
}

// #endregion drinks

func init() {
	options :=
		// #region options
		FormRadio("Drink").
			Options(drinks())
		// #endregion options
	demo("radio-options", options)

	unordered :=
		// #region options-unordered
		FormRadio("Drink").
			OptionsUnordered(map[string]string{
				"coffee":   "Coffee",
				"tea":      "Tea",
				"kombucha": "Kombucha",
			})
		// #endregion options-unordered
	demo("radio-options-unordered", unordered)

	descriptions :=
		// #region descriptions
		FormRadio("Drink").
			Options(drinks()).
			Descriptions(map[string]string{
				"coffee":   "Delicious.",
				"tea":      "Soothing.",
				"kombucha": "Great for gut health.",
			})
		// #endregion descriptions
	demo("radio-descriptions", descriptions)

	grouped :=
		// #region grouped
		FormRadio("Drink").
			Options(drinks()).
			Descriptions(map[string]string{
				"coffee":   "Delicious.",
				"tea":      "Soothing.",
				"kombucha": "Great for gut health.",
			}).
			Grouped()
		// #endregion grouped
	demo("radio-grouped", grouped)

	multiple :=
		// #region multiple
		FormRadio("Drinks").
			Options(drinks()).
			Multiple()
		// #endregion multiple
	demo("radio-multiple", multiple)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func radioCallbacks() {
	// #region options-fn
	FormRadio("Drink").
		OptionsFn(func(ctx *ctxform.Field[Account]) ([]Pair, error) {
			// A good spot to load your options from a database.
			return drinks(), nil
		})
	// #endregion options-fn

	// #region options-unordered-fn
	FormRadio("Drink").
		OptionsUnorderedFn(func(ctx *ctxform.Field[Account]) (map[string]string, error) {
			return map[string]string{
				"coffee":   "Coffee",
				"tea":      "Tea",
				"kombucha": "Kombucha",
			}, nil
		})
	// #endregion options-unordered-fn

	// #region descriptions-fn
	FormRadio("Drink").
		Options(drinks()).
		DescriptionsFn(func(ctx *ctxform.Field[Account]) (map[string]string, error) {
			if account, err := ctx.GetModel(); err == nil {
				return map[string]string{
					"coffee": "A great choice for you, " + account.Name + ".",
				}, nil
			}
			return map[string]string{
				"coffee": "A great choice.",
			}, nil
		})
	// #endregion descriptions-fn

	// #region grouped-fn
	FormRadio("Drink").
		GroupedFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return false, nil
		})
	// #endregion grouped-fn

	// #region multiple-fn
	FormRadio("Drinks").
		Options(drinks()).
		MultipleFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		}).
		DefaultValueAs([]string{"coffee", "tea"}) // a []string, as with Multiple()
	// #endregion multiple-fn
}

var _ = radioCallbacks
