package pages

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/page/pages"
	corepanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/wrapper"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Examples for v1/docs/pages/index.md. Each region is what the page shows,
// and the live example below it runs that exact code.

func init() {
	demoPanel("pages-header", "shelf", func() []pages.IPanelItem {
		return []pages.IPanelItem{NewShelfPage()}
	})
	demoPanel("pages-tabs", "settings", func() []pages.IPanelItem {
		return []pages.IPanelItem{NewSettingsPage()}
	})
	examples.Panel("pages-standalone", "contact", func(mux *http.ServeMux, path string) *corepanel.Panel {
		return NewContactPanel(mux).ID("pages-standalone").Path(path).PanelMiddleware(middleware.Spa)
	})
}

// #region header
func NewShelfPage() *pages.PanelTablePage[Book] {
	return PanelTablePage("Shelf", GetBookTable(booksDriver)).
		Title("The shelf").
		DescriptionFn(func(ctx *ctxpanel.PanelPage) (string, error) {
			return fmt.Sprintf("%d books, %d in stock.",
				len(allBooks(ctx.Request.Context())), inStock(ctx.Request.Context())), nil
		}).
		NavIcon(icons.BookOpen).
		ContentSize(enum.PageSize4Xl).
		HeaderActions(
			Action("Order more").
				Icon(icons.Truck).
				Callback(func(ctx *ctxpanel.PanelPage) error {
					notification.New("Order placed").Success().Send(ctx)
					return nil
				}),
		).
		HeaderWidgets(
			StatWidget("shelf-stats").Stats(
				Stat("on the shelf").Title("In stock").Icon(icons.Archive).
					DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
						return fmt.Sprint(inStock(ctx.Request.Context())), nil
					}),
			),
		)
}

// #endregion header

// #region tabs
func NewSettingsPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Settings", "settings").
		Title("Settings").
		NavIcon(icons.Settings).
		TabLabel("General"). // the tab's label; the sidebar still says Settings
		Content(note("Shop name, opening hours, ...")).
		SubPages(
			pages.NewCustomPanelPage("Billing", "billing").
				Title("Billing").
				TabIcon(icons.CreditCard).
				TabShortcut("Alt+B").
				Content(note("Plans and invoices.")),
			pages.NewCustomPanelPage("Danger zone", "danger").
				Title("Danger zone").
				TabHidden(). // in the sidebar, not in the tabs
				Content(note("Close the shop.")),
		)
}

// #endregion tabs

// #region standalone
func NewContactPanel(mux *http.ServeMux) *corepanel.Panel {
	contact := StandaloneFormPage("contact", Form().
		Schema(
			FormInput("Title").Label("Which book are you after?").Required(),
		).
		Action(func(ctx *ctxform.FormSubmit[Book]) error {
			// ... note down the request
			notification.New("Thanks. We'll look for it.").Success().Send(ctx)
			return nil // the form reloads, empty again
		})).
		ViewFn(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return contactLayout(f.Component()), nil
		}).
		SkipAuth() // anyone may open it, signed in or not

	// A table on its own page, in Iridium's default document.
	catalogue := StandaloneTablePage("catalogue", GetBookTable(booksDriver)).
		SkipAuth()

	return corepanel.New(mux).
		StandalonePages(contact, catalogue).
		PanelItems(NewShelfPage())
}

// #endregion standalone

// AdminPanelWithLogin is shown in the docs only: it signs users in.
func AdminPanelWithLogin(mux *http.ServeMux) *corepanel.Panel {
	// #region login
	return corepanel.New(mux).
		ID("admin").
		Path("admin").
		StandalonePages(example.UserLoginPage()). // served at /admin/login
		AuthMiddleware(middleware.RequireUserAccount).
		PanelItems(NewShelfPage())
	// #endregion login
}

// AccessExample is shown in the docs only.
func AccessExample() *pages.CustomPanelPage {
	// #region access
	return pages.NewCustomPanelPage("Payroll", "payroll").
		Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
			u, ok := ctx.UserAs[*User]()
			return auth.AllowIf(ok && strings.HasSuffix(u.Email, "@example.com")), nil
		}).
		Content(note("Salaries."))
	// #endregion access
}

// ExternalPages is shown in the docs only.
func ExternalPages(app *iridium.IridiumApp) {
	feedback := StandaloneFormPage("/feedback", Form().Schema(FormInput("Title")))
	// #region external
	app.RegisterStandalonePages(feedback) // served at /feedback
	// #endregion external
}

// NewCatalogueExportPage is shown in the docs only.
// #region custom-routes
func NewCatalogueExportPage() *pages.PanelTablePage[Book] {
	return PanelTablePage("Catalogue", GetBookTable(booksDriver)).
		HeaderActions(
			Action("Export CSV").
				Icon(icons.Download).
				URLFn(func(ctx *ctxpanel.PanelPage) (string, error) {
					return ctx.PanelPath() + "/catalogue/export.csv", nil
				}),
		).
		// Served at <panel>/catalogue/export.csv, behind the page's middleware and Authorize.
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /export.csv", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/csv")
				w.Header().Set("Content-Disposition", `attachment; filename="catalogue.csv"`)
				out := csv.NewWriter(w)
				_ = out.Write([]string{"Title", "Author", "Year"})
				for _, b := range allBooks(r.Context()) {
					_ = out.Write([]string{b.Title, b.Author, strconv.Itoa(b.Year)})
				}
				out.Flush()
			})
		})
}

// #endregion custom-routes
