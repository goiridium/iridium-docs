package tableactions

import (
	"net/url"

	"github.com/goiridium/iridium-icons/icon/icons"
	blockconfig "github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/notification"
	tableconfig "github.com/goiridium/iridium/core/table/config"
)

// Examples for v1/docs/tables/actions/grouped_row_actions.md. Each region is what the page shows, and the live example
// below it runs that exact code.

// #region set-status
// setStatus saves a new status on the row behind ctx and refreshes the table.
func setStatus(ctx *ctxtable.TableRowAction[Invoice], status string) error {
	ctx.Model.Status = status
	if _, err := getDriver().Update(ctx.Request.Context(), ctx.Model); err != nil {
		return err
	}
	ctx.RefreshTable()
	return nil
}

// #endregion set-status

func init() {
	intro :=
		// #region intro
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				BadgeColumn("Status"),
				TextColumn("Amount"),
			).
			GroupedActions(
				GroupedActions().
					MenuActions(
						MenuAction("Approve").
							Icon(icons.Check).
							Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
								return setStatus(ctx, "active")
							}),
						MenuAction("Archive").
							Icon(icons.Archive).
							Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
								return setStatus(ctx, "archived")
							}),
					),
			)
		// #endregion intro
	demo("grouped-row-actions-intro", intro)

	groups :=
		// #region groups
		GroupedActions().
			MenuTitle("Invoice").
			ShowGroupNames().
			MenuActions(
				MenuAction("Approve").
					GroupName("Status").
					Icon(icons.Check).
					DisabledFn(func(ctx *ctxtable.TableRowAction[Invoice]) (bool, error) {
						return ctx.Model.Status == "active", nil
					}).
					Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
						return setStatus(ctx, "active")
					}),
				MenuAction("Archive").
					GroupName("Status").
					Icon(icons.Archive).
					HiddenFn(func(ctx *ctxtable.TableRowAction[Invoice]) (bool, error) {
						return ctx.Model.Status == "archived", nil
					}).
					Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
						return setStatus(ctx, "archived")
					}),
				MenuAction("Delete").
					GroupName("Danger zone").
					Icon(icons.Trash2).
					Destructive(). // coloured as a danger
					RequiresConfirmation().
					ConfirmationTitle("Delete invoice?").
					Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
						if err := getDriver().Delete(ctx.Request.Context(), ctx.Model); err != nil {
							return err
						}
						notification.New("Invoice deleted").Danger().Send(ctx)
						ctx.RefreshTable()
						return nil
					}),
			)
		// #endregion groups
	demo("grouped-row-actions-groups", invoices().GroupedActions(groups))

	modal :=
		// #region modal
		GroupedActions().
			MenuActions(
				MenuAction("Edit").
					Icon(icons.Pencil).
					ModalTitle("Edit invoice").
					ModalForm(
						Form(getDriver()).
							Schema(
								FormInput("Name"),
								FormInput("Amount").Integer(),
							).
							Action(func(ctx *ctxform.FormSubmit[Invoice]) error {
								_, err := ctx.Save()
								return err
							}),
					),
			)
		// #endregion modal
	demo("grouped-row-actions-modal", invoices().GroupedActions(modal))

	links :=
		// #region links
		GroupedActions().
			MenuActions(
				MenuAction("Email").
					Icon(icons.Mail).
					URLFn(func(ctx *ctxtable.TableRowAction[Invoice]) (string, error) {
						return "mailto:" + ctx.Model.Email, nil
					}),
				MenuAction("Search the web").
					Icon(icons.ExternalLink).
					URLFn(func(ctx *ctxtable.TableRowAction[Invoice]) (string, error) {
						return "https://duckduckgo.com/?q=" + url.QueryEscape(ctx.Model.Name), nil
					}).
					OpenInNewTab(),
			)
		// #endregion links
	demo("grouped-row-actions-links", invoices().GroupedActions(links))

	trigger :=
		// #region trigger
		GroupedActions().
			TriggerLabel("Manage").
			TriggerIcon(icons.ChevronDown).
			TriggerStyle(blockconfig.ButtonStyleOutline).
			MenuActions(
				MenuAction("Approve").
					Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
						return setStatus(ctx, "active")
					}),
			)
		// #endregion trigger
	demo("grouped-row-actions-trigger", invoices().GroupedActions(trigger))

	left :=
		// #region left
		invoices().
			GroupedActionPosition(tableconfig.GroupedActionsLeft). // or .GroupedActionLeft()
			BulkActions(
				BulkAction("Archive").
					Callback(func(ctx *ctxtable.TableBulkAction[Invoice]) error {
						// ...
						return nil
					}),
			).
			GroupedActions(
				GroupedActions().
					MenuActions(
						MenuAction("Approve").
							Callback(func(ctx *ctxtable.TableRowAction[Invoice]) error {
								return setStatus(ctx, "active")
							}),
					),
			)
		// #endregion left
	demo("grouped-row-actions-left", left)
}
