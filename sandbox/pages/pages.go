package pages

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/example"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	corepanel "github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/pages/index.md. Each region is what the page shows,
// and the live example below it runs that exact code.

func init() {
	demoPanel("pages-header", "shelf", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{NewShelfPage()}
	})
	demoPanel("pages-tabs", "settings", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{NewSettingsPage()}
	})
	examples.Panel("pages-standalone", "contact", func(mux *http.ServeMux, path string) *corepanel.Panel {
		return NewContactPanel(mux).ID("pages-standalone").Path(path).PanelMiddleware(middleware.Spa)
	})
}

// #region header
func NewShelfPage() *panel.PanelTablePage[Book] {
	return PanelTablePage("Shelf", GetBookTable(booksDriver)).
		Title("The shelf").
		DescriptionFn(func(ctx *ctxPanel.PanelPage) string {
			return fmt.Sprintf("%d books, %d in stock.",
				len(allBooks(ctx.Request.Context())), inStock(ctx.Request.Context()))
		}).
		NavigationIcon(icons.BookOpen).
		ContentSize(enum.PageSize4Xl).
		HeaderActions(
			Action("Order more").
				Icon(icons.Truck).
				Callback(func(ctx *ctxPanel.PanelPage) error {
					notification.New("Order placed").Success().Send(ctx)
					return nil
				}),
		).
		HeaderWidgets(
			StatWidget("shelf-stats").Stats(
				Stat("on the shelf").Title("In stock").Icon(icons.Archive).
					DescriptionFn(func(ctx *ctxWidget.Widget) string {
						return fmt.Sprint(inStock(ctx.Request.Context()))
					}),
			),
		)
}

// #endregion header

// #region tabs
func NewSettingsPage() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Settings", "settings").
		Title("Settings").
		NavigationIcon(icons.Settings).
		PageTabLabel("General"). // the tab's label; the sidebar still says Settings
		Content(note("Shop name, opening hours, ...")).
		SubPages(
			panel.NewCustomPanelPage("Billing", "billing").
				Title("Billing").
				NavigationOrder(1).
				PageTabIcon(icons.CreditCard).
				PageTabShortcut("Alt+B").
				Content(note("Plans and invoices.")),
			panel.NewCustomPanelPage("Danger zone", "danger").
				Title("Danger zone").
				NavigationOrder(2).
				PageTabHidden(). // in the sidebar, not in the tabs
				Content(note("Close the shop.")),
		)
}

// #endregion tabs

// #region standalone
func NewContactPanel(mux *http.ServeMux) *corepanel.Panel {
	contact := FormPage("contact", Form().
		Schema(
			FormInput("Title").Label("Which book are you after?").Required(),
		).
		Action(func(ctx *ctxForm.FormSubmit[Book]) error {
			// ... note down the request
			ctx.HardRedirect("/shelf") // a full page load, out to the panel
			return nil
		})).
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return contactLayout(f.Component()), nil
		}).
		SkipAuth(). // anyone may open it, signed in or not
		SkipPanel() // and it skips PanelMiddleware (middleware.Spa would wrap it in the panel)

	return corepanel.NewPanel(mux).
		StandalonePages(contact).
		PanelItems(NewShelfPage())
}

// #endregion standalone

// AdminPanelWithLogin is shown in the docs only: it signs users in.
func AdminPanelWithLogin(mux *http.ServeMux) *corepanel.Panel {
	// #region login
	return corepanel.NewPanel(mux).
		ID("admin").
		Path("admin").
		StandalonePages(example.UserLoginPage()). // served at /admin/login
		AuthMiddleware(middleware.RequireUserAccount).
		PanelItems(NewShelfPage())
	// #endregion login
}

// AccessExample is shown in the docs only.
func AccessExample() *panel.CustomPanelPage {
	// #region access
	return panel.NewCustomPanelPage("Payroll", "payroll").
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			u, ok := ctx.User()
			return ok && strings.HasSuffix(u.GetIdentifier(), "@example.com")
		}).
		Content(note("Salaries."))
	// #endregion access
}

// ExternalPages is shown in the docs only.
func ExternalPages(mux *http.ServeMux, app *iridium.IridiumApp) {
	feedback := FormPage("/feedback", Form().Schema(FormInput("Title")))
	// #region external
	app.RegisterExternalPages(feedback)
	// #endregion external

	// #region external-mux
	feedback.RegisterRoutes(wrapper.NewGeneralMux(mux)) // served at /feedback
	// #endregion external-mux
}
