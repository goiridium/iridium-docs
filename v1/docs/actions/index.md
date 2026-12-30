# Actions
Iridium actions are points on your application's page(s) where a user can interact with your server (and sometimes the client) to perform certain operations.

The most common forms of actions are buttons that send a request to the server to run a user-defined callback with some
functionality that will, as an example, launch a process, delete a record, log out the current user, etc.

Every action in Iridium is built from the same pieces, so the methods on this page (labels, icons, styles, confirmation, shortcuts, visibility, ...) work wherever you put one.
You'll generally be creating actions in one of these places:

* **Page header actions**: buttons in the header of a page, like a *Generate Report* action on a list page. That's what this page uses for its examples.
* **Table actions**: [row](../tables/actions/row_actions.md), [bulk](../tables/actions/bulk_actions.md), [header](../tables/actions/header_actions.md) and [grouped row](../tables/actions/grouped_row_actions.md) actions, plus the [context menu](../tables/actions/context_menu.md).
* **Panel header actions**: buttons in your panel's top bar (or the modern sidebar's bottom row), on every page (see [below](#panel-header-actions)).
* **User menu actions**: items in the user menu, built with `panel.NewMenuAction` (see [user menu](../panels/menu.md)).
* **Notification actions**: buttons inside a [notification](../notifications/index.md).

## Getting Started
Page header actions are created with the `Action` function your [generated aliases](../getting-started/code_gen.md) give you, and passed to a page's `HeaderActions`:

<<< @/sandbox/actions/index.go#intro{go}

<IridiumDemo id="p/actions-intro/tasks" :min-height="420" />

Table pages (`PanelTablePage`, `ListPage`) and form pages (`PanelFormPage`, `CreatePage`) take `Action`s. Record pages (`EditPage`, `ViewPage`) take [record actions](#record-actions) instead, and custom pages (`PanelCustomPage`) take actions built with `page.NewHeaderAction[any](name)` (from `github.com/goiridium/iridium/core/page`).

A page's `HeaderActions` accept any action, so another kind (a table's `HeaderAction`, say) compiles there too. It can't render with the page's context though:
in development rendering the page panics with an error naming both contexts, and in production the action is left out (and logged).

## Callback
`Callback` is the function that runs on the server when a user clicks your button. Iridium registers a route for it and builds the
context your callback receives. For page header actions that's a `*ctxpanel.PanelPage`, with the request (`ctx.Request`, `ctx.User()`, `ctx.Param(...)`, ...) and the response writer.

Every callback returns an `error`. Returning one stops the action: the error is logged on the server, and the user gets a generic *Something went wrong* error toast. The underlying error is never shown to them.

Calling `Callback` again replaces the function, so you can build a base action and give each copy its own callback.

An action without a callback (or [modal form](#modal-forms)) is just a button, see [client side](#attributes-client-side). An action with a [URL](#links) is a link.

### Notifications
Let your users know what happened by sending a [notification](../notifications/index.md) from your callback:

<<< @/sandbox/actions/index.go#notify{go}

<IridiumDemo id="actions-notify" />

### Redirects & Responses
The context has helpers to tell the browser what to do once your callback is done:

* `ctx.Redirect("/tasks")`: go to a page of your panel (the path is relative to the panel), swapping only the page's content.
* `ctx.RedirectRaw(url)`: the same, with the full path.
* `ctx.HardRedirect("/tasks")` / `ctx.HardRedirectRaw(url)`: a full page load, also for links to other sites.
* `ctx.Reload()`: re-render the current page's content (header actions included). `ctx.HardReload()` reloads the whole page. Both reload the page the action was clicked on.
* `ctx.RefreshWidget("books")`: re-render one of the page's [widgets](../widgets/index.md#refreshing-a-widget), by its name, and leave the rest of the page as it is, a half-filled form included.
* `ctx.Trigger("refresh-table", nil)`: redraw the tables on the page.
* `ctx.RefreshNavigation()`: re-render the sidebar.

<<< @/sandbox/actions/index.go#respond{go}

<IridiumDemo id="actions-respond" />

## Links
Give an action a `URL` and it becomes a link: it renders as an `<a href>` and goes to that address when clicked, instead of running a callback or opening a modal form.
`URLFn` works the address out per request (per row, for a [row action](../tables/actions/row_actions.md#links)), and `OpenInNewTab()` opens it in a new tab.

<<< @/sandbox/actions/index.go#links{go}

<IridiumDemo id="actions-links" />

* The URL is used as given, so start links into your panel with `ctx.PanelPath()`. A page's `URL` method returns its path within the panel, so add that to `ctx.PanelPath()` too. A `javascript:` URL is refused.
* Links take the same styles, sizes, icons and tooltips as buttons.
* `Hidden`, `HiddenFn` and `Authorize` hide a link like a button, and a disabled link has no address.

## Label, Icon & Tooltip
An action's label defaults to its name. `Label` changes it, `Icon` adds a prefix icon, and `Tooltip` shows some help text on hover.
The tooltip closes as the pointer leaves the button, so that it never covers the next one. Keep it to a few words, and put longer help in a [field's tooltip](../forms/components/fields/index.md#tooltip), which stays open, or in the text around the action.

<<< @/sandbox/actions/index.go#label{go}

<IridiumDemo id="actions-label" />

Like everything else on this page, they each have a `*Fn` variant that receives the context, e.g. `LabelFn(func(ctx *ctxpanel.PanelPage) (string, error) { ... })`.

## Style
Actions come in six styles: `Primary` (the default), `Secondary`, `Outline`, `Ghost`, `Link` and `Destructive`. `Link` only makes the button look like a link: it still runs its callback. To go to an address, see [links](#links).

<<< @/sandbox/actions/index.go#styles{go}

<IridiumDemo id="actions-styles" />

You can also pass a `config.ButtonStyle` (from `github.com/goiridium/iridium/core/blocks/config`) to `Style`, or pick one per request with `StyleFn`:

<<< @/sandbox/actions/index.go#stylefn{go}

## Size
Actions come in three sizes: `Small`, `Medium` (the default) and `Large`, or `Size(config.ButtonSize...)` and `SizeFn`.
Clearing the label (`Label("")`) gives you an icon-only button; add a `Tooltip` so your users still know what it does.

<<< @/sandbox/actions/index.go#sizes{go}

<IridiumDemo id="actions-sizes" />

## Shortcut
`Shortcut` binds a keyboard shortcut to your action, so pressing it is the same as clicking the button. Write it as modifiers and a key joined by `+`:
`Ctrl`, `Alt` (or `Option`), `Shift`, `Meta` (or `Win`), and `Cmd` (or `Mod`), which is ⌘ on a Mac and Ctrl everywhere else.

The key is a character (`S`, `1`, `?`), or a key by its [browser name](https://developer.mozilla.org/en-US/docs/Web/API/UI_Events/Keyboard_event_key_values): `Escape`, `Enter`, `Delete`, `ArrowUp`, `F2`, and so on. The usual short names work too: `Esc`, `Return`, `Del`, `Ins`, `Up`, `Down`, `Left`, `Right`, `PgUp` and `PgDn`. `Space` is the space bar and `Plus` is `+`, as in `Ctrl+Space`.

The shortcut is printed on the button, the way a keyboard labels it: `Ctrl+ArrowUp` reads *Ctrl+↑*, or *⌃↑* on a Mac. `HideShortcut` leaves it off while keeping it working.

A press runs one action. When several on the page have the same shortcut, an open menu's item goes first, then the one in the row, table, form or widget that has focus, then the first on the page. In development, the browser's console names a shortcut that more than one button has.

<<< @/sandbox/actions/index.go#shortcut{go}

<IridiumDemo id="actions-shortcut" />

*Click inside the example, then press `Shift+R` or `Shift+P`.*

`ShortcutFn` and `HideShortcutFn` decide per request.

A shortcut without `Ctrl`, `Cmd`, `Alt` or `Meta` doesn't fire while your users are typing in a field. A checkbox, radio, slider, colour or file input only keeps the keys it uses itself (Space, Enter, the arrows, Home, End, Page Up and Page Down), so `Shift+A` still works right after ticking a row. While a modal is open, only the buttons inside it answer.

## Requires Confirmation
`RequiresConfirmation` opens a modal asking your users to confirm before the request is sent. The modal names your action: one labelled *Delete* asks "Delete?", then "Are you sure you want to continue?", over a *Delete* button.
An icon without a label goes by its `aria-label`, or by its tooltip if that's short, up to 40 characters.

`ConfirmationTitle`, `ConfirmationMessage` and `ConfirmationButtonLabel` change each of these, and their `*Fn` variants build them per request:

<<< @/sandbox/actions/index.go#confirm{go}

<IridiumDemo id="actions-confirm" :min-height="300" />

*Deleted tasks stay deleted until you reload this page.*

`RequiresConfirmationFn` decides per request whether to ask at all.

The dialog opens with its confirm button focused, so <kbd>Enter</kbd> confirms and <kbd>Escape</kbd> cancels. The browser's Back button leaves the page and closes the dialog, unanswered.

To word the default title some other way for every action, change `ui.confirm.title_action` in your [catalogue](../customization/translations.md#adding-or-changing-text) (`"%s?"`, where `%s` is the label).

## Modal Forms
Pass a form to `ModalForm` and clicking the action opens it in a modal instead of running a callback. The form's own `Action` runs
when it's submitted. A successful submit closes the modal and redraws the tables on the page.

<<< @/sandbox/actions/index.go#modal{go}

<IridiumDemo id="actions-modal" :min-height="460" />

*Try a title with "Friday" in it.*

`ModalTitle`, `ModalDescription` and `ModalSubmitLabel` (or their `*Fn` variants, per request) dress up the modal, and `ModalSize` (or `ModalSM`, `ModalMD`, `ModalLG`, `ModalXL`, `ModalFull`) sets its width.

* `ctx.Halt("...")` stops the form with a danger notification and keeps the modal open, for problems your users can't fix by editing the form. Use [validation](../forms/validation.md) for the ones they can.
* If the form changes something that isn't in a table (say, on a record page), call `ReloadModalParentAfterSubmit()` on the form to reload the page instead.

See [forms](../forms/index.md) for everything a form can do, and [row actions](../tables/actions/row_actions.md#modal-forms) for modal forms that edit a table's rows.

:::warning On a record page
A header action's form loads the record its route names. If the form is for another model, give it `Operation("create")`, as on a [table's row](../tables/actions/row_actions.md#a-form-for-another-model).
Iridium checks this as your app starts, except for an action that doesn't name its page's model (`NewHeaderAction[any]`).
:::

## Hidden & Disabled
A hidden action is left out of the page, a disabled one is shown greyed out and can't be clicked. Both have a static version
(`Hidden()`, `Disabled()`) and a `*Fn` version that decides per request:

<<< @/sandbox/actions/index.go#visibility{go}

<IridiumDemo id="actions-visibility" />

Both are checked again on the server whenever the action is used: a request for a hidden or disabled action (its callback or its modal form) is refused with a 403.
So a hand-crafted request can't run an action your users can't see or click either.

## Authorization
To guard who can run an action, use `Authorize`. It runs on every request to the action (its callback, and its modal form when it opens and when it's submitted) and refuses the request when it denies: with a 403, or the status and message of its `auth.Response` (see a [page's access](../pages/common_methods.md#access) for the responses).
Where Iridium renders the button, it asks `Authorize` first and leaves the button out if the answer is no.

<<< @/sandbox/actions/index.go#can{go}

Any function of the request works, and `auth.AllowWhen(check)` takes a plain `func(ctx) bool`. Return an error when the check itself fails: the action's route answers with it and runs nothing, and a page showing the button fails rather than show it. Calling `Authorize` again replaces the check. Keep the permission logic in methods on your [user type](../authentication/logins/user_auth.md), so pages and actions share it.

The same goes for `HiddenFn` and `DisabledFn`: one that returns an error refuses the action's routes with that error, and never counts as allowing it.

:::info Bulk actions
A [bulk action](../tables/actions/bulk_actions.md)'s `Authorize` needs the selected rows, so its button is always shown and the route refuses instead.
:::

## Attributes / Client side
You can put [attributes](../advanced/attributes.md) on the action's `<button/>` tag directly using the `Attributes` method, which takes a `templ.Attributes` (or `AttributesFn`, which returns one).

:::tip Client Side
An action without a `Callback` (or `ModalForm`) never talks to the server: it's just a button carrying your attributes.
Use [Alpine.js](https://alpinejs.dev/) attributes to interact with other components on the page ([example](../tables/alpine.md)), or fire off your own client side JS.
:::

<<< @/sandbox/actions/index.go#client{go}

<IridiumDemo id="actions-client" />

See [client side notifications](../notifications/index.md#client-side) for everything the `notify` event takes.

A `class` you set joins the button's own classes. Other attributes win if the same name is set twice, even over the ones Iridium uses to run the action (`hx-post`, `hx-swap`, a link's `href` and `target`), so don't replace those by accident. Prefer server side redirects (see [above](#redirects-responses)) over `window.location` if you can.

## Record Actions
Record pages (`EditPage`, `ViewPage`, `PanelFormRecordPage`) show a single record, so their header actions are `RecordAction`s: their callbacks (and `*Fn` methods)
get a `*ctxpanel.PanelPageRecord[T]` with the page's record loaded in `ctx.Model`. The record is loaded through the page's form driver, unless you give
the action a driver of its own: `RecordAction(name, driver)`, `.Driver(d)`, or `.DriverFn(...)` when the driver depends on the request.

<<< @/sandbox/actions/record.go#record{go}

<IridiumDemo id="p/actions-record/2/edit" :min-height="460" />

If the record doesn't exist (anymore), the request fails with a 404, your callback isn't called, and the user is told "This record no longer exists. It may have been deleted."

## Panel Header Actions
Actions passed to your panel's `HeaderActions` sit in the top bar (or, with the modern [sidebar style](../panels/index.md#sidebar-style), the sidebar's bottom row), on every page of the panel. On a phone, those that don't fit are in the bar's [More menu](../panels/index.md#header-actions). They're built with `panel.NewHeaderAction`
(from `github.com/goiridium/iridium/core/panel`) and their callbacks get a `*ctxaction.Action`:

<<< @/sandbox/actions/index.go#panel{go}

<IridiumDemo id="p/actions-topbar/tasks" :min-height="420" />

## Routing
Actions with a callback or modal form are registered on your panel's mux with a route based on where they're defined. A header action called `Generate report`
on the `tasks` page of your `admin` panel answers at `POST /admin/tasks/header-actions/generate-report`. The route comes from the action's name,
so names must be unique among a page's header actions.

Each action's route is wrapped in your panel's middleware, like your pages.

:::info One action, one page
An action's route is tied to the page it's registered with. Build new actions for each page, from a function that returns them, rather than sharing one action
between pages: if you do share one, every page's button posts to the last page's route (Iridium logs a warning when this happens).
:::
