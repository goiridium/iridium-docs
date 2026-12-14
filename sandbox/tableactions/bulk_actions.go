package tableactions

import (
	"fmt"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/notification"
	tableconfig "github.com/goiridium/iridium/core/table/config"
)

// Examples for v1/docs/tables/actions/bulk_actions.md. Each region is what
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
			BulkActions(
				BulkAction("Archive").
					Callback(func(ctx *ctxtable.TableBulkAction[Invoice]) error {
						for i := range ctx.Models {
							ctx.Models[i].Status = "archived"
							if _, err := getDriver().Update(ctx.Request.Context(), &ctx.Models[i]); err != nil {
								return err
							}
						}
						ctx.RefreshTable() // re-render the rows
						return nil
					}),
			)
		// #endregion intro
	demo("bulk-actions-intro", intro)

	deleteAction :=
		// #region delete
		BulkAction("Delete").
			Icon(icons.Trash2).
			Destructive().
			RequiresConfirmation().
			ConfirmationTitle("Delete these invoices?").
			Callback(func(ctx *ctxtable.TableBulkAction[Invoice]) error {
				invoices := make([]*Invoice, len(ctx.Models))
				for i := range ctx.Models {
					invoices[i] = &ctx.Models[i]
				}
				if err := getDriver().Delete(ctx.Request.Context(), invoices...); err != nil {
					return err
				}

				notification.New("Invoices deleted").
					Description(fmt.Sprintf("%d invoices were deleted.", len(ctx.Models))).
					Danger().
					Send(ctx)
				ctx.RefreshTable()
				return nil
			})
		// #endregion delete
	demo("bulk-actions-delete", invoices().BulkActions(deleteAction))

	total :=
		// #region total
		BulkAction("Total").
			Icon(icons.Info).
			Outline().
			Callback(func(ctx *ctxtable.TableBulkAction[Invoice]) error {
				sum := 0
				for _, m := range ctx.Models {
					sum += m.Amount
				}
				notification.New(fmt.Sprintf("$%d", sum)).
					Description(fmt.Sprintf("The total of the %d selected invoices.", len(ctx.Models))).
					Info().
					Send(ctx)
				return nil
			})
		// #endregion total
	demo("bulk-actions-total", invoices().BulkActions(total))

	purge :=
		// #region hidden
		BulkAction("Purge").
			Destructive().
			// The button renders before anything is selected, so HiddenFn and
			// DisabledFn get the table's context, not the selected rows.
			HiddenFn(func(ctx *ctxtable.Table[Invoice]) (bool, error) {
				return !isAdmin(ctx), nil
			}).
			Callback(func(ctx *ctxtable.TableBulkAction[Invoice]) error {
				// ...
				return nil
			})
		// #endregion hidden
	_ = invoices().BulkActions(purge)

	footer :=
		// #region position
		invoices().
			BulkActionPosition(tableconfig.BulkActionsFooter).
			BulkActions(
				BulkAction("Archive").
					Callback(func(ctx *ctxtable.TableBulkAction[Invoice]) error {
						// ...
						return nil
					}),
			)
		// #endregion position
	demo("bulk-actions-position", footer)
}

// isAdmin stands in for your own authorization check.
func isAdmin(ctx *ctxtable.Table[Invoice]) bool { return false }
