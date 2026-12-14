package fields

import (
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/rules"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/fields/index.md, the methods every
// field shares. Each region is what the page shows, and the live example below
// it runs that exact code.

func init() {
	label :=
		// #region label
		FormInput("Name").
			Label("Your Name")
		// #endregion label
	demo("fields-label", FormInput("Username"), label)

	tooltip :=
		// #region tooltip
		FormInput("Username").
			Tooltip("This is how other users will see you.")
		// #endregion tooltip
	description :=
		// #region description
		FormInput("Email").
			Description("We'll never share your email with anyone.")
		// #endregion description
	demo("fields-tooltip-description", tooltip, description)

	inline :=
		// #region inline
		FormInput("Name").
			Inline()
		// #endregion inline
	demo("fields-inline", inline, FormSwitch("Active").Inline())

	defaultValue :=
		// #region default-value
		FormInput("Name").
			DefaultValue("Joe Smith")
		// #endregion default-value
	defaultMultiple :=
		// #region default-value-multiple
		FormSelect("Cities").
			Options([]Pair{
				{Key: "toronto", Value: "Toronto"},
				{Key: "montreal", Value: "Montreal"},
				{Key: "calgary", Value: "Calgary"},
			}).
			Multiple().
			DefaultValueAs([]string{"toronto", "calgary"})
		// #endregion default-value-multiple
	demo("fields-default-value", defaultValue, defaultMultiple)

	demo("fields-disabled",
		// #region disabled
		FormInput("Name").
			DefaultValue("Ada Lovelace").
			Disabled(),
		// #endregion disabled
		// #region read-only
		FormInput("Username").
			DefaultValue("ada").
			ReadOnly(),
		// #endregion read-only
		// #region dehydrated
		FormInput("Email").
			DefaultValue("ada@example.com").
			ReadOnly().
			Dehydrated(), // still saved to the model
		// #endregion dehydrated
		FormInput("Website"),
	)

	demo("fields-hidden",
		// #region visible-fn
		FormSwitch("Active").
			Label("Has a website?").
			Live(),
		FormInput("Website").
			VisibleFn(func(ctx *ctxform.Field[Account]) (bool, error) {
				active, err := ctx.GetAs[bool]("Active")
				return err == nil && active, nil
			}),
		// #endregion visible-fn
	)

	examples.Form("fields-column-span",
		// #region column-span-form
		Form().
			SchemaColumnsFixed(3).
			Schema(
				FormInput("Name").
					ColumnSpanFixed(1),
				FormInput("Username").
					ColumnSpanFixed(2),
				FormTextArea("Bio").
					ColumnSpanFull(),
			),
		// #endregion column-span-form
	)

	demo("fields-live",
		// #region live
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Account]) (string, error) {
				username := strings.ToLower(strings.ReplaceAll(state, " ", "."))
				return state, ctx.Set("Username", username)
			}),
		FormInput("Username"),
		// #endregion live
	)

	demo("fields-required",
		// #region required
		FormInput("Name").
			Required(),
		// #endregion required
		// #region hide-required
		FormInput("Username").
			Required().
			HideRequired(), // still required, just no asterisk
		// #endregion hide-required
	)

	rulesExample :=
		// #region rules
		FormInput("Username").
			Rules(
				rules.Required(),
				rules.Ascii(),
				rules.StartsWith("joe"),
			)
		// #endregion rules
	demo("fields-rules", rulesExample)

	mutate :=
		// #region mutate-state-before-validate
		FormInput("Username").
			StartsWith("joe").
			MutateStateBeforeValidation(func(state string, ctx *ctxform.Field[Account]) (string, error) {
				// Lower-case before validating (and saving): "Joe" passes too.
				return strings.ToLower(state), nil
			})
		// #endregion mutate-state-before-validate
	demo("fields-mutate-state", mutate)
}

// The callback forms and the methods that don't change what you see. They
// aren't served, but they compile with everything above so they can't drift.
func commonCallbacks() {
	// #region label-fn
	FormInput("Name").
		LabelFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "Your Name", nil
		})
	// #endregion label-fn

	// #region tooltip-fn
	FormInput("Username").
		TooltipFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "This is how other users will see you.", nil
		})
	// #endregion tooltip-fn

	// #region description-fn
	FormInput("Email").
		DescriptionFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "We'll never share your email with anyone.", nil
		})
	// #endregion description-fn

	// #region inline-fn
	FormInput("Name").
		InlineFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion inline-fn

	// #region default-value-fn
	FormInput("Name").
		DefaultValueFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "Harry Smith", nil
		})
	// #endregion default-value-fn

	// #region disabled-fn
	FormInput("Name").
		DisabledFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return ctx.HasModel(), nil // e.g. lock the name once the record exists
		})
	// #endregion disabled-fn

	// #region read-only-fn
	FormInput("Username").
		ReadOnlyFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion read-only-fn

	// #region dehydrated-fn
	FormInput("Email").
		ReadOnly().
		DehydratedFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion dehydrated-fn

	// #region hidden
	FormInput("Name").
		Hidden()
	// #endregion hidden

	// #region hidden-fn
	FormInput("Name").
		HiddenFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion hidden-fn

	// #region visible
	FormInput("Name").
		Visible() // the default

	FormInput("Name").
		Visible(false) // same as Hidden()
	// #endregion visible

	// #region column-span-fixed
	FormInput("Name").
		ColumnSpanFixed(2)
	// #endregion column-span-fixed

	// #region column-span-full
	FormInput("Name").
		ColumnSpanFull()
	// #endregion column-span-full

	// #region column-span-fixed-fn
	FormInput("Name").
		ColumnSpanFixedFn(func(ctx *ctxform.Field[Account]) (int, error) {
			return 2, nil
		})
	// #endregion column-span-fixed-fn

	// #region column-span
	FormInput("Name").
		ColumnSpan(map[string]int{
			"xs": 2,
			"sm": 3,
			"md": 4,
			"lg": 5,
			"xl": 6,
		})
	// #endregion column-span

	// #region column-span-fn
	FormInput("Name").
		ColumnSpanFn(func(ctx *ctxform.Field[Account]) (map[string]int, error) {
			return map[string]int{
				"xs": 2,
				"sm": 3,
				"md": 4,
				"lg": 5,
				"xl": 6,
			}, nil
		})
	// #endregion column-span-fn

	// #region live-fn
	FormInput("Name").
		LiveFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return true, nil
		})
	// #endregion live-fn

	// #region after-state-updated
	FormInput("Name").
		AfterStateUpdated(func(state string, ctx *ctxform.Field[Account]) (string, error) {
			// runs when a user changes this field (with Live), or when
			// another field Sets it during a reactivity chain
			return state, nil
		})
	// #endregion after-state-updated

	// #region after-state-updated-arr
	FormSelect("Cities").
		Multiple().
		AfterStateUpdatedAs(func(state []string, ctx *ctxform.Field[Account]) ([]string, error) {
			// the raw values, exactly as the form holds them
			return state, nil
		})
	// #endregion after-state-updated-arr

	// #region debounce
	FormInput("Name").
		Live().
		Debounce(250 * time.Millisecond) // Trigger Live after 250ms of no interaction
	// #endregion debounce

	// #region required-fn
	FormInput("Name").
		RequiredFn(func(ctx *ctxform.Field[Account]) (bool, error) {
			return !ctx.HasModel(), nil // e.g. only required when creating
		})
	// #endregion required-fn

	// #region rules-fn
	FormInput("Username").
		RulesFn(func(ctx *ctxform.Field[Account]) ([]*rules.Rule, error) {
			if ctx.HasModel() {
				return []*rules.Rule{rules.Required()}, nil
			}
			return nil, nil
		})
	// #endregion rules-fn

	// #region attributes
	FormInput("Name").
		Attributes(map[string]any{
			"x-on:click": "console.log('hello')",
		})
	// #endregion attributes

	// #region attributes-fn
	FormInput("Name").
		AttributesFn(func(ctx *ctxform.Field[Account]) (templ.Attributes, error) {
			if ctx.HasModel() {
				return templ.Attributes{
					"data-editing": true,
				}, nil
			}
			return templ.Attributes{}, nil
		})
	// #endregion attributes-fn

	// #region mutate-state-before-fill
	FormInput("Name").
		MutateStateBeforeFill(func(state string, ctx *ctxform.Field[Account]) (string, error) {
			// Force an upper case before the form is filled
			return strings.ToUpper(state), nil
		})
	// #endregion mutate-state-before-fill

	// #region format-state-using
	FormInput("Phone").
		FormatStateUsing(func(state string, ctx *ctxform.Field[Account]) (string, error) {
			return strings.TrimSpace(state), nil
		})
	// #endregion format-state-using

	// #region broadcast
	FormSelect("Status").
		Broadcast()
	// #endregion broadcast
}

var _ = commonCallbacks
