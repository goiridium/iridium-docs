package panels

import (
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/example"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/panels/orders"
)

// Examples for v1/docs/panels/menu.md.

func init() {
	mount("menu-basic", "", menuPanel)
	mount("menu-groups", "", menuGroupsPanel)
	mount("menu-top", "", menuTopPanel)
}

// profilePage is where the menu's Profile entry goes. It isn't in the
// sidebar: the user menu is the way in.
func profilePage() *pagepanel.CustomPanelPage {
	return PanelCustomPage("Profile").
		NavigationHidden().
		Content(note("Ada Lovelace", "You got here from the user menu."))
}

func menuPanel(mux *http.ServeMux) *panel.Panel {
	// #region basic
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		UserMenu(
			panel.NewUserMenu().
				Label("Ada Lovelace").
				Description("ada@example.com").
				Actions(
					panel.NewMenuAction("profile").
						Label("Profile").
						Icon(icons.User).
						Callback(func(ctx *ctxPanel.PanelMenu) error {
							ctx.HXRedirect("/profile") // relative to the panel
							return nil
						}),
					panel.NewMenuAction("whats-new").
						Label("What's new").
						Icon(icons.Sparkles).
						Shortcut("ctrl+shift+n").
						Callback(func(ctx *ctxPanel.PanelMenu) error {
							notification.New("Version 2.4").
								Description("Orders can now be refunded in bulk.").
								Send(ctx)
							return nil
						}),
				),
		).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
			profilePage(),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion basic
}

func menuGroupsPanel(mux *http.ServeMux) *panel.Panel {
	// #region groups
	userMenu := panel.NewUserMenu().
		Title("Signed in as Ada").
		Label("Ada Lovelace").
		Description("Owner").
		ShowGroupNames().
		Actions(
			panel.NewMenuAction("profile").
				Label("Profile").
				Icon(icons.User).
				GroupName("Account").
				Callback(func(ctx *ctxPanel.PanelMenu) error {
					ctx.HXRedirect("/profile")
					return nil
				}),
			panel.NewMenuAction("billing").
				Label("Billing").
				Icon(icons.CreditCard).
				GroupName("Account").
				Disabled(), // shown, but greyed out
			panel.NewMenuAction("reset-demo").
				Label("Reset demo data").
				Icon(icons.Rocket).
				GroupName("Danger zone").
				Destructive().
				RequiresConfirmation().
				ConfirmationTitle("Reset the demo?").
				ConfirmationMessage("Every customer and order goes back to how it started.").
				Callback(func(ctx *ctxPanel.PanelMenu) error {
					notification.New("Demo data reset").Success().Send(ctx)
					return nil
				}),
		)
	// #endregion groups
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		UserMenu(userMenu).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
			profilePage(),
		).
		PanelMiddleware(middleware.Spa)
}

func menuTopPanel(mux *http.ServeMux) *panel.Panel {
	// #region top
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		NavStyle(panel.NavTop).
		UserMenu(
			panel.NewUserMenu().
				Label("Ada Lovelace").
				Position(menu.MenuOffsetBottomEnd). // open below the button, right-aligned
				OffsetPx(8).
				Actions(
					panel.NewMenuAction("profile").
						Label("Profile").
						Icon(icons.User).
						Callback(func(ctx *ctxPanel.PanelMenu) error {
							ctx.HXRedirect("/profile")
							return nil
						}),
				),
		).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(),
			orders.NewOrderResource(),
			profilePage(),
		).
		PanelMiddleware(middleware.Spa)
	// #endregion top
}

// signedInMenu is compiled only: it needs a signed-in user.
func signedInMenu() *menu.MenuResolvable[*ctxPanel.PanelMenu, any] {
	// #region user
	return panel.NewUserMenu().
		LabelFn(func(ctx *ctxPanel.PanelMenu) string {
			if u, ok := ctx.User(); ok {
				return u.GetIdentifier() // e.g. their email address
			}
			return "Guest"
		}).
		AvatarFn(func(ctx *ctxPanel.PanelMenu) string {
			if u, ok := ctx.User(); ok {
				return fmt.Sprintf("/avatars/%d.png", u.GetID())
			}
			return ""
		}).
		Actions(
			panel.NewMenuAction("logout").
				Label("Sign out").
				Icon(icons.LogOut).
				Callback(func(ctx *ctxPanel.PanelMenu) error {
					// signs the user out and sends them to the panel's login page
					return ctx.LogoutUser()
				}),
		)
	// #endregion user
}

var _ = signedInMenu
