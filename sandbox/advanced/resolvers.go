package advanced

import (
	"context"
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/bootstrap/views/defaults/hooks"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	fieldComponents "github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table/column/columns"

	"github.com/goiridium/iridium-specs/sandbox/fields"
)

// Snippets for v1/docs/advanced/overriding/ that are compiled but never run:
// the registrations are global, so they would change other examples.

type requestStartKey struct{}

// overrideFormPageContext is shown in resolvers.md.
func overrideFormPageContext() {
	// #region context-factory
	extend.RegisterContextFactory(resolvers.FormPanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, v *pages.PanelFormPage[fields.Account]) (*ctxPanel.PanelPage, error) {
			// What Iridium's own factory does, plus a value on the request.
			r = r.WithContext(context.WithValue(r.Context(), requestStartKey{}, "page"))
			return &ctxPanel.PanelPage{Context: ctxBase.NewContext(r, w)}, nil
		},
	)
	// #endregion context-factory
}

// overrideTextColumnView is shown in component_views.md.
func overrideTextColumnView() {
	// #region column-view
	// Only the text columns of Account tables.
	bootstrap.OverrideView(views.TextColumn,
		func(u *columns.TextColumnInstance[fields.Account]) (templ.Component, error) {
			return textCell(u), nil
		},
	)
	// #endregion column-view
}

// helpTexts are the descriptions overrideInputResolver adds.
var helpTexts = map[string]string{
	"Email": "We'll never share it.",
}

// overrideInputResolver is shown in resolvers.md.
func overrideInputResolver() {
	// #region wrap-resolver
	// Account's inputs get a description from helpTexts, when they have none.
	bootstrap.OverrideResolver(resolvers.InputResolver,
		func(ctx *ctxForm.Field[fields.Account], v *fieldComponents.InputResolvable[fields.Account]) (*fieldComponents.InputConcrete, error) {
			// The resolver this override replaces: Iridium's.
			iridiums, ok := bootstrap.ResolverFor[
				*fieldComponents.InputResolvable[fields.Account],
				*fieldComponents.InputConcrete,
				*ctxForm.Field[fields.Account],
			](resolvers.InputResolver)
			if !ok {
				return nil, errors.New("no input resolver registered")
			}
			concrete, err := iridiums(ctx, v)
			if err != nil {
				return nil, err
			}
			if help, ok := helpTexts[concrete.GetLabel()]; ok && concrete.GetDescription() == "" {
				concrete.Description(help)
			}
			return concrete, nil
		},
	)
	// #endregion wrap-resolver
}

// registerGlobalBanner is shown in static_views.md.
func registerGlobalBanner() {
	// #region hook-simple
	bootstrap.OverrideStaticView(hooks.RootTop, banner("Redundancy mode: changes may take a while to show."))
	// #endregion hook-simple
}

var (
	_ = registerGlobalBanner
	_ = overrideFormPageContext
	_ = overrideTextColumnView
	_ = overrideInputResolver
)
