package advanced

import (
	"context"
	"errors"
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
	bootstrap.OverrideView(views.FormInput,
		func(u *components.InputConcrete) (templ.Component, error) {
			// The view this override replaces: Iridium's.
			iridiums, ok := bootstrap.ViewFor[*components.InputConcrete](views.FormInput)
			if !ok {
				return nil, errors.New("no input view registered")
			}
			original, err := iridiums(u)
			if err != nil {
				return nil, err
			}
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
	bootstrap.OverrideStaticView(hooks.MainTop, templ.ComponentFunc(
		func(ctx context.Context, w io.Writer) error {
			// Only on the helpdesk panel: hooks render on every panel.
			if p, ok := ctx.Value(ctxkeys.Panel).(*panel.Panel); ok && p.GetID() == helpdeskPanel {
				if err := banner("Scheduled maintenance on Sunday, 02:00 to 04:00 UTC.").Render(ctx, w); err != nil {
					return err
				}
			}
			// Then whatever is registered under the hook (empty, by default).
			if previous, ok := bootstrap.StaticViewFor(hooks.MainTop); ok {
				return previous.Render(ctx, w)
			}
			return nil
		},
	))
}

// #endregion hook

// #region not-found
func registerNotFound() {
	bootstrap.OverrideStaticView(views.ErrorNotFoundView, templ.ComponentFunc(
		func(ctx context.Context, w io.Writer) error {
			if p, ok := ctx.Value(ctxkeys.Panel).(*panel.Panel); ok && p.GetID() == helpdeskPanel {
				return notFound().Render(ctx, w)
			}
			// Every other panel keeps Iridium's page.
			if iridiums, ok := bootstrap.StaticViewFor(views.ErrorNotFoundView); ok {
				return iridiums.Render(ctx, w)
			}
			return nil
		},
	))
}

// #endregion not-found
