package displayfields

import "github.com/goiridium/iridium-specs/sandbox/examples"

func init() {
	demo("display-key-value-basic",
		// #region key-value-basic
		DisplayKeyValue("Specs"), // a row per pair
		// #endregion key-value-basic
	)

	demo("display-key-value-labels",
		// #region key-value-labels
		DisplayKeyValue("Specs").
			Label("Specifications").
			KeyLabel("Attribute").
			ValueLabel("Detail"),
		// #endregion key-value-labels
	)

	empty :=
		// #region key-value-placeholder
		Form().
			Schema(
				DisplayKeyValue("Specs").
					Placeholder("No specifications yet"),
			)
		// #endregion key-value-placeholder
	examples.View("display-key-value-placeholder", empty.FillModel(seedling))
}
