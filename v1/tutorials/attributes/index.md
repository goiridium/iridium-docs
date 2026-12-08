# Modals
Iridium opens a few modals for you: [modal forms](../../docs/actions/index.md#modal-forms) and [confirmations](../../docs/actions/index.md#requires-confirmation).
Sooner or later you'll want one of your own, showing *your* HTML. You don't need a new API for that: Iridium's modal is an Alpine component listening for a browser event,
and [attributes](../../docs/advanced/attributes.md) let any button send that event.

In this tutorial we'll give a table of books three modals, from the built-in ones to our own:

1. An **Edit** button that opens a form in a modal.
2. A **Lend** button that asks for confirmation first.
3. A **Preview** button that opens our own HTML in Iridium's modal, then the same modal opened by the server.

:::info Before you begin
You'll want a panel with a table page. If you don't have one yet, follow [first steps](../../docs/getting-started/first_steps/manual.md).
Our model is a `Book` with an `ID`, `Title`, `Author`, `Year` and `InStock`, and `getDriver()` returns a [slice driver](../../docs/drivers/data/slice.md) over a few of them.
:::

## The table
Here's where we start, a plain table of books:

<<< @/sandbox/misc/modals.go#table{go}

<IridiumDemo id="modals-table" :min-height="300" />

## 1. A modal form
The quickest modal is a form. Pass one to a row action's `ModalForm` and clicking the action opens it in a modal. Because the form has a driver, it loads the clicked row,
so it edits that book:

<<< @/sandbox/misc/modals.go#edit{go}

Add it to the table with `shelfTable().RowActions(editAction())`:

<IridiumDemo id="modals-edit" :min-height="420" />

Saving closes the modal and refreshes the table for you. See [row actions](../../docs/tables/actions/row_actions.md#modal-forms) for the rest of what modal forms can do.

## 2. A confirmation
Some actions shouldn't happen on a stray click. `RequiresConfirmation` puts a modal in front of the action's callback, and `ConfirmationTitleFn` lets it name the book:

<<< @/sandbox/misc/modals.go#confirm{go}

We pass `lend` in as the callback so we can swap it out in step 3. `shelfTable().RowActions(lendAction(lend))`:

<IridiumDemo id="modals-confirm" :min-height="320" />

Lent books lose their button, thanks to `HiddenFn`.

## 3. Your own modal
Now for a modal Iridium doesn't have: a preview card for a book. Every panel page has one global modal, and it listens for two browser events:

* `open-modal` opens it and loads a URL into it (with `htmx`). Pass the URL as `url`, and optionally a `size`: `sm`, `md`, `lg`, `xl` or `full`.
* `close-modal` closes it.

So we need two things: a URL that answers with our card, and a button that sends `open-modal`.

### The content
The card is a [templ](https://templ.guide) component. It reuses the modal's header classes so it matches Iridium's own modals, and its Close button sends `close-modal`
with Alpine's `$dispatch`:

<<< @/sandbox/misc/modals.templ#preview-templ{templ}

### The route
Pages can serve routes of their own with [`CustomRoutes`](../../docs/pages/custom.md). They sit beneath the page's route, behind its middleware and `CanAccess` checks, so they're as protected as the page itself:

<<< @/sandbox/misc/modals.go#preview-page{go}

The route looks the book up through the driver, and answers 404 for one that doesn't exist. Never trust the ID in the URL to be one your user may see: if your
users can only see some books, check that here too.

### The button
Finally, the button. A row action without a `Callback` (or `ModalForm`) never talks to the server: it's just a button carrying your attributes. `AttributesFn` builds them
for each row, so every button gets its own book's URL:

<<< @/sandbox/misc/modals.go#preview-action{go}

Register the page on your panel with `NewShelfPage(previewAction())`, and click a *Preview*:

<IridiumDemo id="p/modals-preview/shelf" :min-height="420" />

:::warning CSP mode
`$dispatch(...)` in an attribute is an inline Alpine expression. Under [CSP mode](../../docs/security.md#csp-mode) Alpine only runs simple expressions, so check yours still work there, or move the logic into an `Alpine.data` component.
:::

### Opening it from the server
The modal doesn't care who sends `open-modal`. A callback can send it too, as an `HX-Trigger` event on its response: htmx fires it in the browser, and the modal opens.
Let's show the book's card once it's been lent:

<<< @/sandbox/misc/modals.go#server-open{go}

Use it as the Lend action's callback, `lendAction(lendAndShow)`.

## All together
Here's the shelf with all three:

<<< @/sandbox/misc/modals.go#full{go}

<IridiumDemo id="p/modals-shelf/shelf" :min-height="420" />

*Lend a book: confirm, and its card pops up, out on loan.*

## Where to next
* The same `open-modal` event works from any [attribute](../../docs/advanced/attributes.md): a [header action](../../docs/actions/index.md#attributes-client-side), an icon on a form field, or your own templ components.
* `CustomRoutes` can also answer `POST`s, so the content of your modal can be a small htmx form of its own. For anything bigger, a [modal form](../../docs/actions/index.md#modal-forms) gives you validation and saving built in.
