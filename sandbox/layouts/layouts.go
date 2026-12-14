package layouts

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/layouts/index.md (the methods every
// layout shares). Each region is what the page shows, and the live example
// below it runs that exact code.

func init() {
	demo("layouts-schema",
		// #region schema
		FormInput("Name"), // an input on the root form

		// a grid layout
		FormGrid("details").
			Schema(
				// an input inside "details"
				FormInput("Email"),

				// a card layout inside "details"
				FormCard("address").
					Label("Address").
					Schema(
						// an input inside "address" inside "details"
						FormInput("City"),
					),

				// a switch inside "details"
				FormSwitch("Newsletter"),
			),
		// #endregion schema
	)

	schemaColumnsFixed :=
		// #region schema-columns-fixed
		FormCard("contact").
			Label("Contact").
			SchemaColumnsFixed(3).
			Schema(
				FormInput("Name"),
				FormInput("Email"),
				FormInput("Phone"),
			)
		// #endregion schema-columns-fixed
	demo("layouts-schema-columns-fixed", schemaColumnsFixed)

	schemaColumns :=
		// #region schema-columns
		FormCard("contact").
			Label("Contact").
			SchemaColumns(map[string]int{
				"xs": 1, // phones: one column
				"sm": 2, // 640px and up: two columns
				"lg": 4, // 1024px and up: four columns
			}).
			Schema(
				FormInput("Name"),
				FormInput("Email"),
				FormInput("Phone"),
				FormInput("Website"),
			)
		// #endregion schema-columns
	demo("layouts-schema-columns", schemaColumns)

	demoForm("layouts-columns-fixed",
		// #region columns-fixed
		Form().
			SchemaColumnsFixed(3). // the form is a 3 column grid
			Schema(
				FormCard("contact").
					Label("Contact").
					ColumnSpanFixed(2). // the card takes up 2 of them
					Schema(
						FormInput("Email"),
					),
				FormCard("company").
					Label("Company"). // the default: 1 column
					Schema(
						FormInput("Company"),
					),
			),
		// #endregion columns-fixed
	)

	demoForm("layouts-column-span",
		// #region column-span
		Form().
			SchemaColumnsFixed(4).
			Schema(
				FormCard("contact").
					Label("Contact").
					ColumnSpan(map[string]int{
						"xs": 4, // full width on phones
						"sm": 3, // 3 of 4 columns from 640px up
					}).
					Schema(
						FormInput("Email"),
					),
				FormCard("company").
					Label("Company").
					ColumnSpan(map[string]int{
						"xs": 4,
						"sm": 1,
					}).
					Schema(
						FormInput("Company"),
					),
			),
		// #endregion column-span
	)

	demoForm("layouts-column-span-full",
		// #region column-span-full
		Form().
			SchemaColumnsFixed(3).
			Schema(
				FormInput("FirstName"),
				FormInput("LastName"),
				FormInput("Email"),
				FormCard("about").
					Label("About").
					ColumnSpanFull(). // takes the whole row, whatever the form's columns are
					Schema(
						FormTextArea("Bio"),
					),
			),
		// #endregion column-span-full
	)

	demo("layouts-hidden",
		// #region hidden-fn
		FormSwitch("ShowAddress").
			Label("Add an address").
			Live(),
		FormCard("address").
			Label("Address").
			HiddenFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
				show, err := ctx.GetAs[bool]("ShowAddress")
				return err != nil || !show, nil
			}).
			Schema(
				FormInput("Street"),
				FormInput("City"),
			),
		// #endregion hidden-fn
	)

	demo("layouts-visible",
		// #region visible-fn
		FormSwitch("ShowAddress").
			Label("Add an address").
			Live(),
		FormCard("address").
			Label("Address").
			VisibleFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
				show, _ := ctx.GetAs[bool]("ShowAddress")
				return show, nil
			}).
			Schema(
				FormInput("Street"),
				FormInput("City"),
			),
		// #endregion visible-fn
	)

	disabled :=
		// #region disabled
		FormCard("account").
			Label("Account").
			Disabled().
			Schema(
				FormInput("Email"),
				FormSwitch("Newsletter"),
			)
		// #endregion disabled
	demo("layouts-disabled", FormInput("Name"), disabled)

	attributes :=
		// #region attributes
		FormCard("contact").
			Label("Contact").
			Attributes(templ.Attributes{
				"data-section": "contact",
				"style":        "outline: 2px dashed var(--color-primary-500); outline-offset: 4px;",
			}).
			Schema(
				FormInput("Email"),
			)
		// #endregion attributes
	demo("layouts-attributes", attributes)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func layoutCallbacks() {
	// #region schema-columns-fixed-fn
	FormCard("contact").
		SchemaColumnsFixedFn(func(ctx *ctxform.Field[Profile]) (int, error) {
			return 3, nil
		})
	// #endregion schema-columns-fixed-fn

	// #region schema-columns-fn
	FormCard("contact").
		SchemaColumnsFn(func(ctx *ctxform.Field[Profile]) (map[string]int, error) {
			return map[string]int{
				"xs": 1,
				"lg": 6,
			}, nil
		})
	// #endregion schema-columns-fn

	// #region columns-fixed-fn
	FormCard("contact").
		ColumnSpanFixedFn(func(ctx *ctxform.Field[Profile]) (int, error) {
			return 2, nil
		})
	// #endregion columns-fixed-fn

	// #region column-span-fn
	FormCard("contact").
		ColumnSpanFn(func(ctx *ctxform.Field[Profile]) (map[string]int, error) {
			return map[string]int{
				"md": 3,
				"xl": 6,
			}, nil
		})
	// #endregion column-span-fn

	// #region hidden
	FormCard("address").
		Hidden()
	// #endregion hidden

	// #region visible
	FormCard("address").
		Visible() // the default

	FormCard("address").
		Visible(false) // same as Hidden()
	// #endregion visible

	// #region disabled-fn
	FormCard("account").
		DisabledFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return true, nil
		})
	// #endregion disabled-fn

	// #region attributes-fn
	FormCard("contact").
		AttributesFn(func(ctx *ctxform.Field[Profile]) (templ.Attributes, error) {
			return templ.Attributes{
				"data-section": "contact",
			}, nil
		})
	// #endregion attributes-fn
}

var _ = layoutCallbacks
