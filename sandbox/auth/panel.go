package auth

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/page/example"
	"github.com/iridiumgo/iridium/core/page/panel"
	corepanel "github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// mount serves the panel build returns as the docs example p/<slug>/<start>.
// Only its ID and Path change: everything else is the code the page shows.
func mount(slug, start string, build func(mux *http.ServeMux) *corepanel.Panel) {
	examples.Panel(slug, start, func(mux *http.ServeMux, path string) *corepanel.Panel {
		return build(mux).ID(slug).Path(path)
	})
}

func init() {
	mount("auth-login", "login", NewAdminPanel)
}

// #region panel
func NewAdminPanel(mux *http.ServeMux) *corepanel.Panel {
	return corepanel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(welcomePage(), teamPage()).
		// The login page, at /admin/login: no panel around it, no sign-in needed.
		StandalonePages(LoginPage()).
		UserMenu(userMenu()).
		PanelMiddleware(middleware.Spa, middleware.ErrorPages).
		// Every other route needs a signed in user. Anyone else goes to /admin/login.
		AuthMiddleware(middleware.RequireUserAccount)
}

// #endregion panel

// defaultLoginPanel is shown in the docs only.
func defaultLoginPanel(mux *http.ServeMux) *corepanel.Panel {
	// #region default-login
	return corepanel.NewPanel(mux).
		ID("admin").
		Path("admin").
		StandalonePages(example.UserLoginPage()). // served at /admin/login
		AuthMiddleware(middleware.RequireUserAccount)
	// #endregion default-login
}

// #region current-user
func welcomePage() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Welcome", "/").
		NavigationIcon(icons.House).
		NavigationOrder(-1). // first in the sidebar
		TitleFn(func(ctx *ctxPanel.PanelPage) string {
			// user.As gives you your own type back.
			if u, ok := user.As[*User](ctx); ok {
				return "Welcome, " + u.Name
			}
			return "Welcome"
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelPage) string {
			// ctx.User() gives you the user.IUser.
			if u, ok := ctx.User(); ok {
				return "Signed in as " + u.GetIdentifier()
			}
			return ""
		}).
		Content(card("You're in",
			"Team is for admins only: demo@example.com can open it, viewer@example.com can't.",
			"Sign out from the menu at the bottom of the sidebar, then sign in as the other account.",
		))
}

// #endregion current-user

// #region can-access
func teamPage() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Team", "team").
		Title("Team").
		NavigationIcon(icons.Users).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			u, ok := user.As[*User](ctx)
			return ok && u.Role == "admin"
		}).
		Content(card("Team", "Only admins see this page."))
}

// #endregion can-access

// #region user-menu
func userMenu() *menu.MenuResolvable[*ctxPanel.PanelMenu, any] {
	return corepanel.NewUserMenu().
		LabelFn(func(ctx *ctxPanel.PanelMenu) string {
			if u, ok := user.As[*User](ctx); ok {
				return u.Name
			}
			return "Guest"
		}).
		DescriptionFn(func(ctx *ctxPanel.PanelMenu) string {
			if u, ok := user.As[*User](ctx); ok {
				return u.Role
			}
			return ""
		}).
		Actions(
			corepanel.NewMenuAction("sign-out").
				Label("Sign out").
				Icon(icons.LogOut).
				Callback(func(ctx *ctxPanel.PanelMenu) error {
					// Clears the session cookie and goes back to the login page.
					return ctx.LogoutUser()
				}),
		)
}

// #endregion user-menu
