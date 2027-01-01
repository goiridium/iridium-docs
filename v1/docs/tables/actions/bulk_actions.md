# Bulk Actions
Bulk actions are actions that operate on a selection of records.

Once a table has a bulk action, its rows get a checkbox. Select one or more rows and the table's bulk actions appear.
A bar above the rows counts the selected ones. It has a button that removes the selection, and one that [selects every row that matches](#selecting-every-row).

You can define a bulk action like so:

<<< @/sandbox/tableactions/bulk_actions.go#intro{go}

<IridiumDemo id="bulk-actions-intro" />

*Select a few rows, then click **Archive**.*

Bulk actions are regular Iridium actions, so they support all the [common action methods](../../actions/index.md) (labels, icons, styles, confirmation, ...).

## Callback
A bulk action's callback receives a `*ctxtable.TableBulkAction[T]` context:

* `Models`: the selected records. Iridium sends the IDs of the selected rows and loads the records through your table's driver before calling you (in one query, with a driver that can look up several IDs at once, as the built-in ones can), so you get real models, not IDs.
* `TableRequest`: the table's state when the button was clicked (search, filters, sort, page, ...).
* `Request` / `Writer`: the underlying `*http.Request` and `http.ResponseWriter`.

`HasModels()` and `GetModels()` are small helpers over `Models`, and `RefreshTable()` re-renders the table.

A few things are handled for you before your callback runs:
* A request without any selected rows is refused (400), so your callback always has at least one model.
* Selected rows that no longer exist (deleted by someone else in the meantime) are skipped, and the user gets a warning notification saying how many were skipped. If none of them exists any more, your callback isn't called: the user is told so, and the table refreshes.
* A selection bigger than the `BulkActionMaxSelection` [config](../../getting-started/global_config.md#bulk-action-max-selection) value (1000 by default) is refused (400).

## Selecting Every Row
The checkbox in the table's header selects the rows on screen. **Select all N**, in the bar above the rows, selects every row that matches the table's search and filters, whichever page it's on.
Say a filter leaves 35 unpaid orders out of 240, ten to a page: *Select all 35* selects them all, and your callback gets those 35 records in `ctx.Models`.

* The selection is a list of rows. It stays as it is when the search or a filter changes, so your users can select the unpaid orders, filter for the late ones and add those.
* A row that starts to match later isn't selected. The button then offers one row more.
* With more matches than the `BulkActionMaxSelection` [config](../../getting-started/global_config.md#bulk-action-max-selection) value, the button is greyed, and an icon beside it says why. Your users can narrow the table down with a filter, or you can raise the limit (see [below](#large-selections)).

The button asks your table's driver for the matching rows. A driver that caps its answers, as an API's can, is asked again until it has given them all. Relationships aren't loaded, and none of your cells' callbacks (`StateFn`, `FormatFn`, ...) run.

:::warning Showing some users fewer rows
Do it in the driver's [scope](../data_source.md#scoping-rows), or in [OnTableRequest](../data_source.md#on-table-request): *Select all* follows both. It doesn't follow an [override of the resolver](../../advanced/overriding/resolvers.md) that lists the rows, so it would select the ones that override leaves out.
:::

A table with [`ClickToSelect`](../index.md#clicktoselect-doubleclick) has the bar too, with or without bulk actions.

## Large Selections
The browser sends the selection as a list of row IDs, and Iridium loads the records with one query before your callback runs.
With the GORM driver that query is a single `IN` over the table's primary key, with one bind parameter per selected row,
run inside the driver's scope (its global query):

```sql
SELECT * FROM "orders" WHERE "orders"."id" IN (?, ?, ?, ...)
```

The IDs aren't split into batches, so `BulkActionMaxSelection` is also what keeps this query under your database's limit on
bind parameters:

| Database | Bind parameters per query |
|---|---|
| SQLite | 32,766 (999 before SQLite 3.32) |
| PostgreSQL | 65,535 |
| MySQL | 65,535 |
| SQL Server | 2,100 |

The default of 1000 fits every one of them. Before you raise it, check your database's limit (on SQL Server, a few more
than 2,000 selected rows would fail the query), and keep in mind that every selected record is loaded into memory and
handed to your callback in `ctx.Models`.

The [slice driver](../../drivers/data/slice.md) looks the IDs up in memory, so no parameter limit applies. A driver without a
`FindByIDs` of its own (a custom driver, or one that embeds a built-in driver and overrides `FindByID`) is asked one
`FindByID` per selected row instead, so a large selection costs one query per row.

After a successful bulk action the table clears its selection. It doesn't re-render its rows though: if you changed your data,
call `ctx.RefreshTable()` as in the example above.

## Confirmation & Notifications
Use `RequiresConfirmation` for anything destructive, and send a [notification](../../notifications/index.md) to tell your users how it went:

<<< @/sandbox/tableactions/bulk_actions.go#delete{go}

<IridiumDemo id="bulk-actions-delete" :min-height="300" />

*Deleted rows stay deleted until you reload this page.*

The dialog says how many rows it's about: "This applies to 3 selected rows." A `ConfirmationMessage` of your own takes its place.

Bulk actions don't have to change anything. This one just adds up the selection:

<<< @/sandbox/tableactions/bulk_actions.go#total{go}

<IridiumDemo id="bulk-actions-total" />

## Hidden & Disabled
Bulk action buttons are rendered with the table, before anything is selected. So unlike their callbacks, a bulk action's
`HiddenFn`, `DisabledFn`, `LabelFn`, etc. receive the table's context (`*ctxtable.Table[T]`), not the selected rows:

<<< @/sandbox/tableactions/bulk_actions.go#hidden{go}

Hidden and disabled bulk actions also refuse their requests with a 403, and `Authorize` guards them like it does [row actions](./row_actions.md#authorization).
One difference: a bulk action's `Authorize` check needs the selected rows, which don't exist yet when the button renders, so it never hides a bulk action's button.
The request is refused with a 403 instead. Use `HiddenFn` to hide it.

## Position
By default bulk actions sit in the table's header. `BulkActionPosition` moves them:

* `BulkActionsHeader`: in the header, above the rows - default
* `BulkActionsFooter`: below the rows
* `BulkActionsHidden`: not shown

The bar that counts the selected rows stays above the rows, wherever the bulk actions are. When the top of the table is scrolled out of view, the bar stays right below the top bar, over the rows.

<<< @/sandbox/tableactions/bulk_actions.go#position{go}

<IridiumDemo id="bulk-actions-position" />

*The positions live in `github.com/goiridium/iridium/core/table/config`, imported here as `tableconfig`.*
