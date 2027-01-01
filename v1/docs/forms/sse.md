# Live Refresh via SSE
Forms can be refreshed via a specific SSE (server-sent events) event, meaning the server can tell an open form to fetch a fresh version of itself.

Generally, you should allow users to control their forms dynamically through [reactivity](./reactivity.md) initiated by themselves,
but there are cases where your form needs to act more like a live data display than a traditional CRUD form.

For example, imagine the following scenario:
1. You want to allow users to generate a weekly report and see any updates as the process runs live.
2. So you make a page where users can configure their report.
3. After the user specifies their report and hits `submit`, the report starts running in the background.
4. The form has a text-area that shows logs as the report runs.
5. You want those logs to update live as the report runs instead of requiring the user to refresh the page.

SSE for Iridium's forms allows you to achieve this live, instantly updating, data view.

:::info SSE is on by default
Every panel serves an SSE stream, and Iridium's pages connect to it (it's also how [notifications](../notifications/index.md) reach the browser).
You don't need to turn anything on. `panel.SSE(middleware...)` only adds middleware to that stream.
:::

## Example
First, give your form a fixed front-end id with `ID` so the server can address it. Then render whatever should change from a callback that runs on
every render, here the log text-area's `FormatStateUsing`:

<<< @/sandbox/forms/report/sse.go#form{go}

Your background job then calls `UpdateByFEID` whenever there's something new to show:

<<< @/sandbox/forms/report/sse.go#job{go}

The job takes the app's broker from the request that started it (`sse.From`, from `github.com/goiridium/iridium/network/sse`). Code that doesn't start from a request uses the app's own, `app.Broker()`.

The job holds on to the form's context, so when it's done it can still tell the user with a [notification](../notifications/index.md):
`Send(ctx)` works after the request that started the job has ended.

<IridiumDemo id="sse-live-log" :min-height="320" />

*Give the report a name and hit "Run report".*

## What a refresh does
When a form receives its refresh event, it posts its current values back to the server and swaps in the freshly rendered form:
* The user's unsaved input is **kept**. A refresh never resets what they've typed.
* Your callbacks (`FormatStateUsing`, `HiddenFn`, `OptionsFn`, `LabelFn`, `DisabledFn`, ...) run again, so anything they compute is brought up to date.
* A form editing a record loads it again (through its driver, or [FillModel](./index.md#fillmodel)), so callbacks reading `ctx.Record()` see the latest data.
* Otherwise none of the form's [lifecycle hooks](./index.md#form-lifecycle-hooks) run: it's not a fill, and not a submit.

So to show new data, compute it in a callback rather than relying on a field's starting value.

Several refreshes sent to the same form in a burst reach each browser once. A browser tab that's hidden closes its stream, and when it's shown
again (or comes back online) it reconnects and refreshes the forms and tables on its page, since the events it missed are gone. One sent while
a page is still opening reaches its forms and tables once the page has loaded.

## Addressing forms
### ID
`ID("weekly-report")` sets the form's front-end id. Without one, every form gets a random id, which is fine until you want to reach it from the server.
The id is also the form's DOM id, so it must be unique on the page.

### IDPrefix
When the same form can be on screen several times (or you want to refresh a group of forms at once), give it a prefix instead. Each copy gets the prefix
plus a short random suffix:

<<< @/sandbox/forms/report/sse.go#prefix{go}

and refresh them all with `UpdateByFEIDPrefix`:

<<< @/sandbox/forms/report/sse.go#update-prefix{go}

`IDFn` computes the id per request instead, for one definition rendered as several independently-scoped forms.

### Panels
Your app's broker (`app.Broker()`) is shared by every panel of your app, and `UpdateByFEID` broadcasts to all of them.
Send through a panel's view of the broker to only reach that panel:

<<< @/sandbox/forms/report/sse.go#for-panel{go}

:::warning Broadcasts
`UpdateByFEID` and friends broadcast to every connection that passed your panel's auth (of one panel, with `ForPanel`), not only the user who started the job.
The refresh itself is an ordinary request from each browser, so users only ever see what their own requests are allowed to render.
:::

## Record change warnings
SSE can also warn users that the record they're editing changed underneath them.

Every form that is editing a record listens for record events addressed to its FEID. Send one from anywhere, e.g. a background job that just rewrote the record:

<<< @/sandbox/forms/report/sse.go#record-changed{go}

Editors of report `42` in an open `report-edit` form are warned with your title and message (both optional). The broker also has:
* `RecordDeleted(feID, recordID, ...)` for a record that's gone. Editors have to leave the form: a modal closes, and a page goes to your panel's root. `RecordAdvisory.Url` sends both elsewhere.
* `RecordInvalid(feID, recordID, ...)` for a record that can no longer be edited. Editors have to dismiss the form, and `RecordAdvisory.Url` can send them elsewhere.
* `MassRecordsChanged` / `MassRecordsDeleted` / `MassRecordsInvalid` for every record the form might be editing.
* `...ByFEIDPrefix` variants of all of the above.

<<< @/sandbox/forms/report/sse.go#record-deleted{go}

To have forms warn each other, add `WarnOnRecordChange`: when one user saves the record, everyone else editing it in that form is warned, including someone whose own save is on its way at that moment.
It needs a fixed `ID` or `IDPrefix`.

<<< @/sandbox/forms/report/sse.go#warn{go}

:::tip Advisory only
Record change warnings are not a lock. A browser that misses the event (e.g. it was offline, or the tab was hidden) is never warned, though its
form is refreshed when it reconnects.
:::

## Stream limits
Each open tab holds one SSE stream. To keep them from piling up, Iridium caps them. Set the limits on your config's `Streams` (a `config.Streams`):

```go
cfg.Streams = config.Streams{
    PerClient: 64, // users here keep many tabs open
}
```

* `Max` (`10000`): streams open at once, across every panel of the app.
* `PerClient` (`32`): streams open at once for one signed-in user, or one anonymous browser. Raise it if your users keep more tabs open than that.
* `AnonymousLifetime` (30 minutes): a stream without a signed-in user ends after this long, and its page opens a new one.
* `Recheck` (one minute): how often each open stream is authorized again (below).

A stream past either cap is refused with a `503`. A setting left at `0` takes its default, and a negative limit or lifetime turns it off. Every minute (`Recheck`), each open stream runs your panel's
middleware again, so a user whose session expired or who lost access stops receiving events and their page reconnects (to the login page, for an expired session).
Middleware with side effects, like counting visits, runs for these checks too.

Signing out in one tab ends the streams of the browser's other tabs as well, a second after its next request (as a rule, the one for the login page). They reconnect as signed out, or as whoever signs in next.
A copy of the session cookie in another browser keeps its own stream, until the session it opened with ends.
