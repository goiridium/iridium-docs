# Notifications
Notifications are the toasts that pop up in the corner of your users' screen to tell them how something went. You build one
with the `notification` package (`github.com/goiridium/iridium/core/notification`) and send it with `Send(ctx)` from any of your callbacks.

## Sending a notification
`notification.New` takes the toast's title. Pass the context your callback received to `Send`. Here it's a [table header action](../tables/actions/header_actions.md), as in all the examples on this page:

<<< @/sandbox/notifications/notifications.go#intro{go}

<IridiumDemo id="notifications-intro" />

`Send` takes any Iridium context, so you can send a notification from pretty much anywhere you write a callback:

* [action](../actions/index.md#notifications) callbacks, including [table actions](../tables/actions/row_actions.md),
* [form hooks](../forms/index.md#afteraction) and [live field callbacks](../forms/reactivity.md),
* [notification actions](#action-buttons) (a toast's own buttons).

In a plain `http.HandlerFunc` of your panel (say, a custom page's [CustomRoutes](../pages/custom.md#custom-routes)), wrap the request in a
context first, with `ctxbase.NewContext` (from `github.com/goiridium/iridium/core/context/ctxbase`):

<<< @/sandbox/notifications/persisted.go#handler{go}

:::tip Success notifications for forms
Forms can send a notification for you once they've saved. See [success notification](../forms/index.md#success-notification).
:::

## How notifications reach the browser
A toast takes two ways, and a page that gets it both ways shows it once:

* **With the response**, to the page whose request sent it. So a save's toast reaches the page that saved, whatever the state of its stream.
* **Over your panel's [SSE stream](../panels/index.md#sse)** (`<panel path>/ir/sse`), to every open page of the current user. `Send` pushes it down the stream right away, without waiting for your callback to finish. A signed-in user is found by their ID, everyone else by the
anonymous session cookie their browser was given.

So:

* A signed-in user with your app open in two tabs (or two browsers) sees the toast in both.
* Iridium closes the stream while a tab is hidden (and reopens it when it's shown again). A toast that another page or a background job sends to a hidden tab is lost; it's not replayed.
* A toast you send with a redirect that loads the whole page (`ctx.HardRedirect`, or a redirect to another panel) shows on the page it leads to.
* [Standalone pages](../pages/index.md#standalone-pages) of a panel open the stream too, unless a custom `ViewFn` leaves out `root.StandaloneShell`. Pages outside every panel have no stream, so they only show the toasts of their own requests.
* A response only carries toasts when htmx made the request (an action, a form, a live field, ...) and it's HTML or empty. For a request of your own, like a `fetch`, the toast takes the stream alone.

`Send(ctx)` also works after your callback has returned, from work it started in a goroutine, say. The toast then takes the stream, to the user who made the request
(signed in or not), on the pages they have open when it's sent:

<<< @/sandbox/notifications/notifications.go#background{go}

<IridiumDemo id="notifications-background" />

*Click, then wait a few seconds.*

For work your users didn't start (a nightly job, say), use [SendTo](#sending-to-other-users). It needs signed-in users: there's no way to reach an anonymous visitor from work started without their request.

## Type
Notifications come in four types: `Success()`, `Danger()`, `Warning()` and `Info()` (the default). Each comes with its own colour and icon. `Type(notification.Success)` does the same with a value.

<<< @/sandbox/notifications/notifications.go#types{go}

<IridiumDemo id="notifications-types" />

*Hover the stack to fan it out.*

## Description
`Description` adds a line of text under the title. `Title` changes the title you gave `New`.

<<< @/sandbox/notifications/notifications.go#description{go}

<IridiumDemo id="notifications-description" />

## Icon
Each type picks an icon for you; `Icon` swaps it for any icon from `github.com/goiridium/iridium-icons/icon/icons`, whatever the type. `Icon(nil)` leaves it out.

<<< @/sandbox/notifications/notifications.go#icon{go}

<IridiumDemo id="notifications-icon" />

## Position
Toasts show in the top right corner unless you say otherwise. `TopLeft()`, `Top()`, `TopRight()`, `BottomLeft()`, `Bottom()` and `BottomRight()` move one toast (`Top` and `Bottom` are the centre of the edge),
and so does `Position(...)` with one of the `notification` package's positions:

<<< @/sandbox/notifications/notifications.go#positions{go}

<IridiumDemo id="notifications-positions" />

*Each button sends one of the first six.*

Toasts sit at the top right by default, over your pages' header actions. To move every toast that doesn't pick its own position, set [NotificationPosition](../getting-started/global_config.md#notification-position) in your config. It also moves the toasts the browser shows by itself (request errors, a lost connection, ...).

<<< @/sandbox/notifications/notifications.go#config{go}

To let each user pick, have your user model implement `user.NotificationPositionProvider`. Toasts sent to that user without a position of their own show where it says, and so do the browser's own toasts on their pages. An empty position falls back to your config.

```go
func (u *User) GetNotificationPosition() enum.NotificationPosition {
    return enum.NotificationPosition(u.ToastPosition) // e.g. notification.BottomRight
}
```

After a user changes it, call `notification.SyncDefaultPosition(ctx, u)` (with the request's context) to move it on the pages they already have open.

:::info One stack
All toasts share one stack. A toast with a different position moves the toasts already on screen along with it.
:::

## Timeout & Dismissing
A toast goes away after 5 seconds, and hovering the stack pauses that timer. Your users can close one early with its close button, by shift-clicking it, or by swiping it away on a touch screen.

* `Timeout(d)`, a `time.Duration`, changes how long it stays. `0` (or less) keeps it on screen until it's closed, like `Sticky`.
* `Sticky()` keeps it on screen until it's closed.
* `Dismissible(false)` takes the ways to close it away, so it goes when its time is up. A toast that stays until it's closed always keeps its close button, even with `Dismissible(false)`.

<<< @/sandbox/notifications/notifications.go#timeout{go}

<IridiumDemo id="notifications-timeout" />

## Action Buttons
A toast can carry buttons that run code on your server, like an *Undo* after archiving something. Create the action once, when your app starts, with `notification.NewAction`
and `notification.Register`. Its key (lowercase letters, numbers, `-` and `_`) must be unique in your app. Its button takes the usual [action](../actions/index.md) options, like `Label`, `Icon`, the styles and `RequiresConfirmation`, and `Authorize` refuses users who may not run it (with a 403).

<<< @/sandbox/notifications/notifications.go#action-definition{go}

Then attach it to a notification with `Actions(notification.Invoke(action, payload))`:

<<< @/sandbox/notifications/notifications.go#actions{go}

<IridiumDemo id="notifications-actions" />

*Archive, then click Undo on the toast.*

* The payload is stored in the button (signed with your [App Key](../getting-started/global_config.md#app-key)) and decoded into your callback's `ctx.Payload`. Keep it small, like an ID: a payload over 8 KiB leaves the button off the notification (and logs an error).
* The button works for the user (or browser) the toast was sent to, for 24 hours. `Invoke(...).ValidFor(time.Hour)` changes that. Until then it can be clicked more than once, so an action that must not run twice should check what it changes.
* Once your callback returns without an error, the toast is closed.
* The button takes any htmx attribute you add through `Attributes` (like `hx-vals` or `hx-include`), and a `Tooltip`.

## Sending to Other Users
`Send(ctx)` notifies the user making the request. `SendTo(ctx, users...)` notifies signed-in users by account, from anywhere: a background job, a goroutine, or another user's request. Its `ctx` carries your app (its settings and its broker): in a request, the request's context (`r.Context()`, or `ctx.Request.Context()` on a callback context); in a job, `app.Context(ctx)` on the app `iridium.NewApp` returned. If your user type has a `GetLocale()` method, each user gets the toast in their own language.

<<< @/sandbox/notifications/persisted.go#sendto{go}

It reaches the pages those users have open right now. Use the [inbox](#notification-inbox) for anything they shouldn't miss.

## Client Side
Iridium's toasts listen for a `notify` event on `window`, so your own JavaScript can show one without a round trip to the server (Iridium uses it for request errors).
From [Alpine.js](https://alpinejs.dev/), `$dispatch` it from any element: an action's [Attributes](../actions/index.md#attributes-client-side), or the markup of a [custom page](../pages/custom.md).

<<< @/sandbox/notifications/notifications.go#client{go}

<IridiumDemo id="notifications-client" />

From plain JavaScript, it's a `CustomEvent`:

```js
window.dispatchEvent(new CustomEvent('notify', {
    detail: { type: 'warning', message: 'You are offline', description: 'Changes will sync later.' },
}))
```

The event's `detail` takes:

| Field             | Default                     | What it does                                                                                                    |
|-------------------|-----------------------------|-----------------------------------------------------------------------------------------------------------------|
| `message`         |                             | The title.                                                                                                      |
| `description`     |                             | The line under the title.                                                                                       |
| `type`            | `'default'` (no icon)       | `'success'`, `'info'`, `'warning'`, or `'danger'` (or `'error'`).                                               |
| `timeout`         | `5000`                      | Milliseconds before it goes. `0` closes it straight away (unlike the server's `Timeout(0)`, which keeps it on screen). |
| `mustBeDismissed` | `false`                     | Stays until it's closed.                                                                                        |
| `dismissable`     | `true`                      | `false` takes away the close button (and shift-click and swiping).                                              |
| `position`        | the user's or your `NotificationPosition` | `'top-left'`, `'top'`, `'top-right'`, `'bottom-left'`, `'bottom'` or `'bottom-right'`.                          |
| `id`              | a random id                 | Lets you close it later. A toast with the `id` of one on screen takes its place and starts its time again, so a message you repeat shows once. |
| `padHtml`         | `true`                      | `false` removes the padding around the toast's content.                                                         |

The event can't carry HTML. A toast shows HTML only when your server sent it, [over the stream or with a response](#how-notifications-reach-the-browser). An `html` in the `detail` of an event is ignored, also of one that an `HX-Trigger` header sends, and the browser's console says so. To show a toast with markup of your own, send it from Go and [customize the toast](#customizing-the-toast).

To close a toast, dispatch `toast-burn` with its `id`. That's what the *Start upload* and *Finish upload* buttons above do:

<<< @/sandbox/notifications/notifications.go#client-burn{go}

These toasts never reach your server, so don't use them to report something it needs to know about.

## Notification Inbox
Toasts are gone once they're closed. For notifications your users should be able to come back to, Iridium has an inbox: a bell in your panel's top bar (above the user menu in the modern sidebar) with
the number of unread notifications, opening a list of the latest 50. Users can mark them read and clear them, one at a time or all at once. On a phone they can also swipe one right to mark it read or left to clear it.

The inbox is only shown to signed-in users (see [authentication](../authentication/index.md)), since notifications are stored per user ID.

### Setup
Give your app a store with `PersistedNotifications`. `notification.NewPersistedCentre` takes the store and a function that returns a new, empty record. Iridium
comes with two stores: `slicestore` (`github.com/goiridium/iridium/core/notification/slicestore`) keeps them in memory, which is handy for trying it out:

<<< @/sandbox/notifications/persisted.go#persisted-setup{go}

For notifications that survive a restart, use `gormstore` (`github.com/goiridium/iridium/core/notification/gormstore`) and its ready made `DatabaseNotification` model:

```go
store := gormstore.New[*notification.DatabaseNotification](db)
if err := store.AutoMigrate(); err != nil {
    log.Fatal(err)
}
inbox := notification.NewPersistedCentre(store, func() *notification.DatabaseNotification {
    return &notification.DatabaseNotification{}
})
```

Your own model works too: embed `notification.Record` in it for the fields Iridium needs (its `UserID` is text, like your users' IDs). For a store of your own, implement `notification.PersistedStore`: each method takes the `context.Context` of the request or job it runs for first, to run its queries in, and the user's ID as a `string`.

`PersistedNotifications` on the app turns the inbox on for all of your panels. Each app keeps its own inbox, which its requests and `app.Context(ctx)` carry, and `notification.CentreFrom(ctx)` returns it. To turn it on for a single panel, call `PersistedNotifications(inbox)` on that panel instead: that panel's requests carry it, and a job persisting to it passes `notification.NewCentreContext(ctx, inbox)`.

### Sending to the inbox
`Persist(ctx, users...)` stores a notification in the inbox of each user it's given, in the inbox of the app `ctx` belongs to, and runs the store's queries in `ctx`: pass the request's context in a request, and `app.Context(ctx)` in a job. Their bell updates right away. It doesn't show a toast, so call `SendTo` as well if you want both:

<<< @/sandbox/notifications/persisted.go#persist{go}

The inbox keeps the title, description, type and [action buttons](#action-buttons) (not the icon, position or timeout). `Persist` returns `notification.ErrPersistedNotificationsDisabled` if the app has no inbox.

### Actions in the inbox
Action buttons work in the inbox too, for as long as the notification is kept. There, `ctx.Persisted` is `true` and `ctx.NotificationID` is the stored notification.
Clicking one doesn't mark it read; `ctx.CloseNotificationPanel()` closes the inbox once your callback succeeds:

<<< @/sandbox/notifications/persisted.go#persisted-action{go}

## Customizing the toast
A notification is rendered by the `views.Notification` view, which you can [override](../advanced/overriding/component_views.md) to change how every toast looks.

Your view works like any other. Alpine and htmx run in it, and `@click="dismiss"` on a button closes the toast.

* **Escape what your users typed.** The toast shows your view's HTML as it is. templ escapes what you write in `{ }`. In HTML you put together yourself, do it too: `templ.Raw("Saved <b>" + templ.EscapeString(name) + "</b>")`.
* **In [CSP mode](../security.md#csp-mode), give each element with htmx attributes its nonce,** as elsewhere: `{ csp.HTMXNonceAttrs(ctx)... }`, or `hx-nonce={ csp.HTMXNonce(ctx) }` (from `github.com/goiridium/iridium/core/security/csp`). htmx ignores an element without it.
