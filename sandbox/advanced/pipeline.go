package advanced

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	irfields "github.com/goiridium/iridium/core/field/fields"
	fieldViews "github.com/goiridium/iridium/view/core/field/components"

	"github.com/goiridium/iridium-docs/sandbox/fields"
)

// Snippets for v1/docs/advanced/overriding/index.md. They compile, but
// nothing calls them.

func labels() {
	// #region label
	// static
	FormInput("Name").
		Label("Your name")

	// callback, resolved on every request
	FormInput("Name").
		LabelFn(func(ctx *ctxform.Field[fields.Account]) (string, error) {
			if ctx.Operation == enum.FormOperationEdit.String() {
				return "Change your name", nil
			}
			return "Your name", nil
		})
	// #endregion label
}

// defaultInputView is Iridium's own registration of the input view
// (bootstrap/views/defaults/fields.go).
func defaultInputView() {
	// #region default-view
	bootstrap.RegisterNamedView(views.FormInput,
		func(u *irfields.InputConcrete) (templ.Component, error) {
			return fieldViews.NewInput(u).Component(), nil
		},
	)
	// #endregion default-view
}

// #region by-hand
// renderInput does what a form does with each of its inputs.
func renderInput(ctx *ctxform.Field[fields.Account], input *irfields.InputResolvable[fields.Account]) templ.Component {
	// 1. Resolvable to concrete, with the resolver registered under this
	// name for these types.
	concrete := extend.MustResolveConcreteWithContext[
		*irfields.InputResolvable[fields.Account], // resolvable
		*irfields.InputConcrete,                   // concrete
		*ctxform.Field[fields.Account],            // context
	](ctx, resolvers.InputResolver, input)
	if concrete == nil {
		return templ.NopComponent // the resolver failed, and logged why
	}

	// 2. Concrete to view, with the view registered under this name for
	// *fields.InputConcrete. concrete.Component() does the same, and
	// renders nothing for a hidden field.
	return extend.MustResolveTypedView(views.FormInput, concrete)
}

// #endregion by-hand

var (
	_ = labels
	_ = defaultInputView
	_ = renderInput
)
