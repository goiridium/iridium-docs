package auth

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxtable"
)

// Examples for v1/docs/authentication/permissions/policies.md.

// #region policy
// accountPolicy decides what users may do with accounts: one check per
// ability. A check gets the account gate.Can was called with as *Account.
var accountPolicy = policy.For[Account]().
	// Admins create accounts. A create check is usually given an empty record.
	Ability("create", func(ctx ctxbase.CustomContext, _ *Account) bool {
		signedIn, _ := ctx.User()
		u, ok := signedIn.(*User)
		return ok && u.Role == "admin"
	}).
	// Admins edit any account, everyone else their own.
	Ability("update", func(ctx ctxbase.CustomContext, account *Account) bool {
		signedIn, _ := ctx.User()
		u, ok := signedIn.(*User)
		return ok && account != nil && (u.Role == "admin" || u.Email == account.Email)
	}).
	// AbilityResponse says why it refused.
	AbilityResponse("delete", func(ctx ctxbase.CustomContext, account *Account, _ ...any) auth.Response {
		signedIn, _ := ctx.User()
		if u, ok := signedIn.(*User); ok && u.Role == "admin" {
			return auth.Allow()
		}
		return auth.Deny("Only admins can delete accounts", "not-admin")
	}).
	// An ability of your own: any name works, matched exactly.
	Ability("changePlan", func(ctx ctxbase.CustomContext, _ *Account) bool {
		signedIn, _ := ctx.User()
		u, ok := signedIn.(*User)
		return ok && u.Role == "admin"
	})

// #endregion policy

func policyHooks() *policy.ModelPolicy[Account] {
	// #region hooks
	return policy.For[Account]().
		// BeforeFn runs ahead of every ability. Return a value to decide, or nil
		// to carry on to the ability's check.
		BeforeFn(func(ctx ctxbase.CustomContext, ability string) *bool {
			signedIn, _ := ctx.User()
			if u, ok := signedIn.(*User); ok && u.Email == "owner@example.com" {
				allowed := true
				return &allowed
			}
			return nil
		}).
		// AfterFn runs only for abilities the policy has no check for (result
		// is always false). Return true to allow one anyway.
		AfterFn(func(ctx ctxbase.CustomContext, ability string, result bool) bool {
			_, signedIn := ctx.User()
			return signedIn && ability == "view"
		})
	// #endregion hooks
}

// #region authorize
// UserPolicy implements policy.Policy itself, with a switch on the ability.
type UserPolicy struct{}

func (UserPolicy) Authorize(ctx ctxbase.CustomContext, ability string, args ...any) (auth.Response, bool) {
	var target *User
	if len(args) > 0 {
		target, _ = args[0].(*User) // the record gate.Can was given
	}
	current, _ := ctx.User()
	u, signedIn := current.(*User)
	switch ability {
	case "update":
		if signedIn && target != nil && (u.Role == "admin" || u.ID == target.ID) {
			return auth.Allow(), true
		}
		return auth.Deny("You can only edit your own profile"), true
	case "delete":
		if signedIn && u.Role == "admin" {
			return auth.Allow(), true
		}
		return auth.Deny("Only admins can delete users"), true
	}
	return auth.Response{}, false // no check for this ability
}

// #endregion authorize

func registerPolicies() {
	// #region register
	policy.RegisterPolicy(&Account{}, accountPolicy)
	// #endregion register

	// #region register-typed
	policy.RegisterTypedPolicy[Account](accountPolicy)
	// #endregion register-typed

	// #region register-many
	policy.RegisterPolicies(map[any]policy.Policy{
		&Account{}: accountPolicy,
		&User{}:    UserPolicy{},
	})
	// #endregion register-many
}

func callPolicies(ctx ctxbase.CustomContext, account *Account) {
	// #region call
	gate.Can(ctx, "create", &Account{}) // accountPolicy's "create" check
	gate.Can(ctx, "update", account)    // accountPolicy's "update" check

	response := gate.Inspect(ctx, "delete", account)
	_ = response.Message // "Only admins can delete accounts"
	_ = response.Code    // "not-admin"
	// #endregion call

	// #region collision
	gate.DefineGate("archive", func(ctx ctxbase.CustomContext, args ...any) bool {
		return true
	})
	gate.Can(ctx, "archive", account) // false: accountPolicy has no "archive" check
	gate.Can(ctx, "archive")          // true: no argument, so no policy
	// #endregion collision

	// #region direct
	policy.Check(accountPolicy, "update", ctx, account) // no registry, no Before/After
	// #endregion direct
}

func accountTableParts() {
	// #region row-action
	deleteAction := RowAction("delete").
		Destructive().
		Authorize(func(ctx *ctxtable.TableRowAction[Account]) (auth.Response, error) {
			return gate.Inspect(ctx, "delete", ctx.Model), nil // the policy's own denial and message
		})
	// #endregion row-action

	// #region select-column
	planColumn := SelectColumn("Plan").
		Options([]Pair{{Key: "free", Value: "Free"}, {Key: "pro", Value: "Pro"}}).
		// Without this, the column asks gate.Can(ctx, "update", ctx.Model).
		AuthorizeUsing(func(ctx *ctxtable.InlineEdit[Account]) bool {
			return gate.Can(ctx, "changePlan", ctx.Model) // accountPolicy's "changePlan"
		}).
		UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[Account]) error {
			ctx.Model.Plan = state
			_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
			return err
		})
	// #endregion select-column
	_, _ = deleteAction, planColumn
}
