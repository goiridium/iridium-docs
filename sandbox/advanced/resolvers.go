package advanced

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults/hooks"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table/column/components"

	"github.com/goiridium/iridium-specs/sandbox/fields"
)

// Snippets for v1/docs/advanced/overriding/ that are compiled but never run:
// the registrations are global, so they would change other examples.

type requestStartKey struct{}

// overrideFormPageContext is shown in resolvers.md.
func overrideFormPageContext() {
	// #region context-factory
	bootstrap.RegisterContextFactory(resolvers.FormPanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, v *panel.PanelFormPage[fields.Account]) (*ctxPanel.PanelPage, error) {
			// What Iridium's own factory does, plus a value on the request.
			r = r.WithContext(context.WithValue(r.Context(), requestStartKey{}, "page"))
			return &ctxPanel.PanelPage{Context: ircontext.NewContext(r, w)}, nil
		},
	)
	// #endregion context-factory
}

// overrideTextColumnView is shown in component_views.md.
func overrideTextColumnView() {
	// #region column-view
	// Only the text columns of Account tables.
	bootstrap.RegisterNamedView(views.TextColumn,
		func(u *components.TextColumnInstance[fields.Account]) (templ.Component, error) {
			return textCell(u), nil
		},
	)
	// #endregion column-view
}

// registerGlobalBanner is shown in static_views.md.
func registerGlobalBanner() {
	// #region hook-simple
	bootstrap.RegisterStaticView(hooks.RootTop, banner("Redundancy mode: changes may take a while to show."))
	// #endregion hook-simple
}

var (
	_ = registerGlobalBanner
	_ = overrideFormPageContext
	_ = overrideTextColumnView
)
