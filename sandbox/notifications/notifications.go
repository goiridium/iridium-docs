package notifications

import (
	"time"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxNotification"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/notification"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/notifications/index.md. Each region is what the page
// shows, and the live example below it runs that exact code.

// TableAction is a table header action, the buttons every example uses.
type TableAction = actions.ActionResolvable[*ctxTable.Table[Invoice], *ctxTable.Table[Invoice], Invoice]

func init() {
	intro :=
		// #region intro
		HeaderAction("Mark all paid").
			Callback(func(ctx *ctxTable.Table[Invoice]) error {
				// ... mark every invoice as paid
				notification.New("Invoices marked as paid").Success().Send(ctx)
				return nil
			})
		// #endregion intro
	demo("notifications-intro", intro)

	types := HeaderAction("Show all four").
		Callback(func(ctx *ctxTable.Table[Invoice]) error {
			// #region types
			notification.New("Invoice paid").Success().Send(ctx)
			notification.New("Payment failed").Danger().Send(ctx)
			notification.New("Card expires soon").Warning().Send(ctx)
			notification.New("Version 2.4 is out").Info().Send(ctx)
			// #endregion types
			return nil
		})
	demo("notifications-types", types)

	description := HeaderAction("Import").
		Callback(func(ctx *ctxTable.Table[Invoice]) error {
			// #region description
			notification.New("Import finished").
				Description("128 invoices were added, 3 were skipped.").
				Success().
				Send(ctx)
			// #endregion description
			return nil
		})
	demo("notifications-description", description)

	icon := HeaderAction("Email invoices").
		Callback(func(ctx *ctxTable.Table[Invoice]) error {
			// #region icon
			notification.New("Invoices emailed").
				Description("3 customers will have theirs in a minute.").
				Success().
				Icon(icons.Mail).
				Send(ctx)
			// #endregion icon
			return nil
		})
	demo("notifications-icon", icon)

	positioned := []*notification.Notification{
		// #region positions
		notification.New("Top left").TopLeft(),
		notification.New("Top").Top(),
		notification.New("Top right").TopRight(),
		notification.New("Bottom left").BottomLeft(),
		notification.New("Bottom").Bottom(),
		notification.New("Bottom right").BottomRight(),
		// or, with the position as a value:
		notification.New("Saved").Position(notification.Bottom),
		// #endregion positions
	}
	demo("notifications-positions", sendEach(positioned[:6])...)

	timed := []*notification.Notification{
		// #region timeout
		// Stays for 15 seconds instead of 5.
		notification.New("Backup running").TimeoutMs(15000),
		// Stays until it's closed.
		notification.New("Disk almost full").Warning().MustBeDismissed(),
		// Has no close button: it goes when its time is up.
		notification.New("Signing you out...").NotDismissable(),
		// #endregion timeout
	}
	demo("notifications-timeout", sendEach(timed)...)

	background :=
		// #region background
		HeaderAction("Generate report").
			Callback(func(ctx *ctxTable.Table[Invoice]) error {
				go func() {
					time.Sleep(3 * time.Second) // ... the slow part
					notification.New("Your report is ready").Success().Send(ctx)
				}()
				notification.New("Generating your report").
					Description("We'll let you know when it's done.").
					Send(ctx)
				return nil
			})
		// #endregion background
	demo("notifications-background", background)

	// #region actions
	archive := HeaderAction("Archive").
		Callback(func(ctx *ctxTable.Table[Invoice]) error {
			// ... archive the invoice
			notification.New("Invoice archived").
				Description("Ada Lovelace, $125").
				Actions(notification.Invoke(undoArchive, archivedInvoice{ID: 1})).
				Send(ctx)
			return nil
		})
	// #endregion actions
	demo("notifications-actions", archive)

	copyLink :=
		// #region client
		HeaderAction("Copy link").
			Outline().
			Attributes(map[string]any{
				// No Callback: the button never talks to the server.
				"@click": "$dispatch('notify', { type: 'success', message: 'Link copied', description: 'Paste it anywhere.' })",
			})
		// #endregion client
	// #region client-burn
	startUpload := HeaderAction("Start upload").
		Outline().
		Attributes(map[string]any{
			"@click": "$dispatch('notify', { id: 'upload', message: 'Uploading...', mustBeDismissed: true, dismissable: false })",
		})
	finishUpload := HeaderAction("Finish upload").
		Outline().
		Attributes(map[string]any{
			"@click": "$dispatch('toast-burn', { id: 'upload' })",
		})
	// #endregion client-burn
	demo("notifications-client", copyLink, startUpload, finishUpload)
}

// #region action-definition
type archivedInvoice struct {
	ID uint
}

var undoArchive = notification.Register(
	notification.NewAction("undo-archive", func(ctx *ctxNotification.Action[archivedInvoice]) error {
		// ... restore the invoice with ID ctx.Payload.ID
		notification.New("Invoice restored").Success().Send(ctx)
		return nil
	}).Label("Undo"),
)

// #endregion action-definition

// sendEach gives every notification a button that sends it.
func sendEach(list []*notification.Notification) []*TableAction {
	buttons := make([]*TableAction, len(list))
	for i, n := range list {
		buttons[i] = HeaderAction(n.TitleStr).
			Outline().
			Callback(func(ctx *ctxTable.Table[Invoice]) error {
				n.Send(ctx)
				return nil
			})
	}
	return buttons
}

// demo serves a small invoices table with buttons in its header as the docs
// example <slug>.
func demo(slug string, buttons ...*TableAction) {
	list := make([]actions.IActionResolvable[Invoice], len(buttons))
	for i, b := range buttons {
		list[i] = b
	}
	examples.Table(slug, Table(getDriver()).
		Columns(
			TextColumn("Name"),
			BadgeColumn("Status"),
			TextColumn("Amount"),
		).
		HeaderActions(list...))
}

// DefaultPosition is shown in the docs only.
func DefaultPosition() *config.IridiumConfig {
	// #region config
	cfg := config.NewIridiumConfig()
	cfg.NotificationPosition = notification.Bottom
	// #endregion config
	return cfg
}
