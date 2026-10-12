package tableactions

import (
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/notification"
)

// Examples for v1/docs/tables/actions/row_actions.md. Each region is what the
// page shows, and the live example below it runs that exact code.

func init() {
	intro :=
		// #region intro
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				BadgeColumn("Status"),
				TextColumn("Amount"),
			).
			RowActions(
				RowAction("Approve").
					Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
						ctx.Model.Status = "active"
						if _, err := getDriver().Update(ctx.Request.Context(), ctx.Model); err != nil {
							return err
						}
						ctx.RefreshTable() // re-render the rows so the new status shows
						return nil
					}),
			)
		// #endregion intro
	demo("row-actions-intro", intro)

	notify :=
		// #region notify
		RowAction("Remind").
			Icon(icons.Mail).
			Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
				// ... send the reminder email
				notification.New("Reminder sent").
					Description(fmt.Sprintf("We've emailed %s about invoice #%d.", ctx.Model.Email, ctx.Model.ID)).
					Success().
					Send(ctx)
				return nil
			})
		// #endregion notify
	demo("row-actions-notify", invoices().RowActions(notify))

	confirm :=
		// #region confirm
		RowAction("Delete").
			Icon(icons.Trash2).
			Destructive().
			RequiresConfirmation().
			ConfirmationTitle("Delete invoice?").
			ConfirmationMessageFn(func(ctx *ctxTable.TableRowAction[Invoice]) string {
				return fmt.Sprintf("%s's invoice will be gone for good.", ctx.Model.Name)
			}).
			Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
				if err := getDriver().Delete(ctx.Request.Context(), ctx.Model); err != nil {
					return err
				}
				ctx.RefreshTable()
				return nil
			})
		// #endregion confirm
	demo("row-actions-confirm", invoices().RowActions(confirm))

	modal :=
		// #region modal
		RowAction("Edit").
			Icon(icons.Pencil).
			Outline().
			ModalTitle("Edit invoice").
			ModalDescription("Changes are saved straight to the row.").
			ModalSubmitLabel("Save").
			ModalForm(
				// The form loads the clicked row through its driver.
				Form(getDriver()).
					Schema(
						FormInput("Name"),
						FormSelect("Status").Options([]collections.Pair[string, string]{
							{Key: "active", Value: "Active"},
							{Key: "pending", Value: "Pending"},
							{Key: "archived", Value: "Archived"},
						}),
						FormInput("Amount").Integer(),
					).
					Action(func(ctx *ctxForm.FormSubmit[Invoice]) error {
						_, err := ctx.Save()
						return err
					}),
			)
		// #endregion modal
	demo("row-actions-modal", invoices().RowActions(modal))

	link :=
		// #region link
		RowAction("Wikipedia").
			Icon(icons.ExternalLink).
			Link().
			AttributesFn(func(ctx *ctxTable.TableRowAction[Invoice]) map[string]any {
				page := "https://en.wikipedia.org/wiki/" + strings.ReplaceAll(ctx.Model.Name, " ", "_")
				return map[string]any{
					"@click": fmt.Sprintf("window.open(%q, '_blank')", page),
				}
			})
		// #endregion link
	demo("row-actions-link", invoices().RowActions(link))

	visibility :=
		// #region visibility
		RowAction("Activate").
			Icon(icons.Check).
			// Archived invoices don't get the button at all...
			HiddenFn(func(ctx *ctxTable.TableRowAction[Invoice]) bool {
				return ctx.Model.Status == "archived"
			}).
			// ...and active ones can't be activated twice.
			DisabledFn(func(ctx *ctxTable.TableRowAction[Invoice]) bool {
				return ctx.Model.Status == "active"
			}).
			Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
				ctx.Model.Status = "active"
				if _, err := getDriver().Update(ctx.Request.Context(), ctx.Model); err != nil {
					return err
				}
				ctx.RefreshTable()
				return nil
			})
		// #endregion visibility
	demo("row-actions-visibility", invoices().RowActions(visibility))

	// #region style
	copyEmail := RowAction("Copy").
		Icon(icons.Copy).
		Label(""). // icon-only: the tooltip names it
		Tooltip("Copy the email address").
		Ghost().
		AttributesFn(func(ctx *ctxTable.TableRowAction[Invoice]) map[string]any {
			return map[string]any{"@click": fmt.Sprintf("navigator.clipboard.writeText(%q)", ctx.Model.Email)}
		})

	archive := RowAction("Archive").
		Secondary().
		LabelFn(func(ctx *ctxTable.TableRowAction[Invoice]) string {
			if ctx.Model.Status == "archived" {
				return "Restore"
			}
			return "Archive"
		}).
		IconFn(func(ctx *ctxTable.TableRowAction[Invoice]) *icon.Icon {
			if ctx.Model.Status == "archived" {
				return icons.ArchiveRestore
			}
			return icons.Archive
		}).
		Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
			if ctx.Model.Status == "archived" {
				ctx.Model.Status = "pending"
			} else {
				ctx.Model.Status = "archived"
			}
			if _, err := getDriver().Update(ctx.Request.Context(), ctx.Model); err != nil {
				return err
			}
			ctx.RefreshTable()
			return nil
		})
	// #endregion style
	demo("row-actions-style", invoices().RowActions(copyEmail, archive))

	refund :=
		// #region can
		RowAction("Refund").
			// Runs before the callback (and before a modal form opens or
			// submits). A refused request gets a 403.
			Can(func(ctx *ctxTable.TableRowAction[Invoice]) bool {
				_, signedIn := ctx.User()
				return signedIn && ctx.Model.Status != "archived"
			}).
			Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
				// ...
				return nil
			})
		// #endregion can
	_ = invoices().RowActions(refund)
}
