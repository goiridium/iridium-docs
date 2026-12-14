package repeater

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/forms/relations"
)

// Examples for v1/docs/forms/components/layouts/repeater.md. Each region is
// what the page shows, and the live example below it runs that exact code.

// ada is the person the live examples start from, as a driver would load her.
func ada(ctx *ctxform.FormSubmit[relations.Person]) (*relations.Person, error) {
	return &relations.Person{
		Name: "Ada",
		Appointments: []relations.Appointment{
			{Name: "Dentist", At: "Tue 10:00"},
			{Name: "Haircut", At: "Fri 16:30"},
		},
	}, nil
}

// demo serves fields as the docs example <slug>, filled with ada.
func demo(slug string, fields ...field.IFormFieldResolvable[relations.Person]) {
	examples.Form(slug, Form().FillModel(ada).Schema(fields...))
}

func init() {
	demo("repeater-basic",
		// #region basic
		FormInput("Name"),
		// One card per element of Person.Appointments
		FormRepeater("Appointments").
			Schema(
				FormInput("Name"),
				FormInput("At").Label("When"),
			),
		// #endregion basic
	)

	empty :=
		// #region empty
		Form().
			Schema(
				FormInput("Name"),
				FormRepeater("Appointments").
					Schema(
						FormInput("Name").Required(),
						FormInput("At").Label("When"),
					),
			)
		// #endregion empty
	examples.Form("repeater-empty", empty)

	demo("repeater-label",
		// #region label
		FormRepeater("Appointments").
			Label("Upcoming appointments").
			Schema(
				FormInput("Name"),
			),
		// #endregion label
	)

	demo("repeater-columns",
		// #region columns
		FormRepeater("Appointments").
			SchemaColumnsFixed(2). // each card is a 2 column grid
			Schema(
				FormInput("Name"),
				FormInput("At").Label("When"),
			),
		// #endregion columns
	)

	demo("repeater-actions",
		// #region actions
		FormRepeater("Appointments").
			Reorderable(). // a drag handle on each card
			Deletable().   // a delete button on each card
			Duplicable().  // a duplicate button on each card
			Schema(
				FormInput("Name"),
				FormInput("At").Label("When"),
			),
		// #endregion actions
	)

	demo("repeater-actions-fn",
		// #region actions-fn
		FormInput("Name").Live(),
		FormRepeater("Appointments").
			// Only allow deleting while the person has a name
			DeletableFn(func(ctx *ctxform.Field[relations.Person]) (bool, error) {
				name, _ := ctx.GetAs[string]("Name")
				return name != "", nil
			}).
			Schema(
				FormInput("Name"),
			),
		// #endregion actions-fn
	)

	demo("repeater-count",
		// #region count
		FormRepeater("Appointments").
			Deletable().
			MinCount(1). // always at least one card
			MaxCount(3). // and no more than three
			Schema(
				FormInput("Name"),
			),
		// #endregion count
	)

	demo("repeater-fixed",
		// #region fixed
		FormRepeater("Appointments").
			FixedCount(3). // exactly three cards: no add or delete buttons
			Schema(
				FormInput("Name"),
			),
		// #endregion fixed
	)

	demo("repeater-collapsible",
		// #region collapsible
		FormRepeater("Appointments").
			Collapsible(). // a toggle on each card folds it
			Schema(
				FormInput("Name"),
				FormInput("At").Label("When"),
			),
		// #endregion collapsible
	)

	demo("repeater-disabled",
		// #region disabled
		FormRepeater("Appointments").
			Disabled().
			Deletable(). // has no effect while disabled
			Schema(
				FormInput("Name"),
			),
		// #endregion disabled
	)

	demo("repeater-path-inward",
		// #region path-inward
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[relations.Person]) (string, error) {
				// The first card is [0], the second [1], ...
				// A row that doesn't exist returns an error.
				_ = ctx.Set("Appointments/[0]/Name", "Coffee with "+state)
				return state, nil
			}),
		FormRepeater("Appointments").
			Schema(
				FormInput("Name"),
				FormInput("At").Label("When"),
			),
		// #endregion path-inward
	)

	demo("repeater-path-relative",
		// #region path-relative
		FormRepeater("Appointments").
			Schema(
				FormInput("Name").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxform.Field[relations.Person]) (string, error) {
						// A field in the same card: no index needed
						_ = ctx.Set("At", "To be confirmed")
						return state, nil
					}),
				FormInput("At").Label("When"),
			),
		// #endregion path-relative
	)

	demo("repeater-path-between",
		// #region path-between
		FormRepeater("Appointments").
			Schema(
				FormInput("Name").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxform.Field[relations.Person]) (string, error) {
						// '..' steps out of this card, into the repeater,
						// where the cards are [0], [1], ...
						_ = ctx.Set("../[0]/At", "Reschedule: "+state+" changed")
						return state, nil
					}),
				FormInput("At").Label("When"),
			),
		// #endregion path-between
	)

	demo("repeater-path-outward",
		// #region path-outward
		FormInput("Name"),
		FormRepeater("Appointments").
			Schema(
				FormInput("Name").
					Live().
					AfterStateUpdated(func(state string, ctx *ctxform.Field[relations.Person]) (string, error) {
						// One '..' out of the card, another out of the repeater
						_ = ctx.Set("../../Name", "Busy with "+state)
						return state, nil
					}),
			),
		// #endregion path-outward
	)
}
