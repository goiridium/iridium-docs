# Live updates
Iridium can refresh a [live table](../docs/tables/live.md) or warn a form's editor when its record changes. The plugin drives both from Laravel's model events, so a write anywhere refreshes the panels: a Laravel handler, a queued job, a command or the panel itself.

```go
// listeners/listeners.go
var All = slices.Concat(
	[]laravel.Listener{laravel.Listen(HandleExample)},
	// Refresh Table(d).ID("posts").Live() whenever a post is saved or deleted.
	iridiumlaravel.Live[models.Post]("posts"),
	// Warn forms editing a post (Form(d).ID("post").WarnOnRecordChange()) that it changed.
	iridiumlaravel.Track[models.Post]("post", func(p models.Post) string {
		return strconv.FormatInt(p.ID, 10)
	}),
)
```

The table and form carry the IDs the listeners name:

```go
Table(d).ID("posts").Live()
Form(d).ID("post").WarnOnRecordChange()
```

| Function | Does |
|---|---|
| `Live[T](feids...)` | Refreshes these components whenever a `T` is created, updated or deleted |
| `Track[T](feid, key)` | Tells forms editing that record that it changed. `key` gives the record's ID |
| `Refresh(ctx, feids...)` | Refreshes components yourself, once `ctx`'s transaction commits (or now, outside one) |
| `Refresher` | An interface for your own events: `IridiumRefresh() []string` returns the FEIDs to refresh |

Use `Refresh` after writes that fire no model events, such as bulk queries:

```go
_, err := model.Query[models.Post]().WhereEq("published", false).Update(ctx, db.Values{"published": true})
if err != nil {
	return err
}
return iridiumlaravel.Refresh(ctx, "posts")
```

The [failed jobs page](./queues.md#refresh-as-jobs-fail) has a listener of its own.

## Across processes
Iridium's broker reaches only the browsers connected to its own process. A post a queue worker publishes would refresh nobody's table. `RelayDatabase()` carries updates, toasts and notifications between processes through a table in the app's database, which the plugin's migration creates:

```go
var admin = iridiumlaravel.New(panels.NewAdminApp).
	SignInWithLaravel[models.User]().
	RelayDatabase()
```

With the relay:
* every process writes what it sends to the table within a quarter of a second;
* every server reads the others' rows about once a second and hands them to its browsers;
* rows are deleted after a minute, so what a toast or notification says sits in the table that long;
* a server that couldn't read the table for longer has its browsers reload what they show;
* on MySQL and MariaDB, a message over 64 KB is dropped and reported, and the other servers' browsers reload what they show. A toast takes about 1 KB.

A one-off command runs no ticks. The plugin's own updates (`Live`, `Track`, `Refresh`) are written at once there. If a command sends to Iridium's broker directly, call `Refresh(ctx)` with no FEIDs at its end.

Each browser tab showing a panel holds a connection open, which counts against Laravel's `SERVER_MAX_CONNECTIONS` and Iridium's [`Streams.Max`](../docs/forms/sse.md#stream-limits).

The relay is the database only for now. A Redis relay can follow when an app needs lower latency.
