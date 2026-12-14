package reactivity

import (
	"fmt"
	"github.com/goiridium/iridium/core/context/ctxform"
	"maps"
	"slices"
	"strings"
)

// Examples for the field context section of v1/docs/forms/reactivity.md.

func init() {

	demo("reactivity-ctx-set-arr",
		// #region ctx-set-arr
		// Will automatically select all the models for a particular
		// car make, when the make is typed in (try "Honda" or "Toyota")
		FormInput("Make").
			Live().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
				// Example method
				ids := GetModelIdsByCarMake(state)

				ctx.SetArr("Models", ids)
				return state, nil
			}),

		// This field contains all the models
		FormSelect("Models").
			Multiple().
			OptionsUnordered(map[string]string{
				"civic": "Civic", "accord": "Accord", "corolla": "Corolla", "camry": "Camry",
			}),
		// #endregion ctx-set-arr
	)

	demo("reactivity-ctx-data",
		// #region ctx-data
		// The card's description prints whatever the form currently holds,
		// on every render
		FormCard("Values").
			DescriptionFn(func(ctx *ctxform.Field[Person]) (string, error) {
				values := ctx.FormValues() // url.Values: RAW and unvalidated
				keys := slices.Sorted(maps.Keys(values))

				lines := make([]string, 0, len(keys))
				for _, key := range keys {
					lines = append(lines, fmt.Sprintf("%s=%q", key, values[key]))
				}
				return strings.Join(lines, " · "), nil
			}).
			Schema(
				FormInput("Name").
					Live(),
				FormInput("City").
					Live().
					EndsWith("ville"), // Type "Toronto": City fails, FormValues still has it
			),
		// #endregion ctx-data
	)
}

// Only illustrates an API: there's no stored record behind the examples.
func contextExamples() {
	// #region ctx-model
	FormInput("FirstName").
		Live().
		AfterStateUpdated(func(state string, ctx *ctxform.Field[Person]) (string, error) {
			// The record this form is editing, loaded through the form's driver.
			// On a create page there's no record yet, so it's nil (and so is err).
			person, err := ctx.Record()
			if err != nil {
				return state, err
			}
			if person != nil && state != person.FirstName {
				ctx.Set("Description", "Renamed from "+person.FirstName)
			}
			return state, nil
		})
	// #endregion ctx-model
}

var _ = contextExamples

// GetModelIdsByCarMake stands in for a lookup in your own data.
func GetModelIdsByCarMake(make string) []string {
	return map[string][]string{"honda": {"civic", "accord"}, "toyota": {"corolla", "camry"}}[strings.ToLower(make)]
}
