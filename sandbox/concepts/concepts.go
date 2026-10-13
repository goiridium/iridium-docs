//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Account -source=fields/account.go
package concepts

import (
	"net/http"
	"sync"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
	"github.com/goiridium/iridium-specs/sandbox/fields"
)

// Examples for v1/docs/getting-started/concepts.md. Only the live example is
// registered; the other regions compile, but nothing calls them.

var (
	accounts      []fields.Account
	accountsMu    sync.RWMutex
	accountDriver = slicedriver.NewSliceDriver(&accounts, &accountsMu)
)

func init() {
	examples.Form("concepts-label-fn", Form().Schema(
		// #region label-fn
		FormInput("Name").
			Live(), // re-render the form as the user types

		FormInput("Email").
			LabelFn(func(ctx FieldContext) string {
				name, _ := ctx.Get("Name")
				if name == "" {
					return "Email"
				}
				return name + "'s email"
			}),
		// #endregion label-fn
	))
}

// #region structure
// The panel: everything under /admin.
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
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
	components.NewInputResolvable[fields.Account, string]("Email")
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
	driver := slicedriver.NewSliceDriver(&accounts, &accountsMu)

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
			LabelFn(func(ctx FieldContext) string {
				if ctx.Operation == enum.FormOperationEdit.String() {
					return "New email"
				}
				return "Email"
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
				StateFn(func(value string, ctx TableCellContext) string {
					return ctx.Model.Name + " <" + value + ">"
				}),
		).
		RowActions(
			RowAction("Deactivate").
				// a row action gets the row it was clicked on, and the request
				Callback(func(ctx *ctxTable.TableRowAction[fields.Account]) error {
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
