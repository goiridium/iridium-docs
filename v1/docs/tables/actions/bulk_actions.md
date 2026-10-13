# Bulk Actions
Bulk actions allow you to define methods that operate over a selection of records.

Once a table has a bulk action, its rows get a checkbox. Select one or more rows and the table's bulk actions appear
(with a count of the selected rows and a button to clear the selection).

You can define a bulk action as so:

<<< @/sandbox/tableactions/bulk_actions.go#intro{go}

<IridiumDemo id="bulk-actions-intro" />

*Select a few rows, then click **Archive**.*

Bulk actions are regular Iridium actions, so they support all the [common action methods](../../actions/index.md) (labels, icons, styles, confirmation, ...).

## Callback
A bulk action's callback receives a `*ctxTable.TableBulkAction[T]` context:

* `Models`: the selected records. Iridium sends the IDs of the selected rows and loads the records through your table's driver before calling you (in one query, with a driver that can look up several IDs at once, as the built-in ones can), so you get real models, not IDs.
* `TableRequest`: the table's state when the button was clicked (search, filters, sort, page, ...).
* `Request` / `Writer`: the underlying `*http.Request` and `http.ResponseWriter`.

`HasModels()` and `GetModels()` are small helpers over `Models`, and `RefreshTable()` re-renders the table.

A few things are handled for you before your callback runs:
* A request without any selected rows is refused (400), so your callback always has at least one model.
* Selected rows that no longer exist (deleted by someone else in the meantime) are skipped, and the user gets a warning notification saying how many were skipped.
* A selection bigger than the `BulkActionMaxSelection` [config](../../getting-started/global_config.md#bulk-action-max-selection) value (1000 by default) is refused (400).

After a successful bulk action the table clears its selection. It doesn't re-render its rows though: if you changed your data,
call `ctx.RefreshTable()` as in the example above.

## Confirmation & Notifications
Use `RequiresConfirmation` for anything destructive, and send a [notification](../../notifications/index.md) to tell your users how it went:

<<< @/sandbox/tableactions/bulk_actions.go#delete{go}

<IridiumDemo id="bulk-actions-delete" :min-height="300" />

*Deleted rows stay deleted until you reload this page.*

Bulk actions don't have to change anything. This one just adds up the selection:

<<< @/sandbox/tableactions/bulk_actions.go#total{go}

<IridiumDemo id="bulk-actions-total" />

## Hidden & Disabled
Bulk action buttons are rendered with the table, before anything is selected. So unlike their callbacks, a bulk action's
`HiddenFn`, `DisabledFn`, `LabelFn`, etc. receive the table's context (`*ctxTable.Table[T]`), not the selected rows:

<<< @/sandbox/tableactions/bulk_actions.go#hidden{go}

Hidden and disabled bulk actions also refuse their requests with a 403, and `Can` guards them like it does [row actions](./row_actions.md#authorization).
One difference: a bulk action's `Can` needs the selected rows, which don't exist yet when the button renders, so `Can` never hides a bulk action's button.
The request is refused with a 403 instead. Use `HiddenFn` to hide it.

## Position
By default bulk actions sit in the table's header. `BulkActionPosition` moves them:

* `BulkActionsHeader`: in the header, above the rows - default
* `BulkActionsFooter`: below the rows
* `BulkActionsHidden`: not shown

<<< @/sandbox/tableactions/bulk_actions.go#position{go}

<IridiumDemo id="bulk-actions-position" />

*The positions live in `github.com/goiridium/iridium/core/table/config`, imported here as `tableconfig`.*
