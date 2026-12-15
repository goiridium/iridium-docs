package auth

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page/pages"
)

// Examples for v1/docs/authentication/permissions/gates.md. The gates are
// defined for the live example (permissions.go), which checks view-reports.

func defineGates() {
	// #region define
	gate.DefineGate("refund", func(ctx ctxbase.CustomContext, args ...any) bool {
		signedIn, _ := ctx.User()
		u, ok := signedIn.(*User)
		if !ok {
			return false // nobody is signed in
		}
		if len(args) == 0 {
			return false
		}
		amount, ok := args[0].(int) // the arguments are whatever Can was given
		return ok && (u.Role == "admin" || amount <= 100)
	})
	// #endregion define

	// #region simple
	gate.DefineSimpleGate("view-reports", func(ctx ctxbase.CustomContext) bool {
		signedIn, _ := ctx.User()
		u, ok := signedIn.(*User)
		return ok && u.Role == "admin"
	})
	// #endregion simple

	// #region typed
	// Checked with gate.Can(ctx, "discount", 15): the one argument must be an int.
	gate.DefineTypedGate("discount", func(ctx ctxbase.CustomContext, u *User, percent int) bool {
		return u.Role == "admin" || percent <= 10
	})
	// #endregion typed

	// #region simple-typed
	gate.DefineSimpleTypedGate("export-reports", func(ctx *ctxpanel.PanelPage, u *User) bool {
		return u.Role == "admin"
	})
	// #endregion simple-typed
}

func callGates(ctx ctxbase.CustomContext) {
	// #region call
	if gate.Can(ctx, "refund", 250) {
		// ...
	}
	if gate.Cannot(ctx, "view-reports") {
		// ...
	}
	// #endregion call

	// #region many
	gate.Any(ctx, []string{"view-reports", "export-reports"})          // at least one
	gate.HasAbilities(ctx, []string{"view-reports", "export-reports"}) // all of them
	// #endregion many

	// #region inspect
	response := gate.Inspect(ctx, "refund", 250)
	if !response.Allowed {
		// A gate's own denial has no message (why it refused is logged); a
		// policy's auth.Deny("...") carries the message you gave it.
		logger.Info("refund refused (%d)", response.HTTPStatus()) // 403
	}
	// #endregion inspect
}

// #region page
func reportsPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Reports", "reports").
		NavIcon(icons.ChartBar).
		// gate.Inspect answers with the auth.Response Authorize wants.
		Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
			return gate.Inspect(ctx, "view-reports"), nil
		}).
		Content(card("Reports", "Only users who pass the view-reports gate get here."))
}

// #endregion page

// #region field
func refundForm() *AccountForm {
	return Form().
		Schema(
			FormInput("Budget").Integer(),
			FormSwitch("Active").
				Label("Refund now").
				HiddenFn(func(ctx *ctxform.Field[Account]) (bool, error) {
					return gate.Cannot(ctx, "refund", 250), nil
				}),
		)
}

// #endregion field
