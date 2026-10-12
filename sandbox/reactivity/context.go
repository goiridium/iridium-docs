package reactivity

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Examples for the FieldContext section of v1/docs/forms/reactivity.md.

func init() {
	demo("reactivity-ctx-set",
		// #region ctx-set
		// Will run `AfterStateUpdated` if a user changes the `Name`
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				// get the first & last names
				names := strings.Split(state, " ")
				// set the "FirstName" field to the first name
				ctx.Set("FirstName", names[0])
				return state, nil
			}),

		// The value of `FirstName` is updated via
		// the `ctx.Set` function inside name's AfterStateUpdated callback
		FormInput("FirstName").
			Label("First Name"),
		// #endregion ctx-set
	)

	demo("reactivity-ctx-set-arr",
		// #region ctx-set-arr
		// Will automatically select all the models for a particular
		// car make, when the make is typed in (try "Honda" or "Toyota")
		FormInput("Make").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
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

	demo("reactivity-ctx-get",
		// #region ctx-get
		FormSwitch("UpperCase").
			Label("Upper case all content?"),

		FormTextArea("Content").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				if upper, _ := ctx.Get("UpperCase"); upper == "true" {
					return strings.ToUpper(state), nil
				}
				return state, nil
			}),
		// #endregion ctx-get
	)

	demo("reactivity-ctx-get-arr",
		// #region ctx-get-arr
		// This form field could have many values
		FormSelect("Jobs").
			Multiple().
			OptionsUnordered(map[string]string{
				"plumbing": "Plumbing", "roofing": "Roofing", "wiring": "Wiring",
			}),

		// We'll always make the first line of content be a list of the jobs selected.
		FormTextArea("Content").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				jobs, _ := ctx.GetArr("Jobs")

				header := "Write up on the following jobs: "
				if len(jobs) > 0 && !strings.HasPrefix(state, header) {
					state = header + strings.Join(jobs, ", ") + "\n" + state
				}
				return state, nil
			}),
		// #endregion ctx-get-arr
	)

	demo("reactivity-ctx-data",
		// #region ctx-data
		// The card's description prints whatever the form currently holds,
		// on every render
		FormCard("Values").
			DescriptionFn(func(ctx FieldContext) string {
				values := ctx.FormValues() // url.Values: RAW and unvalidated
				keys := slices.Sorted(maps.Keys(values))

				lines := make([]string, 0, len(keys))
				for _, key := range keys {
					lines = append(lines, fmt.Sprintf("%s=%q", key, values[key]))
				}
				return strings.Join(lines, " · ")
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
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			// The record this form is editing, loaded through the form's driver.
			// On a create page there's no record yet, so it's nil (and so is err).
			person, err := ctx.Record()
			if err != nil {
				return state, err
			}
			if person != nil && state != person.FirstName {
				Set(ctx, "Description", "Renamed from "+person.FirstName)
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
