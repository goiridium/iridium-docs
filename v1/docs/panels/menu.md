# User Menu
Your panel can show a menu for the current user: a button with their name (and avatar) at the bottom of the sidebar, or at the right of the top bar with [top navigation](index.md#navigation-style). Clicking it opens a list of actions.

Panels don't have one by default. Give yours a menu with `UserMenu`, built from `panel.NewUserMenu()` and actions from `panel.NewMenuAction(name)`:

<<< @/sandbox/panels/menu.go#basic{go}

<IridiumDemo id="p/menu-basic" :min-height="520" />

*Open the menu at the bottom of the sidebar.*

## The button
* `Label` is the name on the button (it defaults to "User"), and `Description` the smaller line under it.
* `Avatar(path)` shows an image. Without one, the button shows the first letter of the label in a circle. `NoAvatar()` leaves the image out even when a path is set.
* `Title` adds a heading at the top of the opened menu.

`Label`, `Description`, `Avatar` and `Title` each have a `...Fn` version that's resolved on every request. Its context, `*ctxpanel.PanelMenu`, carries the request, so you can show the signed in user:

<<< @/sandbox/panels/menu.go#user{go}

*This one needs a [signed in user](../authentication/index.md), so it can't run in the docs.*

Check the `ok` that `ctx.User()` (or `ctx.UserAs`) returns: on a panel page marked `SkipAuth()`, or a panel with no authentication, nobody may be signed in, and using the missing user panics. To build the menu in a function of its own, its return type is `*menu.MenuResolvable[*ctxpanel.PanelMenu, any]`, from `github.com/goiridium/iridium/core/layout/menu`.

## Menu actions
Menu actions are regular Iridium [actions](../actions/index.md): they take a `Label`, an `Icon`, a `Shortcut`, styles (`Destructive()`, ...), `RequiresConfirmation()`, `Hidden()`/`Disabled()` (and their `Fn` versions), `Authorize` and even a `ModalForm`.

An action's `Shortcut` works anywhere in the panel, whether the menu is open or shut.

Their `Callback` receives a `*ctxpanel.PanelMenu`. From there you can:
* send the user somewhere: `ctx.Redirect("/profile")` (relative to the panel), or `ctx.HardRedirect(...)` for a full page load.
* send a [notification](../notifications/index.md): `notification.New("...").Send(ctx)`.
* sign them out: `ctx.LogoutUser()` clears their session and sends them to the panel's login page, as in the example above.

`Actions` replaces the menu's actions each time it's called.

Your users can open the menu and move through it [from the keyboard](../tables/actions/grouped_row_actions.md#keyboard), like the menu of a table's row.

## Groups
Give actions a `GroupName` to split the menu into sections, with a separator between them. `ShowGroupNames()` also prints each group's name above it:

<<< @/sandbox/panels/menu.go#groups{go}

<IridiumDemo id="p/menu-groups" :min-height="520" />

Groups are shown in the order their first action appears. Actions without a group form their own section.

## Submenus
An action can open a submenu instead of running anything. `Submenu(items...)` makes it the trigger:

```go
panel.NewMenuAction("language").Label("Language").Icon(icons.Languages).Submenu(
    panel.NewMenuAction("en").Label("English").Callback(setLanguage("en")),
    panel.NewMenuAction("fr").Label("Français").Callback(setLanguage("fr")),
)
```

The items are ordinary menu actions, and an item can have a submenu of its own. A trigger's `Shortcut` opens its submenu. The trigger can't have a `Callback`, `URL` or `ModalForm`, and its `Authorize`, `Hidden` and `Disabled` cover every item beneath it. See [submenus](../tables/actions/grouped_row_actions.md#submenus) on the row menu, which works the same way.

## Position
The menu opens below its button by default, and flips when there isn't room (like at the bottom of the sidebar). `Position` picks another side, using the `menu.MenuOffset...` constants from `github.com/goiridium/iridium/core/layout/menu` (`MenuOffsetBottom`, `MenuOffsetBottomEnd`, `MenuOffsetTopStart`, `MenuOffsetRight`, ...), and `OffsetPx` sets the gap between the button and the menu:

<<< @/sandbox/panels/menu.go#top{go}

<IridiumDemo id="p/menu-top" :min-height="520" />
