package panels

import (
	"net/http"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/panels/orders"
)

// Examples for v1/docs/panels/index.md. Each region is a whole panel, built
// the way an app builds it (ID "admin", Path "admin"); mount re-mounts it
// under the sandbox so the docs can embed it.

// mount serves the panel build returns as the docs example p/<slug>/<start>.
// Only its ID and Path change: everything else is the code the page shows.
func mount(slug, start string, build func(mux *http.ServeMux) *panel.Panel) {
	examples.Panel(slug, start, func(mux *http.ServeMux, path string) *panel.Panel {
		return build(mux).ID(slug).Path(path)
	})
}

func init() {
	mount("panels-basic", "", NewAdminPanel)
	mount("panels-items", "", itemsPanel)
	mount("panels-groups", "customers", groupsPanel)
	mount("panels-nav-top", "", navTopPanel)
	mount("panels-top-bar", "customers", topBarPanel)
	mount("panels-header-actions", "", headerActionsPanel)
	mount("panels-brand", "", brandPanel)
}

// #region basic
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		)
}

// #endregion basic

// recommendedPanel is the middleware the iridium CLI's admin panel starts
// with. It isn't served: SecurityHeaders and CSRF need a real server.
func recommendedPanel(mux *http.ServeMux) *panel.Panel {
	// #region middleware
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
		).
		// Every route of the panel, public pages (like a login page) included.
		Middleware(
			middleware.Recovery,
			middleware.SecurityHeaders,
			middleware.CSRF,
		).
		// Every route except pages that skip both the panel and auth tiers.
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
	// #endregion middleware
}

// authPanel is compiled only: signing in needs real users.
func authPanel(mux *http.ServeMux) *panel.Panel {
	// #region auth
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
		).
		// A login page at /admin/login, served without the panel's chrome.
		StandalonePages(example.UserLoginPage()).
		Middleware(
			middleware.Recovery,
			middleware.SecurityHeaders,
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		).
		// Sends anyone who isn't signed in to /admin/login.
		AuthMiddleware(
			middleware.RequireUserAccount,
		)
	// #endregion auth
}

func itemsPanel(mux *http.ServeMux) *panel.Panel {
	// #region items
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			// A page: the panel's root ("/"), so it's the dashboard.
			example.GetDefaultDashboard(),
			// Resources: each brings its own pages (list, create, edit, ...).
			NewCustomerResource(),
			orders.NewOrderResource(),
			// A custom page of your own, at /admin/reports.
			PanelCustomPage("Reports").
				NavIcon(icons.ChartBar).
				Content(note("Reports", "A custom page, registered straight on the panel.")),
			// A group: a parent entry with pages beneath it, at /admin/settings/...
			PanelNavGroup("Settings").
				NavIcon(icons.Settings).
				Children(
					PanelCustomPage("Profile").Content(note("Profile", "Lives at settings/profile.")),
					PanelCustomPage("Billing").Content(note("Billing", "Lives at settings/billing.")),
				),
			// A link: no page of its own, just somewhere to go.
			PanelNavLink("Documentation", "https://docs.goiridium.dev").
				FullURL().
				NavIcon(icons.BookOpen),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion items
}

func groupsPanel(mux *http.ServeMux) *panel.Panel {
	// #region groups
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource().
				NavGroup("Sales").
				NavOrder(2),
			orders.NewOrderResource().
				NavGroup("Sales").
				NavOrder(1).
				NavLabel("All orders").
				NavTooltip("Every order, newest first"),
			PanelCustomPage("Team").
				NavGroup("Admin").
				NavIcon(icons.Shield).
				Content(note("Team", "In the Admin group.")),
			PanelCustomPage("Audit log").
				NavGroup("Admin").
				NavIcon(icons.Receipt).
				Content(note("Audit log", "In the Admin group.")),
		).
		// Admin first, then the entries without a group, then Sales.
		NavGroupOrder(map[string]int{"Admin": -1, "Sales": 1}).
		PanelMiddleware(middleware.Spa)
	// #endregion groups
}

// accessPanel is shown in the docs only.
func accessPanel(mux *http.ServeMux) *panel.Panel {
	// #region access
	isAdmin := func(ctx *ctxpanel.PanelPage) bool {
		u, ok := ctx.UserAs[*User]()
		return ok && u.Role == "admin"
	}

	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
			// Every page of the resource needs isAdmin.
			NewCustomerResource().Authorize(auth.AllowWhen(isAdmin)),
			// Both pages beneath the group need isAdmin, and Billing its own check too.
			PanelNavGroup("Settings").
				Authorize(auth.AllowWhen(isAdmin)).
				Children(
					PanelCustomPage("Profile").Content(note("Profile", "Admins only.")),
					PanelCustomPage("Billing").
						Authorize(canSeeBilling).
						Content(note("Billing", "Admins who can see billing.")),
				),
		).
		// Show denied entries greyed out, instead of leaving them out.
		NavShowDenied().
		PanelMiddleware(middleware.Spa)
	// #endregion access
}

func canSeeBilling(ctx *ctxpanel.PanelPage) (auth.Response, error) { return auth.Allow(), nil }

func navTopPanel(mux *http.ServeMux) *panel.Panel {
	// #region nav-top
	return panel.New(mux).
		ID("admin").
		Path("admin").
		NavStyle(panel.NavTop).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion nav-top
}

func topBarPanel(mux *http.ServeMux) *panel.Panel {
	// #region top-bar
	return panel.New(mux).
		ID("admin").
		Path("admin").
		SidebarStyle(panel.SidebarTraditional). // the top bar belongs to this style
		RevealTopBar().                         // the header slides in when the pointer nears the top
		HideCollapser().                        // no button to shrink the sidebar
		HideThemeSwitcher().                    // no light/dark toggle
		HideSidebarSwitcher().                  // no left/top toggle: the panel keeps its NavStyle
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion top-bar
}

func headerActionsPanel(mux *http.ServeMux) *panel.Panel {
	// #region header-actions
	return panel.New(mux).
		ID("admin").
		Path("admin").
		HeaderActions(
			panel.NewHeaderAction("new-customer").
				Label("New customer").
				Icon(icons.Plus).
				Callback(func(ctx *ctxaction.Action) error {
					ctx.Redirect("/customers/create") // relative to the panel
					return nil
				}),
			panel.NewHeaderAction("help").
				Label("Help").
				Icon(icons.LifeBuoy).
				Outline().
				Attributes(map[string]any{
					"@click": "window.open('https://docs.goiridium.dev', '_blank')",
				}),
		).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion header-actions
}

func brandPanel(mux *http.ServeMux) *panel.Panel {
	// #region brand
	return panel.New(mux).
		ID("admin").
		Path("admin").
		NavTopTitle("Acme Store").
		NavTopDescription("Back office").
		NavTopIcon(icons.Store).
		NavTopCallback(func(ctx *ctxaction.Action) error {
			notification.New("Acme Store").Description("Back office v2.4, all systems normal.").Send(ctx)
			return nil
		}).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion brand
}

// The rest of index.md: compiled, not served.

func themedPanel(mux *http.ServeMux) *panel.Panel {
	// #region theme
	return panel.New(mux).
		ID("admin").
		Path("admin").
		ThemePath("/static/admin-theme.css")
	// #endregion theme
}

func ssePanel(mux *http.ServeMux) *panel.Panel {
	// #region sse
	return panel.New(mux).
		ID("admin").
		Path("admin").
		SSE(rateLimit) // middleware for the panel's event stream only
	// #endregion sse
}

func rateLimit(next http.Handler) http.Handler { return next }

var (
	_ = recommendedPanel
	_ = authPanel
	_ = themedPanel
	_ = ssePanel
)
