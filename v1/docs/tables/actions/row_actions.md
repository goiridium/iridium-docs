# Row Actions
Row actions are buttons that sit at the end of every row of your table. When clicked, they run a callback on the server with that row's record.

You can define row actions on your table like so:

<<< @/sandbox/tableactions/row_actions.go#intro{go}

<IridiumDemo id="row-actions-intro" />

*Click **Approve** on a pending or archived invoice.*

Row actions are regular Iridium actions, so they support all the [common action methods](../../actions/index.md) (labels, icons, styles, confirmation, shortcuts, ...).
The rest of this page covers what's specific to tables.

## Callback
The callback receives a `*ctxtable.TableRowAction[T]` context. The most useful fields on it are:

* `Model`: a pointer to the row's record, loaded through your table's driver before your callback runs. If someone has deleted it in the meantime, your callback isn't called: the user is told "This record no longer exists. It may have been deleted.", and the table refreshes, so the row goes.
* `TableRequest`: the table's state when the button was clicked (search, filters, sort, page, ...).
* `Request` / `Writer`: the underlying `*http.Request` and `http.ResponseWriter`.
* `RowIndex`: the row's position among the rows on screen, starting at `0`.

Changing `ctx.Model` doesn't save anything by itself. Save it through your driver (or your database), then call `ctx.RefreshTable()` so the table re-renders with the new data.

:::info Row index
In a `Callback`, `RowIndex` is the index the browser posted along with the click, so treat it as a hint about where the row sits on screen (it's `0` if it's missing or malformed).
Identify the record with `ctx.Model`, never with the index.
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

### A form for another model
A row's form loads the record with the row's ID. That's what you want to edit the row, but not to add something to it, like a comment to a post: the post's ID
is some other comment's ID too. Give such a form `Operation("create")`. It always saves a new record, and gets the row's ID from the route:

```go
tableactions.NewRowAction[Post]("comment").Label("Add comment").
	ModalTitle("Add comment").
	ModalForm(form.New[Comment](commentDriver).
		Operation("create").
		FillModel(func(ctx *ctxform.FormSubmit[Comment]) (*Comment, error) {
			return &Comment{PostID: ctx.Param("id")}, nil // the row's ID
		}).
		Schema(fields.NewInput[Comment]("Text").Required()).
		Action(func(ctx *ctxform.FormSubmit[Comment]) error {
			_, err := ctx.Save()
			return err
		}))
```

If the form is over another struct of the *same* record (a smaller one, say), use `Operation("edit")`. Iridium can't tell the two apart, so a form for another
model that sets neither stops your app as it starts.

:::warning Newer than v0.4.0-alpha.2
Up to v0.4.0-alpha.2, this form saves over the comment with the post's ID, even with `Operation("create")`. See [Unreleased](../../getting-started/versions.md#unreleased).
:::

### A form without a driver
To ask for something that isn't a record, like the reason for a rejection, give the form no driver (`form.New[Reason](nil)`) and an `Action` of its own. It has no
record to load, and `ctx.Param("id")` is the row's ID. Up to v0.4.0-alpha.2, such a form needs a [FillModel](../../forms/index.md#fillmodel) that returns an empty struct.

## Links
To send your users somewhere, give the action a `URL` (or `URLFn`, which receives the row) instead of a callback. The action renders as an
`<a href>` and goes straight there, without a round trip to your server, and `OpenInNewTab()` opens it in a new tab:

<<< @/sandbox/tableactions/row_actions.go#link{go}

<IridiumDemo id="row-actions-link" />

* The URL is used as is. To link to a page of your panel, start from the panel's path (`ctx.PanelPath() + "/invoices"`) or use a page's `URL` method.
* A `javascript:` URL is refused, and a disabled link has no address.
* `Hidden`, `HiddenFn` and `Authorize` hide a link like they hide a button.
* `Link()` on its own only styles the button like a link: it still runs its callback.

To decide where to go on the server instead, redirect from the callback with `ctx.Redirect("/invoices")`, which takes a path relative to your panel (or `ctx.HardRedirectRaw(url)` for another site).

:::tip Client side actions
An action without a `Callback` (or `ModalForm`) never talks to the server: it's just a button carrying your [attributes](../../actions/index.md#attributes-client-side).
:::

## Hidden & Disabled
`HiddenFn` and `DisabledFn` are resolved for every row, with that row's `Model` on the context. A hidden action is left out of the row, a disabled one is rendered greyed out.

<<< @/sandbox/tableactions/row_actions.go#visibility{go}

<IridiumDemo id="row-actions-visibility" />

Both are checked again on the server when the action runs: a request for a hidden or disabled action gets a 403, so a hand-crafted request can't run it either.

### Authorization
To guard who can run an action, use `Authorize`. It runs on every request to the action (its callback and its modal form) and refuses the request when its `auth.Response` denies (a 403 for `auth.AllowIf(false)`):

<<< @/sandbox/tableactions/row_actions.go#can{go}

`Authorize` also hides the button: it's checked with each row's context as the table renders, and a row whose check denies doesn't show the
action at all. That means it runs on every render, for every row, so keep it quick. A check that panics while the button renders (one that needs
something only the action's own request has) hides the button too, and logs the panic. One that returns an error fails the table's request instead,
as any callback's error does.

## Styling
Every visual method has a `*Fn` variant that receives the row, so labels, icons and styles can follow your data. Clearing the label
(`Label("")`) gives you an icon-only button; add a `Tooltip` so users still know what it does.

<<< @/sandbox/tableactions/row_actions.go#style{go}

<IridiumDemo id="row-actions-style" />

:::info One action, one table
An action's route is tied to the table it's registered with. Build a new table definition (and new actions) for each page,
from a function that returns them, rather than sharing one definition between pages.
:::
