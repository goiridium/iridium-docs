package layouts

import (
	"github.com/iridiumgo/iridium/core/field"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// demo serves fields as the docs example <slug>.
func demo(slug string, fields ...field.IFormFieldResolvable[Profile]) {
	examples.Form(slug, Form().Schema(fields...))
}

// demoForm serves a whole form as the docs example <slug>, for examples that
// configure the form itself (e.g. its columns).
func demoForm(slug string, f *ProfileForm) {
	examples.Form(slug, f)
}
