package tableactions

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
)

// Examples for v1/docs/tables/actions/context_menu.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	contextMenu :=
		// #region context-menu
		invoices().
			RightClickContextMenu().
			GroupedActions(
				GroupedActions().
					MenuActions(
						MenuAction("Approve").
							Icon(icons.Check).
							Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
								return setStatus(ctx, "active")
							}),
						MenuAction("Archive").
							Icon(icons.Archive).
							Callback(func(ctx *ctxTable.TableRowAction[Invoice]) error {
								return setStatus(ctx, "archived")
							}),
					),
			)
		// #endregion context-menu
	demo("context-menu-intro", contextMenu)
}
