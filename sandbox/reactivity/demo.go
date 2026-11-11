package reactivity

import (
	"github.com/goiridium/iridium/core/field"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// demo serves fields as the docs example <slug>.
func demo(slug string, fields ...field.IFormFieldResolvable[Person]) {
	examples.Form(slug, Form().Schema(fields...))
}
