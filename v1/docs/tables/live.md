# Live
`Live` tables use [server-sent events (SSE)](https://en.wikipedia.org/wiki/Server-sent_events) to update for every user viewing them when your server says their data changed.

For example, your users' tables can update almost immediately when a model changes on the server, without polling.

:::tip
Iridium also supports basic [polling](./index.md#polling) options for a simpler approach.
:::

## Getting Started
*`Live` tables require server-sent events, which every panel serves by default (see [forms SSE](../forms/sse.md)).*

Certain Iridium components have a `FEID`, which stands for *front-end ID*, set with their `ID` builder. This is a globally unique identifier used to distinguish
certain components on the client side.

For tables, a random `FEID` is set for you. It's used to receive SSE requesting the table to update itself, as well as being used as a prefix
for the table's filter/searching fields in the URL (which is what lets several tables share one page).

To refresh a table from your server, give it a fixed front-end id with `ID`, and switch on `Live`:

<<< @/sandbox/tables/live.go#live{go}

`LiveFn` decides when the page renders. A page that's already open keeps its answer until it's loaded again:

<<< @/sandbox/tables/live.go#live-fn{go}

## Triggering an update request
Anywhere in your application you can send an SSE broadcast through your app's broker, telling every client that if
a component with a specific `FEID` is on their page, it needs to trigger its update method. Outside a request, the broker is `app.Broker()`, on the app `iridium.NewApp` returned; in a request, `sse.From(r.Context())` (from `github.com/goiridium/iridium/network/sse`), or `sse.From(ctx.GetRequest().Context())` in a callback.

Here a background job, started with the app, records a sale every couple of seconds, and tells the table each time:

<<< @/sandbox/tables/live.go#job{go}

:::tip
Call `UpdateByFEID` after your change is committed, not before. Otherwise the refresh can read the old data, and the table shows it until the next update.
:::

<IridiumDemo id="live-sales" :min-height="460" />

*Sort by sales and watch the rows move.*

When a live table refreshes:
* Only its rows are fetched again, with the user's current search, filters, sorts and page. The rest of the table (and what the user is typing) is left alone.
* A row the update adds starts out tinted (in your theme's `info` colour, like the live dot) and fades to its own background over a second and a half, so your users can see why the rows below it moved.
  Rows they bring up themselves, by scrolling, sorting, filtering or changing page, aren't tinted, nor are rows whose values changed. There's no tint with [motion turned down](../getting-started/global_config.md#animation-mode).
* Rows that disappeared are dropped from the user's selection. [Select all N](./actions/bulk_actions.md#selecting-every-row) counts the rows that match now, and new ones aren't selected by themselves.
* An infinitely scrolling table re-fetches the pages it has loaded, and keeps the row you're looking at where it is, even while you scroll.
  An update that arrives while you scroll waits until you stop, so the rows you scroll into load first. If it moved rows, the table catches up as those load,
  so none is skipped or shown twice.
* A burst of updates is coalesced: the table refreshes at most every 400ms or so, and never runs two refreshes at once.
* A browser tab that's hidden stops listening, and refreshes the table once it's shown again (or after its connection comes back), since the
  updates it missed are gone.
* An update sent while a page is still opening reaches its table once the page has loaded, and a refresh that fails is tried again.

Tables that aren't `Live` ignore these updates.

### Pausing
A live table shows a small dot in its toolbar (or by its title, or in its footer, when it has nothing else up there). Clicking it pauses live updates for that user (handy while they're reading), and clicking it again resumes them,
catching up on anything they missed. While it's paused, the dot's tooltip and its name for screen readers say when an update is waiting.

The dot flashes each time a refresh arrives. For a table that refreshes every second or so, the flash never stops; `LivePulse(false)` keeps the dot and
its pause button but stops the flash (`LivePulseFn` decides when the page renders):

<<< @/sandbox/tables/live.go#live-pulse{go}

## Addressing tables
### IDPrefix
When the same table can be on screen several times (or you want to refresh a group of tables at once), give it a prefix instead. Each copy gets the prefix
plus a short random suffix:

<<< @/sandbox/tables/live.go#prefix{go}

and refresh them all with `UpdateByFEIDPrefix`:

<<< @/sandbox/tables/live.go#update-prefix{go}

`IDFn` computes the id per request instead, for one definition rendered as several independently-scoped tables.

### Panels
Your app's broker is shared by every panel of your app, and `UpdateByFEID` broadcasts to all of them. Send through a panel's view of the broker to only reach that panel:

<<< @/sandbox/tables/live.go#for-panel{go}

## Security
`UpdateByFEID` and friends broadcast to every connection that passed your panel's auth (of one panel, with `ForPanel`), not only the users allowed to see that table.
The broadcast itself only carries the `FEID`. The refresh it triggers is an ordinary request from each browser, so users only ever see rows their own requests are allowed to render.

Still, every signed-in user receives every `FEID` you broadcast, whether that table is on their page or not. That leaks very little on its own, so long as an `FEID` says nothing sensitive. Keep identifying details out of your `FEID`s: use a constant
like `"sales-feed"` rather than an id built from a customer's name.
