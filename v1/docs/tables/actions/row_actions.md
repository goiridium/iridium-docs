# Row Actions
Row actions are buttons that sit at the end of every row of your table. When clicked, they run a callback on the server with that row's record.

You can define row actions on your table as so:

<<< @/sandbox/tableactions/row_actions.go#intro{go}

<IridiumDemo id="row-actions-intro" />

*Click **Approve** on a pending or archived invoice.*

Row actions are regular Iridium actions, so they support all the [common action methods](../../actions/index.md) (labels, icons, styles, confirmation, shortcuts, ...).
The rest of this page covers what's specific to tables.

## Callback
The callback receives a `*ctxTable.TableRowAction[T]` context. The most useful fields on it are:

* `Model`: a pointer to the row's record, loaded through your table's driver before your callback runs. If the record can't be found (deleted in the meantime, say), the request fails with a 404 and your callback isn't called.
* `TableRequest`: the table's state when the button was clicked (search, filters, sort, page, ...).
* `Request` / `Writer`: the underlying `*http.Request` and `http.ResponseWriter`.

Changing `ctx.Model` doesn't save anything by itself. Save it through your driver (or your database), then call `ctx.RefreshTable()` so the table re-renders with the new data.

:::info Row index
`ctx.RowIndex` is only filled in while the table renders (so it's available in callbacks like `LabelFn` or `HiddenFn`). Inside an action's `Callback` it is always `0`.
:::

## Notifications
Let your users know what happened by sending a [notification](../../notifications/index.md) from your callback:

<<< @/sandbox/tableactions/row_actions.go#notify{go}

<IridiumDemo id="row-actions-notify" />

## Confirmation
Destructive actions should ask before they run. `RequiresConfirmation` opens a modal before the request is sent, and the
`*Fn` variants let you build the message from the row:

<<< @/sandbox/tableactions/row_actions.go#confirm{go}

<IridiumDemo id="row-actions-confirm" :min-height="300" />

*Deleted rows stay deleted until you reload this page.*

## Modal Forms
Pass a form to `ModalForm` and clicking the action opens it in a modal instead of running a callback. Give the form a driver
and it loads the clicked row, so the form edits that record. Saving the form closes the modal and refreshes the table.

<<< @/sandbox/tableactions/row_actions.go#modal{go}

<IridiumDemo id="row-actions-modal" :min-height="420" />

`ModalTitle`, `ModalDescription` and `ModalSubmitLabel` dress up the modal, and `ModalSize` (or `ModalSM`, `ModalMD`, `ModalLG`, `ModalXL`, `ModalFull`) sets its width.
See [forms](../../forms/index.md) for everything a form can do.

## Links
Row actions are always buttons, there's no URL option. To send your users somewhere, either redirect from the callback
with `ctx.HXRedirect("/some/panel/page")` (or `ctx.HardRedirectRaw(url)` for another site), or skip the server
entirely and open the link in the browser with an Alpine `@click` attribute:

<<< @/sandbox/tableactions/row_actions.go#link{go}

<IridiumDemo id="row-actions-link" />

:::tip Client side actions
An action without a `Callback` (or `ModalForm`) never talks to the server: it's just a button carrying your [attributes](../../actions/index.md#attributes-client-side).
:::

## Hidden & Disabled
`HiddenFn` and `DisabledFn` are resolved for every row, with that row's `Model` on the context. A hidden action is left out of the row, a disabled one is rendered greyed out.

<<< @/sandbox/tableactions/row_actions.go#visibility{go}

<IridiumDemo id="row-actions-visibility" />

Both are checked again on the server when the action runs: a request for a hidden or disabled action gets a 403, so a hand-crafted request can't run it either.

### Authorization
To guard who can run an action, use `Can`. It runs on every request to the action (its callback and its modal form) and refuses with a 403 when it returns `false`:

<<< @/sandbox/tableactions/row_actions.go#can{go}

`Can` also hides the button: it's checked with each row's context as the table renders, and a row whose `Can` returns `false` doesn't show the
action at all. That means it runs on every render, for every row, so keep it quick. A `Can` that panics while the button renders (one that needs
something only the action's own request has) hides the button too, and logs the panic.

## Styling
Every visual method has a `*Fn` variant that receives the row, so labels, icons and styles can follow your data. Clearing the label
(`Label("")`) gives you an icon-only button; add a `Tooltip` so users still know what it does.

<<< @/sandbox/tableactions/row_actions.go#style{go}

<IridiumDemo id="row-actions-style" />

:::info One action, one table
An action's route is tied to the table it's registered with. Build a new table definition (and new actions) for each page,
from a function that returns them, rather than sharing one definition between pages.
:::
