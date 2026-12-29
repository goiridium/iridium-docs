package morefields

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/fields/custom.md. Each region is what
// the page shows, and the live example below it runs that exact code.
// planPicker lives in custom.templ.

func init() {
	component :=
		// #region component
		FormCustom("Banner").
			Component(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, `<p class="ir-card" style="padding: 1rem;">This is a custom field.</p>`)
				return err
			})).
			ReadOnly() // it only shows something: no input of its own
		// #endregion component
	demo("custom-component", component, FormInput("Name"))

	componentFn :=
		// #region component-fn
		FormCustom("Greeting").
			ComponentFn(func(ctx *ctxform.Field[Booking]) (templ.Component, error) {
				name, _ := ctx.GetRaw("Name") // another field's current value
				if name == "" {
					name = "stranger"
				}
				return templ.Raw(fmt.Sprintf(`<p>Hello, %s.</p>`, templ.EscapeString(name))), nil
			}).
			ReadOnly()
		// #endregion component-fn
	demo("custom-component-fn",
		FormInput("Name").Live(),
		componentFn,
	)

	picker :=
		// #region templ-field
		FormCustom("Plan").
			ComponentFn(func(ctx *ctxform.Field[Booking]) (templ.Component, error) {
				// This field's own current value
				selected, _ := ctx.GetRaw("Plan")
				if selected == "" {
					selected = "Starter" // always post a value, see below
				}
				// The name its input posts under: "Plan"
				return planPicker(ctx.FieldPath(), selected), nil
			})
		// #endregion templ-field
	demo("custom-templ-field", picker)
}
