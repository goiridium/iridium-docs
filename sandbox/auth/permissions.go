package auth

import (
	"net/http"
	"sync"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	corepanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

// The live example of v1/docs/authentication/permissions/: the gates and the
// policy above, checked for whoever signs in.

func init() {
	policy.RegisterTypedPolicy[Account](accountPolicy)
	defineGates()
	mount("auth-permissions", "login", NewPermissionsPanel)
}

var (
	teamAccounts = []Account{
		{ID: 1, Name: "Ada Lovelace", Email: "demo@example.com", Plan: "pro"},
		{ID: 2, Name: "Grace Hopper", Email: "viewer@example.com", Plan: "free"},
		{ID: 3, Name: "Alan Turing", Email: "alan@example.com", Plan: "free"},
	}
	teamAccountsMu     sync.RWMutex
	teamAccountsDriver = slicedriver.New(&teamAccounts, &teamAccountsMu)
)

// #region permissions-panel
func NewPermissionsPanel(mux *http.ServeMux) *corepanel.Panel {
	return corepanel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(accountsPage(), reportsPage()).
		StandalonePages(LoginPage()).
		UserMenu(userMenu()).
		PanelMiddleware(middleware.Spa, middleware.ErrorPages).
		AuthMiddleware(middleware.RequireUserAccount)
}

// #endregion permissions-panel

// #region accounts-page
func accountsPage() *pages.PanelTablePage[Account] {
	return PanelTablePage("Accounts", Table(teamAccountsDriver).
		Columns(
			TextColumn("Name"),
			TextColumn("Email"),
			// Editable where gate.Can(ctx, "update", account) allows it:
			// accountPolicy's "update".
			SelectColumn("Plan").
				Options([]Pair{{Key: "free", Value: "Free"}, {Key: "pro", Value: "Pro"}}).
				UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[Account]) error {
					ctx.Model.Plan = state
					_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
					return err
				}),
		).
		RowActions(
			RowAction("delete").
				Icon(icons.Trash).
				Destructive().
				RequiresConfirmation().
				// Hidden from users accountPolicy's "delete" refuses.
				Authorize(func(ctx *ctxtable.TableRowAction[Account]) (auth.Response, error) {
					return gate.Inspect(ctx, "delete", ctx.Model), nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[Account]) error {
					if err := teamAccountsDriver.Delete(ctx.Request.Context(), ctx.Model); err != nil {
						return err
					}
					notification.New("Account deleted").Success().Send(ctx)
					return nil
				}),
		)).
		Route("/"). // the panel's home page
		NavIcon(icons.Users)
}

// #endregion accounts-page
