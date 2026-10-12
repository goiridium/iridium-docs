# Header Actions
A table's header actions are simply actions that sit within the header of your table, next to the search bar. They act on the table as a whole rather than on a row: think *New invoice*, *Export*, or *Send reminders*.

## Getting Started
A table definition can accept a list of header actions as so:

<<< @/sandbox/tableactions/header_actions.go#intro{go}

<IridiumDemo id="header-actions-intro" />

## Methods
Header actions support the common action configuration methods (labels, icons, styles, confirmation, shortcuts, attributes, ...), which you can learn more about [here](../../actions/index.md).
Like a [row action](./row_actions.md#authorization)'s, a header action's button is hidden when its `Can` refuses the request.

## Creating Records
Header actions can open a [modal form](./row_actions.md#modal-forms) too. There's no row in a header action's route, so a form
with a driver starts out empty and `ctx.Save()` creates a new record. Saving closes the modal and refreshes the table.

<<< @/sandbox/tableactions/header_actions.go#create{go}

<IridiumDemo id="header-actions-create" :min-height="480" />

## Shortcuts
Header actions are a natural fit for keyboard shortcuts. Press `Shift+R` in the example below to refresh the table:

<<< @/sandbox/tableactions/header_actions.go#shortcut{go}

<IridiumDemo id="header-actions-shortcut" />

## Client Side
A header action without a callback is just a button, and can drive the table from the browser through its
[Alpine data component](../alpine.md). Here we set the table's search:

<<< @/sandbox/tableactions/header_actions.go#client{go}

<IridiumDemo id="header-actions-client" />

## Table Context
The `ctx` of a header action is a `*ctxTable.Table[T]`. Use it for the request (`ctx.Request`, `ctx.User()`, ...), to redirect, to
send notifications, or to refresh the table with `ctx.RefreshTable()`.

:::warning No table state
Unlike row and bulk actions, a header action's button doesn't send the table's current state along. `ctx.TableRequest`
is empty (no search, filters or sort, page `1`) and `ctx.TableFEID` is unset, whatever your users have done to the table.
If your action needs that state, read it on the client (see [Client Side](#client-side)) or use a [bulk action](./bulk_actions.md) instead.
:::
