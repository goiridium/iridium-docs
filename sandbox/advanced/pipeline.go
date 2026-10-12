package advanced

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	fieldViews "github.com/iridiumgo/iridium/view/core/field/components"

	"github.com/goiridium/iridium-specs/sandbox/fields"
)

// Snippets for v1/docs/advanced/overriding/index.md and
// resolution_pipeline.md. They compile, but nothing calls them.

func labels() {
	// #region label
	// static
	FormInput("Name").
		Label("Your name")

	// callback, resolved on every request
	FormInput("Name").
		LabelFn(func(ctx FieldContext) string {
			if ctx.Operation == enum.FormOperationEdit.String() {
				return "Change your name"
			}
			return "Your name"
		})
	// #endregion label
}

// defaultInputView is Iridium's own registration of the input view
// (bootstrap/views/defaults/fields.go).
func defaultInputView() {
	// #region default-view
	bootstrap.RegisterNamedView(views.FormInput,
		func(u *components.InputConcrete) (templ.Component, error) {
			return fieldViews.NewInput(u).Component(), nil
		},
	)
	// #endregion default-view
}

// #region by-hand
// renderInput does what a form does with each of its inputs.
func renderInput(ctx *ctxForm.Field[fields.Account], input *components.InputResolvable[fields.Account, string]) templ.Component {
	// 1. Resolvable to concrete, with the resolver registered under this
	// name for these types.
	concrete := bootstrap.MustResolveConcreteWithContext[
		*components.InputResolvable[fields.Account, string], // resolvable
		*components.InputConcrete,                           // concrete
		*ctxForm.Field[fields.Account],                      // context
	](ctx, resolvers.InputResolver, input)
	if concrete == nil {
		return templ.NopComponent // the resolver failed, and logged why
	}

	// 2. Concrete to view, with the view registered under this name for
	// *components.InputConcrete. concrete.Component() does the same, and
	// renders nothing for a hidden field.
	return bootstrap.MustResolveTypedView(views.FormInput, concrete)
}

// #endregion by-hand

var (
	_ = labels
	_ = defaultInputView
	_ = renderInput
)
