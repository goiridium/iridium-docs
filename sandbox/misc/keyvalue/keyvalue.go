package keyvalue

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/rules"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Each region is what the page shows, and the live example below it runs that
// exact code.

// lamp is the product the live examples start from, as a driver would load it.
func lamp(ctx *ctxform.FormSubmit[Product]) (*Product, error) {
	return &Product{
		Name: "Desk lamp",
		Attributes: []Pair{
			{Key: "Colour", Value: "Brass"},
			{Key: "Bulb", Value: "E27"},
			{Key: "Height", Value: "45 cm"},
		},
	}, nil
}

// demo serves fields as the docs example <slug>, filled with lamp.
func demo(slug string, fields ...field.IFormFieldResolvable[Product]) {
	examples.Form(slug, Form().FillModel(lamp).Schema(fields...))
}

func init() {
	demo("key-value-basic",
		// #region basic
		FormInput("Name"),
		// One row per pair in Product.Attributes
		FormKeyValue("Attributes"),
		// #endregion basic
	)

	empty :=
		// #region empty
		Form().
			Schema(
				FormInput("Name"),
				FormKeyValue("Attributes"),
			)
		// #endregion empty
	examples.Form("key-value-empty", empty)

	demo("key-value-labels",
		// #region labels
		FormKeyValue("Attributes").
			Label("Specifications").
			KeyLabel("Attribute").
			ValueLabel("Detail").
			KeyPlaceholder("e.g. Colour").
			ValuePlaceholder("e.g. Blue").
			AddLabel("Add attribute"),
		// #endregion labels
	)

	demo("key-value-reorderable",
		// #region reorderable
		FormKeyValue("Attributes").
			Reorderable(), // drag a row by its handle
		// #endregion reorderable
	)

	demo("key-value-deletable",
		// #region deletable
		FormKeyValue("Attributes").
			Deletable(false), // no delete buttons, and the server refuses a delete
		// #endregion deletable
	)

	minMax :=
		// #region min-max
		Form().
			Schema(
				FormKeyValue("Attributes").
					MinCount(1). // always one row, so at least one pair
					MaxCount(3), // the add button goes away at three
			)
		// #endregion min-max
	examples.Form("key-value-min-max", minMax)

	demo("key-value-rules",
		// #region rules
		FormKeyValue("Attributes").
			KeyRules(rules.AlphaDash(), rules.MaxLength(20)).
			ValueRules(rules.Required()), // values may be empty without this
		// #endregion rules
	)
}
