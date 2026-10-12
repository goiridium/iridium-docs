package advanced

import (
	"context"
	"io"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults/hooks"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	fieldViews "github.com/iridiumgo/iridium/view/core/field/components"

	// Iridium registers its default views in this package's init. Importing
	// it makes that run first, so the overrides below replace the defaults
	// instead of being replaced by them. An app gets the same order by
	// registering from main.
	_ "github.com/iridiumgo/iridium/core/iridium"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/advanced/overriding/. Each region is what the page
// shows, and the live example below it runs that exact code.
//
// View overrides are global: they apply to every example in the sandbox.
// Each one here only changes components that opt in (an attribute, a panel
// id), and renders Iridium's own view for everything else.

func init() {
	overrideInputView()
	registerBanner()
	registerNotFound()

	counted :=
		// #region counted-field
		FormInput("Bio").
			MaxLength(80).
			Attributes(templ.Attributes{"data-counter": true})
		// #endregion counted-field
	demo("overriding-input-view", counted, FormInput("Name"))

	examples.Panel("overriding-hook", "tickets", func(mux *http.ServeMux, path string) *panel.Panel {
		return panel.NewPanel(mux).
			ID(helpdeskPanel).
			Path(path).
			PanelItems(PanelFormPage("Tickets", Form().Schema(FormInput("Name"), FormTextArea("Notes")))).
			PanelMiddleware(middleware.Spa, middleware.ErrorPages)
	})

	pageView :=
		// #region page-view-usage
		PanelFormPage("overriding-page-view", Form().Schema(
			FormInput("Username"),
			FormInput("Email").Email(),
		)).
			View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
				return withHelp(f.Component()), nil
			})
		// #endregion page-view-usage
	examples.Add("overriding-page-view", pageView)
}

// #region override-input
func overrideInputView() {
	bootstrap.RegisterNamedView(views.FormInput,
		func(u *components.InputConcrete) (templ.Component, error) {
			original := fieldViews.NewInput(u).Component()
			if _, ok := u.GetAttributes()["data-counter"]; !ok {
				return original, nil // every other input keeps Iridium's view
			}
			return countedInput(original, u.GetMaxLength()), nil
		},
	)
}

// #endregion override-input

const helpdeskPanel = "helpdesk"

// #region hook
func registerBanner() {
	// Keep whatever is registered now, so this adds to the hook.
	previous := bootstrap.MustResolveStaticView(hooks.MainTop)

	bootstrap.RegisterStaticView(hooks.MainTop, templ.ComponentFunc(
		func(ctx context.Context, w io.Writer) error {
			// Only on the helpdesk panel: hooks render on every panel.
			if p, ok := ctx.Value(ctxkeys.Panel).(*panel.Panel); ok && p.GetID() == helpdeskPanel {
				if err := banner("Scheduled maintenance on Sunday, 02:00 to 04:00 UTC.").Render(ctx, w); err != nil {
					return err
				}
			}
			return previous.Render(ctx, w)
		},
	))
}

// #endregion hook

// #region not-found
func registerNotFound() {
	previous := bootstrap.MustResolveStaticView(views.ErrorNotFoundView)

	bootstrap.RegisterStaticView(views.ErrorNotFoundView, templ.ComponentFunc(
		func(ctx context.Context, w io.Writer) error {
			if p, ok := ctx.Value(ctxkeys.Panel).(*panel.Panel); ok && p.GetID() == helpdeskPanel {
				return notFound().Render(ctx, w)
			}
			return previous.Render(ctx, w)
		},
	))
}

// #endregion not-found
