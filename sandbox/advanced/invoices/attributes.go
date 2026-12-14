package invoices

import (
	"fmt"
	"sync"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/notification"

	"github.com/goiridium/iridium-docs/sandbox/examples"
	"github.com/goiridium/iridium-docs/sandbox/tableactions"
)

// Table examples for v1/docs/advanced/attributes.md. Each region is what the
// page shows, and the live example below it runs that exact code.

type Invoice = tableactions.Invoice

var (
	rows = []Invoice{
		{ID: 1, Name: "Ada Lovelace", Email: "ada@example.com", Status: "active", Amount: 125},
		{ID: 2, Name: "Alan Turing", Email: "alan@example.com", Status: "pending", Amount: 250},
		{ID: 3, Name: "Grace Hopper", Email: "grace@example.com", Status: "archived", Amount: 375},
		{ID: 4, Name: "Radia Perlman", Email: "radia@example.com", Status: "active", Amount: 500},
	}
	rowsMu sync.RWMutex
)

func getDriver() driver.IDriver[Invoice] {
	return slicedriver.New(&rows, &rowsMu)
}

func init() {
	clientSide :=
		// #region data
		RowAction("Copy email").
			Icon(icons.Copy).
			// No Callback: the button never talks to the server.
			AttributesFn(func(ctx *ctxtable.TableRowAction[Invoice]) (templ.Attributes, error) {
				return templ.Attributes{
					// The row's data goes in a data-* attribute, as a value...
					"data-email": ctx.Model.Email,
					// ...and the script reads it from there.
					"@click": "navigator.clipboard.writeText($el.dataset.email)",
				}, nil
			})
		// #endregion data
	examples.Table("attributes-row-data", invoices().RowActions(clientSide))

	serverSide :=
		// #region trigger
		Table(getDriver()).
			Attributes(templ.Attributes{
				// One listener on the table, for every row's button.
				"@copy-to-clipboard.window": "navigator.clipboard.writeText($event.detail.text)",
			}).
			Columns(
				TextColumn("Name"),
				BadgeColumn("Status"),
			).
			RowActions(
				RowAction("Share").
					Icon(icons.Link).
					Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
						// Fires the copy-to-clipboard event in the browser.
						ctx.Trigger("copy-to-clipboard", map[string]string{
							"text": fmt.Sprintf("https://example.com/invoices/%d", ctx.Model.ID),
						})
						notification.New("Link copied").Success().Send(ctx)
						return nil
					}),
			)
		// #endregion trigger
	examples.Table("attributes-hx-trigger", serverSide)
}

// invoices is the table the row action examples start from.
func invoices() *InvoiceTable {
	return Table(getDriver()).
		Columns(
			TextColumn("Name"),
			TextColumn("Email"),
		)
}
