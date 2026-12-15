package tableactions

import (
	"fmt"
	"github.com/a-h/templ"
	"net/url"
	"strings"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/notification"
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
					Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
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
			Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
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
			ConfirmationMessageFn(func(ctx *ctxtable.TableRowAction[Invoice]) (string, error) {
				return fmt.Sprintf("%s's invoice will be gone for good.", ctx.Model.Name), nil
			}).
			Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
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
					Action(func(ctx *ctxform.FormSubmit[Invoice]) error {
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
			URLFn(func(ctx *ctxtable.TableRowAction[Invoice]) (string, error) {
				return "https://en.wikipedia.org/wiki/" + url.PathEscape(strings.ReplaceAll(ctx.Model.Name, " ", "_")), nil
			}).
			OpenInNewTab()
		// #endregion link
	demo("row-actions-link", invoices().RowActions(link))

	visibility :=
		// #region visibility
		RowAction("Activate").
			Icon(icons.Check).
			// Archived invoices don't get the button at all...
			HiddenFn(func(ctx *ctxtable.TableRowAction[Invoice]) (bool, error) {
				return ctx.Model.Status == "archived", nil
			}).
			// ...and active ones can't be activated twice.
			DisabledFn(func(ctx *ctxtable.TableRowAction[Invoice]) (bool, error) {
				return ctx.Model.Status == "active", nil
			}).
			Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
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
		AttributesFn(func(ctx *ctxtable.TableRowAction[Invoice]) (templ.Attributes, error) {
			return templ.Attributes{"@click": fmt.Sprintf("navigator.clipboard.writeText(%q)", ctx.Model.Email)}, nil
		})

	archive := RowAction("Archive").
		Secondary().
		LabelFn(func(ctx *ctxtable.TableRowAction[Invoice]) (string, error) {
			if ctx.Model.Status == "archived" {
				return "Restore", nil
			}
			return "Archive", nil
		}).
		IconFn(func(ctx *ctxtable.TableRowAction[Invoice]) (*icon.Icon, error) {
			if ctx.Model.Status == "archived" {
				return icons.ArchiveRestore, nil
			}
			return icons.Archive, nil
		}).
		Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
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
			Authorize(func(ctx *ctxtable.TableRowAction[Invoice]) (auth.Response, error) {
				_, signedIn := ctx.User()
				return auth.AllowIf(signedIn && ctx.Model.Status != "archived"), nil
			}).
			Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
				// ...
				return nil
			})
		// #endregion can
	_ = invoices().RowActions(refund)
}
