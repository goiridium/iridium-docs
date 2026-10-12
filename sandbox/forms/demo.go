package forms

import (
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/page/panel"

	"github.com/goiridium/iridium-specs/sandbox/examples"

	// The examples that need a model of their own.
	_ "github.com/goiridium/iridium-specs/sandbox/forms/naming"
	_ "github.com/goiridium/iridium-specs/sandbox/forms/process"
	_ "github.com/goiridium/iridium-specs/sandbox/forms/relations"
	_ "github.com/goiridium/iridium-specs/sandbox/forms/report"
)

// demo serves fields as the docs example <slug>.
func demo(slug string, fields ...field.IFormFieldResolvable[Order]) {
	examples.Form(slug, Form().Schema(fields...))
}

// demoForm serves a whole form as the docs example <slug>. Submitting it
// toasts what Go received, like demo.
func demoForm(slug string, f *OrderForm) {
	examples.Form(slug, f)
}

// serve serves f exactly as written, its own Action and hooks included.
func serve(slug string, f *OrderForm) {
	examples.Add(slug, panel.NewPanelFormPage[Order](slug, slug, f))
}
