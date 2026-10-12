package auth

import (
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
)

// Examples for v1/docs/authentication/permissions/policies.md. Compiled only:
// policies are called through reflection (see the page's size note).

// #region policy
// AccountPolicy decides what users may do with accounts.
type AccountPolicy struct{}

// Create gets the (empty) account Can was called with: every argument given
// to Can is passed on, the one that picked the policy included.
func (AccountPolicy) Create(ctx context.CustomContext, _ *Account) bool {
	u, ok := user.As[*User](ctx)
	return ok && u.Role == "admin"
}

// Update lets admins edit any account, and everyone else their own.
func (AccountPolicy) Update(ctx context.CustomContext, account *Account) bool {
	u, ok := user.As[*User](ctx)
	return ok && (u.Role == "admin" || u.Email == account.Email)
}

// Delete says why it refused.
func (AccountPolicy) Delete(ctx context.CustomContext, account *Account) auth.Response {
	if u, ok := user.As[*User](ctx); ok && u.Role == "admin" {
		return auth.Allow()
	}
	return auth.Deny("Only admins can delete accounts", "not-admin")
}

// ChangePlan is an ability of your own: call it as "changePlan".
func (AccountPolicy) ChangePlan(ctx context.CustomContext, account *Account) bool {
	u, ok := user.As[*User](ctx)
	return ok && u.Role == "admin"
}

// #endregion policy

// #region before
// Before runs ahead of every ability. Return a value to decide, or nil to
// carry on to the ability's method.
func (AccountPolicy) Before(ctx context.CustomContext, ability string) *bool {
	if u, ok := user.As[*User](ctx); ok && u.Email == "owner@example.com" {
		allowed := true
		return &allowed
	}
	return nil
}

// #endregion before

func registerPolicies() {
	// #region register
	policy.RegisterPolicy(&Account{}, AccountPolicy{})
	// #endregion register

	// #region register-typed
	policy.RegisterTypedPolicy[Account](AccountPolicy{})
	// #endregion register-typed

	// #region register-many
	policy.RegisterPolicies(map[any]policy.Policy{
		&Account{}: AccountPolicy{},
		&User{}:    UserPolicy{},
	})
	// #endregion register-many
}

type UserPolicy struct{}

func callPolicies(ctx context.CustomContext, account *Account) {
	// #region call
	gate.Can(ctx, "create", &Account{}) // AccountPolicy.Create(ctx, &Account{})
	gate.Can(ctx, "update", account)    // AccountPolicy.Update(ctx, account)

	response := gate.Inspect(ctx, "delete", account)
	_ = response.Message // "Only admins can delete accounts"
	_ = response.Code    // "not-admin"
	// #endregion call

	// #region collision
	gate.DefineGate("archive", func(ctx context.CustomContext, args ...any) bool {
		return true
	})
	gate.Can(ctx, "archive", account) // false: AccountPolicy has no Archive method
	gate.Can(ctx, "archive")          // true: no argument, so no policy
	// #endregion collision

	// #region direct
	AccountPolicy{}.Update(ctx, account) // plain Go: no reflection, no registry
	// #endregion direct
}

func accountTableParts() {
	// #region row-action
	deleteAction := RowAction("delete").
		Destructive().
		Can(func(ctx *ctxTable.TableRowAction[Account]) bool {
			return gate.Can(ctx, "delete", ctx.Model)
		})
	// #endregion row-action

	// #region select-column
	planColumn := SelectColumn("Plan").
		Options([]Pair{{Key: "free", Value: "Free"}, {Key: "pro", Value: "Pro"}}).
		// Without this, the column asks gate.Can(ctx, "update", ctx.Model).
		AuthorizeUsing(func(ctx *ctxTable.InlineEdit[Account]) bool {
			return gate.Can(ctx, "changePlan", ctx.Model) // AccountPolicy.ChangePlan
		})
	// #endregion select-column
	_, _ = deleteAction, planColumn
}
