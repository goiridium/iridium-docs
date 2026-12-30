# Grouped Row Actions
Table row actions can be grouped into a dropdown menu in each table row. Instead of a row of buttons, each row gets a single trigger (a `⋮` button by default) that opens a menu of your actions.

Build the menu with `GroupedActions()` and fill it with `MenuAction`s:

<<< @/sandbox/tableactions/grouped_actions.go#intro{go}

<IridiumDemo id="grouped-row-actions-intro" :min-height="300" />

The examples on this page share a small helper that saves a new status and refreshes the table:

<<< @/sandbox/tableactions/grouped_actions.go#set-status{go}

## Menu Actions
A `MenuAction` gets the same context as a [row action](./row_actions.md#callback) (`*ctxtable.TableRowAction[T]`, with the row's `Model`), and
supports the same methods: `Callback`, `Authorize`, `Label`, `Icon`, `Tooltip`, `Shortcut`, `Hidden`/`Disabled`, `RequiresConfirmation`,
`Attributes`, `ModalForm` and the `Modal*` methods, `URL` and `OpenInNewTab`. Those that describe the item (its label, icon, tooltip, shortcut, style, confirmation, modal text, attributes, URL, and whether it's hidden or disabled) have `*Fn` variants that receive the row.

A menu action's `Shortcut` runs it on the row that has focus, whether the menu is open or shut, as a [row action's](./row_actions.md) does. It asks for the action's confirmation, or opens its modal form, as a click on the item would.

`Destructive()` colours a menu item as a danger, as the *Delete* item below shows. The other styles look like a plain menu item, and a menu item has one size, so `Small()`, `Large()`, ... change nothing in a menu.

## Groups
Give menu actions a `GroupName` to split the menu into sections, and call `ShowGroupNames()` to print each group's name above it.
`MenuTitle` adds a title at the top of the menu.

<<< @/sandbox/tableactions/grouped_actions.go#groups{go}

<IridiumDemo id="grouped-row-actions-groups" :min-height="340" />

Like row actions, `HiddenFn` and `DisabledFn` are resolved per row, and a hidden or disabled menu action refuses its request with a 403.
A menu action whose [Authorize](./row_actions.md#authorization) check refuses the row is left out of that row's menu too, and a row with no menu action left
to show gets no trigger at all.

## Submenus
A menu action can open a submenu instead of running anything. `Submenu(items...)` makes it the trigger, shown with a chevron:

```go
Table(d).
    Columns(/* ... */).
    GroupedActions(
        GroupedActions().
            MenuActions(
                MenuAction("edit").Label("Edit").ModalForm(editForm),
                MenuAction("status").Label("Set status").Icon(icons.Tag).Submenu(
                    MenuAction("draft").Label("Draft").Callback(setDraft),
                    MenuAction("sent").Label("Sent").Callback(setSent),
                    MenuAction("export").GroupName("More").Label("Export").Submenu(
                        MenuAction("pdf").Label("PDF").URLFn(pdfURL).OpenInNewTab(),
                        MenuAction("csv").Label("CSV").Callback(exportCSV),
                    ),
                ),
            ),
    )
```

* The items are ordinary menu actions, with callbacks, links, modal forms, confirmations, groups and the row's record in `ctx.Model`. An item can have a submenu of its own.
* A trigger runs nothing: giving it a `Callback`, `URL` or `ModalForm` panics when your app starts. Its `Shortcut` opens the submenu, and the menu first if it's shut.
* The trigger's `Authorize`, `Hidden` and `Disabled` cover every item beneath it: an item refuses a request its trigger refuses with a 403, and a trigger with no item left to show is left out of the menu.
* Each item's route sits under its trigger's, so two submenus can each have an item named `delete`, but one trigger's items need different names. Calling `Submenu` again replaces the items.
* A mistake in a submenu stops your app at startup, with a panic: two items with the same name, an empty `Submenu()`, or an action listed in its own submenu.

On a wide screen the submenu opens beside the menu, on whichever side has room, when the user points at the trigger, clicks it or presses the right arrow. On a screen narrower than 640px it replaces the menu, with a row to go back. The arrow keys, Home, End and Enter move through it, Escape goes back one level, and running an item closes the whole menu.

## Keyboard
Enter, Space or the down arrow on a row's trigger opens its menu at the first item, and the up arrow at the last. In the menu, the arrow keys, Home and End move from item to item, and Enter runs one.
Escape closes the menu and puts the focus back on its trigger. Tab closes it too, and goes on to what comes after the trigger.

To a screen reader, and to your [browser tests](../../testing.md#in-a-browser), it's a `menu` of `menuitem`s.

## Modal Forms
Menu actions open [modal forms](./row_actions.md#modal-forms) just like row actions do. The form loads the row the menu was opened on:

<<< @/sandbox/tableactions/grouped_actions.go#modal{go}

<IridiumDemo id="grouped-row-actions-modal" :min-height="380" />

## Links
A menu action with a `URL` (or `URLFn`, which receives the row) is a link: clicking it goes to that address, without running a callback.
`OpenInNewTab()` opens it in a new tab. See [row actions](./row_actions.md#links) for the details.

<<< @/sandbox/tableactions/grouped_actions.go#links{go}

<IridiumDemo id="grouped-row-actions-links" :min-height="260" />

## Trigger
The button that opens the menu can be changed with `TriggerLabel`, `TriggerIcon`, `TriggerStyle`, `TriggerSize` and `TriggerDisabled`
(each with a `*Fn` variant that receives the row). `Shortcut` and `HideShortcut` set a keyboard shortcut on the trigger.

<<< @/sandbox/tableactions/grouped_actions.go#trigger{go}

<IridiumDemo id="grouped-row-actions-trigger" :min-height="260" />

*`blockconfig` is `github.com/goiridium/iridium/core/blocks/config`.*

## Position
By default the menu sits at the end of the row, after any [row actions](./row_actions.md). `GroupedActionPosition(tableconfig.GroupedActionsLeft)`
(or the `GroupedActionLeft()` shorthand) moves it to the start of the row, next to the selection checkbox:

<<< @/sandbox/tableactions/grouped_actions.go#left{go}

<IridiumDemo id="grouped-row-actions-left" :min-height="260" />

*The positions live in `github.com/goiridium/iridium/core/table/config`, imported here as `tableconfig`.*

Want the menu on right click as well? See the [context menu](./context_menu.md).
