package layouts

// Examples for v1/docs/forms/components/layouts/grid.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormGrid("contact").
			Schema(
				FormInput("Email"),
				FormInput("Phone"),
			)
		// #endregion basic
	demo("grid-basic", FormInput("Name"), basic)

	demo("grid-columns",
		// #region columns
		FormGrid("address").
			SchemaColumnsFixed(4). // a 4 column grid
			Schema(
				FormInput("Street").
					ColumnSpanFull(), // the whole row
				FormInput("City").
					ColumnSpanFixed(2), // half the row
				FormInput("Province"), // 1 column, the default
				FormInput("PostalCode"),
			),
		// #endregion columns
	)

	demo("grid-responsive",
		// #region responsive
		FormGrid("contact").
			SchemaColumns(map[string]int{
				"xs": 1, // one column on phones
				"sm": 3, // three columns from 640px up
			}).
			Schema(
				FormInput("FirstName"),
				FormInput("LastName"),
				FormInput("Email").
					ColumnSpan(map[string]int{
						"xs": 1, // full width while there's one column
						"sm": 2, // two of the three columns from 640px up
					}),
				FormInput("Phone"),
			),
		// #endregion responsive
	)

	demo("grid-clamped",
		// #region clamped
		FormGrid("contact").
			SchemaColumnsFixed(2).
			Schema(
				FormInput("Email").
					ColumnSpanFixed(5), // only 2 columns to span, so it spans 2
				FormInput("FirstName"),
				FormInput("LastName"),
			),
		// #endregion clamped
	)

	demo("grid-nested",
		// #region nested
		FormGrid("person").
			SchemaColumnsFixed(2).
			Schema(
				FormInput("FirstName"),
				FormInput("LastName"),
				// a grid inside a grid
				FormGrid("contact").
					ColumnSpanFull().
					SchemaColumnsFixed(3).
					Schema(
						FormInput("Email"),
						FormInput("Phone"),
						FormInput("Website"),
					),
			),
		// #endregion nested
	)
}
