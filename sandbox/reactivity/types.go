package reactivity

import "time"

// Snippets for v1/docs/forms/field_types.md. They compile, but nothing calls
// them; the page's live examples come from reactivity.go and live.go.
func typeExamples() {
	_ = Form().Schema(
		// #region nullable
		// A blank Age reaches your callback as nil instead of 0
		FormInput("Age").
			NullableInteger().
			Live().
			AfterStateUpdatedAs(func(state *int, ctx FieldContext) (*int, error) {
				if state == nil {
					return nil, nil // the user cleared the field
				}
				next := *state + 1
				return &next, nil
			}),
		// #endregion nullable

		// #region multiple
		FormSelect("Jobs").
			Multiple(). // several values: read them as a []string
			OptionsUnordered(map[string]string{"plumbing": "Plumbing", "roofing": "Roofing"}).
			AfterStateUpdatedAs(func(state []string, ctx FieldContext) ([]string, error) {
				return state, nil // every selected job, not just the first
			}),

		FormTime("Holidays").
			Range(). // the start and end days: read them as a []time.Time
			AfterStateUpdatedAs(func(state []time.Time, ctx FieldContext) ([]time.Time, error) {
				return state, nil
			}),
		// #endregion multiple
	)
}
