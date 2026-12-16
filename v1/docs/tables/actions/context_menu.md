# Table Context Menu
You can give your users a menu of actions they open by right-clicking a table row.

The context menu *is* the grouped row actions menu: define your [grouped row actions](./grouped_row_actions.md), then call `RightClickContextMenu()` on the table.
Right-clicking a row opens that row's menu at the cursor, in place of the browser's own context menu.

<<< @/sandbox/tableactions/context_menu.go#context-menu{go}

<IridiumDemo id="context-menu-intro" :min-height="300" />

*Right-click any row.*

Everything from the [grouped row actions](./grouped_row_actions.md) page applies: groups, titles, [submenus](./grouped_row_actions.md#submenus), confirmation, modal forms, and per-row hidden or disabled actions.
The `⋮` trigger stays in each row too, so the actions remain reachable for users who don't think to right-click.

A few things to keep in mind:
* A menu taller than the window scrolls, so every action can be reached.
* `RightClickContextMenu()` does nothing without `GroupedActions(...)` on the table.
* It's opt-in, and takes an optional `bool` (`RightClickContextMenu(false)` turns it back off). `RightClickContextMenuFn` decides per request.
