package auth

import (
	"net/http"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/page/pages"
	corepanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-docs/sandbox/examples"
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
	return corepanel.New(mux).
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
	return corepanel.New(mux).
		ID("admin").
		Path("admin").
		StandalonePages(example.UserLoginPage()). // served at /admin/login
		AuthMiddleware(middleware.RequireUserAccount)
	// #endregion default-login
}

// #region current-user
func welcomePage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Welcome", "/").
		NavIcon(icons.House).
		NavOrder(-1). // first in the sidebar
		TitleFn(func(ctx *ctxpanel.PanelPage) (string, error) {
			// ctx.UserAs gives you your own type back.
			if u, ok := ctx.UserAs[*User](); ok {
				return "Welcome, " + u.Name, nil
			}
			return "Welcome", nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelPage) (string, error) {
			// ctx.User() gives you the user.IUser.
			if u, ok := ctx.User(); ok {
				return "Signed in as user " + u.GetID(), nil
			}
			return "", nil
		}).
		Content(card("You're in",
			"Team is for admins only: demo@example.com can open it, viewer@example.com can't.",
			"Sign out from the menu at the bottom of the sidebar, then sign in as the other account.",
		))
}

// #endregion current-user

// #region authorize-page
func teamPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Team", "team").
		Title("Team").
		NavIcon(icons.Users).
		Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
			u, ok := ctx.UserAs[*User]()
			return auth.AllowIf(ok && u.Role == "admin"), nil
		}).
		Content(card("Team", "Only admins see this page."))
}

// #endregion authorize-page

// #region user-menu
func userMenu() *menu.MenuResolvable[*ctxpanel.PanelMenu, any] {
	return corepanel.NewUserMenu().
		LabelFn(func(ctx *ctxpanel.PanelMenu) (string, error) {
			if u, ok := ctx.UserAs[*User](); ok {
				return u.Name, nil
			}
			return "Guest", nil
		}).
		DescriptionFn(func(ctx *ctxpanel.PanelMenu) (string, error) {
			if u, ok := ctx.UserAs[*User](); ok {
				return u.Role, nil
			}
			return "", nil
		}).
		Actions(
			corepanel.NewMenuAction("sign-out").
				Label("Sign out").
				Icon(icons.LogOut).
				Callback(func(ctx *ctxpanel.PanelMenu) error {
					// Clears the session cookie and goes back to the login page.
					return ctx.LogoutUser()
				}),
		)
}

// #endregion user-menu
