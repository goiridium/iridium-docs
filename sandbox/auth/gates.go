package auth

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page/pages"
)

// Examples for v1/docs/authentication/permissions/gates.md. The gates are
// defined for the live example (permissions.go), which checks view-reports.

func defineGates() {
	// #region define
	gate.DefineGate("refund", func(ctx ctxBase.CustomContext, args ...any) bool {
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
	gate.DefineSimpleGate("view-reports", func(ctx ctxBase.CustomContext) bool {
		signedIn, _ := ctx.User()
		u, ok := signedIn.(*User)
		return ok && u.Role == "admin"
	})
	// #endregion simple

	// #region typed
	// Checked with gate.Can(ctx, "discount", 15): the one argument must be an int.
	gate.DefineTypedGate("discount", func(ctx ctxBase.CustomContext, u *User, percent int) bool {
		return u.Role == "admin" || percent <= 10
	})
	// #endregion typed

	// #region simple-typed
	gate.DefineSimpleTypedGate("export-reports", func(ctx *ctxPanel.PanelPage, u *User) bool {
		return u.Role == "admin"
	})
	// #endregion simple-typed
}

func callGates(ctx ctxBase.CustomContext) {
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
		logger.Info("refund refused: %s", response.Message) // "Gate 'refund' denied access"
	}
	// #endregion inspect
}

// #region page
func reportsPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Reports", "reports").
		NavIcon(icons.ChartBar).
		CanAccess(func(ctx *ctxPanel.PanelPage) bool {
			return gate.Can(ctx, "view-reports")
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
				HiddenFn(func(ctx *ctxForm.Field[Account]) bool {
					return gate.Cannot(ctx, "refund", 250)
				}),
		)
}

// #endregion field
