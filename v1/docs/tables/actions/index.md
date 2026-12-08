# Table Actions
Table actions act on individual rows, on a selection of rows, or on the table as a whole.

Iridium supports the following table actions:

* [Row Actions](./row_actions.md): buttons inside each row.
* [Bulk Actions](./bulk_actions.md): buttons that act on the rows your users have selected.
* [Header Actions](./header_actions.md): buttons in the table's header.
* [Grouped Row Actions](./grouped_row_actions.md): a dropdown menu of actions inside each row.
* [Context Menu](./context_menu.md): the same menu, opened by right-clicking a row.

## Contexts
Each kind of action hands its callback a context with what it needs to know:

| Action | Constructor | Callback context | What's on it |
|---|---|---|---|
| Row | `RowAction(name)` | `*ctxtable.TableRowAction[T]` | `Model` (the row), `RowIndex`, `TableRequest` |
| Grouped row | `MenuAction(name)` | `*ctxtable.TableRowAction[T]` | `Model` (the row), `RowIndex`, `TableRequest` |
| Bulk | `BulkAction(name)` | `*ctxtable.TableBulkAction[T]` | `Models` (the selected rows), `TableRequest` |
| Header | `HeaderAction(name)` | `*ctxtable.Table[T]` | `TableRequest`, `TableFEID` (see [header actions](./header_actions.md#table-state)) |

`TableRequest` is the table's state when the button was clicked: its search, filters, sort and page.

Every callback returns an `error`. Returning one stops the action: the error is logged on the server, and your user gets a generic error, never its text (see [actions](../../actions/index.md)).

You don't need to give table actions a driver: the table hands its own driver to every action you pass it, and row and bulk actions use it to load their rows before your callback runs.

:::tip Refreshing the table
Actions don't re-render your table on their own. After changing your data, call `ctx.RefreshTable()` so your users see the change. Saving a [modal form](./row_actions.md#modal-forms) refreshes the table for you.
:::

## Common Methods
Table actions share their configuration methods (labels, icons, styles, confirmation, visibility, attributes, ...) with every other action in Iridium. See [actions](../../actions/index.md) for the full list.
