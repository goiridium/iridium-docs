# Header Actions
Header actions are actions that sit in the header of your table, next to the search bar. They act on the table as a whole rather than on a row: think *New invoice*, *Export*, or *Send reminders*.

## Getting Started
A table definition can accept a list of header actions like so:

<<< @/sandbox/tableactions/header_actions.go#intro{go}

<IridiumDemo id="header-actions-intro" />

Pass them all in one call: calling `HeaderActions` again replaces the first set. `RowActions`, `GroupedActions` and `BulkActions` do the same.

## Methods
Header actions support the common action configuration methods (labels, icons, styles, confirmation, shortcuts, attributes, ...), which you can learn more about [here](../../actions/index.md).
As with a [row action](./row_actions.md#authorization), a header action's button is hidden when its `Authorize` check refuses the request.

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
[Alpine data component](../alpine.md). Here a button searches for *Grace*, and clears the search when clicked again:

<<< @/sandbox/tableactions/header_actions.go#client{go}

<IridiumDemo id="header-actions-client" />

## Table State
The `ctx` of a header action is a `*ctxtable.Table[T]`. Use it for the request (`ctx.Request`, `ctx.User()`, ...), to redirect, to
send notifications, or to refresh the table with `ctx.RefreshTable()`.

Like row and bulk actions, a header action's button sends the table's current state along: `ctx.TableRequest` holds the search, filters,
sort and page your user is looking at, and `ctx.TableFEID` the table's front-end id. So an export can honour the user's search and filters:

<<< @/sandbox/tableactions/header_actions.go#state{go}

<IridiumDemo id="header-actions-state" />

*Search for a name or pick a status, then click **Export**.*

`TableRequest` comes from your user's request, like everything else they send: scope the rows they may see in your driver, as you do for the table itself.
