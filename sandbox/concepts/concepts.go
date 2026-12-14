//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Account -source=fields/account.go
package concepts

import (
	"net/http"
	"sync"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	irfields "github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/fields"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/getting-started/concepts.md. Only the live example is
// registered; the other regions compile, but nothing calls them.

var (
	accounts      []fields.Account
	accountsMu    sync.RWMutex
	accountDriver = slicedriver.New(&accounts, &accountsMu)
)

func init() {
	examples.Form("concepts-label-fn", Form().Schema(
		// #region label-fn
		FormInput("Name").
			Live(), // re-render the form as the user types

		FormInput("Email").
			LabelFn(func(ctx *ctxform.Field[fields.Account]) (string, error) {
				name, _ := ctx.Get("Name")
				if name == "" {
					return "Email", nil
				}
				return name + "'s email", nil
			}),
		// #endregion label-fn
	))
}

// #region structure
// The panel: everything under /admin.
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.New(mux).
		Path("admin").
		PanelMiddleware(middleware.Spa).
		PanelItems(
			// A resource: a set of pages for one model.
			Resource("Accounts").Pages(
				// A page holding a table, with an action on each row.
				ListPage(
					Table(accountDriver).
						Columns(TextColumn("Name"), TextColumn("Email")).
						RowActions(RowAction("Deactivate")),
				),
				// A page holding a form.
				EditPage(accountForm()),
			),
		)
}

// #endregion structure

func aliases() {
	// #region aliases
	// with the generated aliases
	FormInput("Email")

	// without them
	irfields.NewInput[fields.Account]("Email")
	// #endregion aliases
}

func pairs() {
	// #region pair
	// without the alias
	FormSelect("Plan").Options([]collections.Pair[string, string]{
		{Key: "free", Value: "Free"},
		{Key: "pro", Value: "Pro"},
	})

	// with it
	FormSelect("Plan").Options([]Pair{
		{Key: "free", Value: "Free"},
		{Key: "pro", Value: "Pro"},
	})
	// #endregion pair
}

func names() {
	// #region names
	Form(accountDriver).Schema(
		FormInput("Email"),        // Account.Email
		FormInput("Tags[0]"),      // Account.Tags[0]
		FormInput("Tags[1]"),      // Account.Tags[1]
		FormSwitch("SendWelcome"), // no such field: Iridium keeps the value, but won't save it
	)
	// #endregion names
}

func drivers() {
	// #region driver
	var (
		accounts   []fields.Account
		accountsMu sync.RWMutex
	)
	driver := slicedriver.New(&accounts, &accountsMu)

	Table(driver) // lists, searches, sorts and pages through it
	Form(driver)  // loads and saves one record through it
	// #endregion driver
}

// #region built-once
// Runs once, when you build your panel.
func accountForm() *AccountForm {
	return Form(accountDriver).Schema(
		// A static value: stored as is.
		FormInput("Name").
			Label("Your name"),

		// A callback: stored, then run every time the form renders.
		FormInput("Email").
			LabelFn(func(ctx *ctxform.Field[fields.Account]) (string, error) {
				if ctx.Operation == enum.FormOperationEdit.String() {
					return "New email", nil
				}
				return "Email", nil
			}),
	)
}

// #endregion built-once

func contexts() {
	// #region contexts
	Table(accountDriver).
		Columns(
			TextColumn("Email").
				// a cell callback gets the row it's drawing
				StateFn(func(value string, ctx *ctxdriver.TableCell[fields.Account]) (string, error) {
					return ctx.Model.Name + " <" + value + ">", nil
				}),
		).
		RowActions(
			RowAction("Deactivate").
				// a row action gets the row it was clicked on, and the request
				Callback(func(ctx *ctxtable.TableRowAction[fields.Account]) error {
					ctx.Model.Active = false
					_, err := accountDriver.Update(ctx.Request.Context(), ctx.Model)
					ctx.RefreshTable()
					return err
				}),
		)
	// #endregion contexts
}

var (
	_ = NewAdminPanel
	_ = aliases
	_ = pairs
	_ = names
	_ = drivers
	_ = contexts
)
