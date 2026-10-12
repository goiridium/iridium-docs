package tableactions

import (
	"fmt"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/notification"
)

// Examples for v1/docs/tables/actions/header_actions.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	intro :=
		// #region intro
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				BadgeColumn("Status"),
				TextColumn("Amount"),
			).
			HeaderActions(
				HeaderAction("Send reminders").
					Icon(icons.Send).
					Outline().
					Callback(func(ctx *ctxTable.Table[Invoice]) error {
						// ... email every pending invoice
						notification.New("Reminders sent").
							Description("Every pending invoice got a friendly nudge.").
							Success().
							Send(ctx)
						return nil
					}),
			)
		// #endregion intro
	demo("header-actions-intro", intro)

	create :=
		// #region create
		HeaderAction("New invoice").
			Icon(icons.Plus).
			ModalTitle("New invoice").
			ModalSubmitLabel("Create").
			ModalForm(
				// No record in the route, so saving creates a new row.
				Form(getDriver()).
					Schema(
						FormInput("Name").Required(),
						FormInput("Email").Email(),
						FormSelect("Status").Options([]collections.Pair[string, string]{
							{Key: "active", Value: "Active"},
							{Key: "pending", Value: "Pending"},
							{Key: "archived", Value: "Archived"},
						}),
						FormInput("Amount").Integer(),
					).
					Action(func(ctx *ctxForm.FormSubmit[Invoice]) error {
						invoice, err := ctx.Save()
						if err != nil {
							return err
						}
						notification.New("Invoice created").
							Description(fmt.Sprintf("Invoice #%d for %s.", invoice.ID, invoice.Name)).
							Success().
							Send(ctx)
						return nil
					}),
			)
		// #endregion create
	demo("header-actions-create", invoices().HeaderActions(create))

	client :=
		// #region client
		HeaderAction("Find Grace").
			Icon(icons.Search).
			Ghost().
			Attributes(map[string]any{
				// `search` is the table's own Alpine state: setting it
				// searches the table just like typing would.
				"@click": "search = search === '' ? 'Grace' : ''",
			})
		// #endregion client
	demo("header-actions-client", Table(getDriver()).
		Columns(
			TextColumn("Name").Searchable(),
			BadgeColumn("Status"),
			TextColumn("Amount"),
		).
		HeaderActions(client))

	shortcut :=
		// #region shortcut
		HeaderAction("Refresh").
			Icon(icons.RefreshCw).
			Secondary().
			Shortcut("Shift+R").
			Callback(func(ctx *ctxTable.Table[Invoice]) error {
				ctx.RefreshTable()
				return nil
			})
		// #endregion shortcut
	demo("header-actions-shortcut", invoices().HeaderActions(shortcut))
}
