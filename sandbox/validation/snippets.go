package validation

// Snippets for v1/docs/forms/validation.md that compile but aren't served as
// live examples.

func valueArraysSnippet() {
	// #region value-arrays-data
	data := map[string][]string{
		"Name": {"Joe"},
	}
	// #endregion value-arrays-data
	_ = data

	_ =
		// #region value-arrays-rule
		FormInput("Name").
			MaxLength(5)
	// #endregion value-arrays-rule
}

func uniqueSnippet() {
	_ =
		// #region unique
		FormInput("Email").
			Email().
			Required().
			Unique()
	// #endregion unique
}

func noImplicitRulesSnippet() {
	_ =
		// #region no-implicit
		// The implicit `In` rule is no longer applied,
		// so the server won't check the selected keys for you anymore.
		FormSelect("Jobs").
			NoImplicitRules().
			OptionsUnordered(map[string]string{
				"engineer": "Engineer",
				"lawyer":   "Lawyer",
			})
	// #endregion no-implicit
}
