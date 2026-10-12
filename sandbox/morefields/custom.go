package morefields

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"
)

// Examples for v1/docs/forms/components/fields/custom.md. Each region is what
// the page shows, and the live example below it runs that exact code.
// planPicker lives in custom.templ.

func init() {
	component :=
		// #region component
		FormCustom("Banner").
			Component(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, `<p class="ir-card" style="padding: 1rem;">Hey! This is a custom field.</p>`)
				return err
			})).
			ReadOnly() // it has no input of its own, see below
		// #endregion component
	demo("custom-component", component, FormInput("Name"))

	componentFn :=
		// #region component-fn
		FormCustom("Greeting").
			ComponentFn(func(ctx FieldContext) templ.Component {
				name, _ := ctx.GetRaw("Name") // another field's current value
				if name == "" {
					name = "stranger"
				}
				return templ.Raw(fmt.Sprintf(`<p>Hello, %s!</p>`, templ.EscapeString(name)))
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
			ComponentFn(func(ctx FieldContext) templ.Component {
				// This field's own value. Get/GetRaw would resolve this field
				// again, from inside its own callback.
				selected := ctx.FormValues().Get("Plan")
				if selected == "" {
					selected = "Starter" // always post a value, see below
				}
				return planPicker("Plan", selected)
			})
		// #endregion templ-field
	demo("custom-templ-field", picker)
}
