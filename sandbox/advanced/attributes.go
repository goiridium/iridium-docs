package advanced

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/fields"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/advanced/attributes.md. Each region is what the page
// shows, and the live example below it runs that exact code.

// demo serves fields as the docs example <slug>.
func demo(slug string, schema ...field.IFormFieldResolvable[fields.Account]) {
	examples.Form(slug, Form().Schema(schema...))
}

func init() {
	intro :=
		// #region intro
		FormInput("Username").
			Attributes(templ.Attributes{
				"autocapitalize": "off",
				"style":          "font-family: monospace",
				"@keydown.space": "$event.preventDefault()", // no spaces
			})
		// #endregion intro
	demo("attributes-intro", intro)

	values :=
		// #region values
		FormInput("Code").
			Attributes(templ.Attributes{
				"title":       "Six characters", // a string is written as is
				"data-length": 6,                // numbers too: data-length="6"
				"data-secret": true,             // true writes the bare attribute
				"data-hidden": false,            // false leaves it out
				"spellcheck":  "false",          // so for a literal "false", use the string
			})
		// #endregion values
	_ = values // shown, not served: nothing to see

	copyKey :=
		// #region copy
		FormInput("Code").
			Label("API key").
			Attributes(templ.Attributes{"x-ref": "key"}).
			PrefixIcon(icons.RefreshCw.Attributes(templ.Attributes{
				// These go on the icons' <svg>, not on the <input>.
				"@click": "$refs.key.value = crypto.randomUUID()",
			})).
			PostfixIcon(icons.Copy.Attributes(templ.Attributes{
				"@click": "navigator.clipboard.writeText($refs.key.value)",
			}))
		// #endregion copy
	demo("attributes-copy", copyKey)

	styling :=
		// #region styling
		FormInput("Name").
			Attributes(templ.Attributes{
				"class": "font-mono uppercase", // joins the <input>'s own class
				"style": "border-color: #6366f1",
			})
		// #endregion styling
	demo("attributes-styling", styling)

	callback :=
		// #region callback
		FormInput("Notes").
			AttributesFn(func(ctx *ctxform.Field[fields.Account]) (templ.Attributes, error) {
				// Jump straight into the field on create forms, not when editing.
				return templ.Attributes{
					"autofocus": ctx.Operation == enum.FormOperationCreate.String(),
				}, nil
			})
		// #endregion callback
	_ = callback // not served: autofocus would scroll the docs page to the example
}
