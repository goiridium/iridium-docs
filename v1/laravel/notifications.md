# Notifications and queues

## The inbox
`Notifications()` gives the panels Iridium's [notification inbox](../docs/notifications/index.md), kept in the `iridium_notifications` table, which the plugin's migration creates when you run `laravel migrate`:

```go
var admin = iridiumlaravel.New(panels.NewAdminApp).
	SignInWithLaravel[models.User]().
	RelayDatabase().
	Notifications()
```

It also registers the `iridium` channel with Laravel's notifications, so Laravel code reaches a user's inbox and the pages they have open with a `Message`:

```go
func (n PostsPublished) Messages(ctx context.Context, u *models.User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{iridiumlaravel.Message{
		Title: lang.Get(ctx, "Your posts are live"),
		Type:  "success",
		Inbox: true,
		Toast: true,
	}}}, nil
}
```

`lang.Get` is Laravel's. It translates the title into the language of the user who gets it, if your user model has [`PreferredLocale()`](https://laravel.com/go/docs/localization#user-preferred-locales).

| Field | |
|---|---|
| `Title` | Required |
| `Description` | Optional |
| `Type` | `info` (the default), `success`, `warning` or `danger` |
| `Inbox` | Keep it in the user's inbox |
| `Toast` | Show it on the pages the user has open. From another process, such as a queue worker, this needs [`RelayDatabase`](./live-updates.md#across-processes) |

A message must set `Inbox`, `Toast` or both. Laravel checks this before it sends or queues one.

Iridium code persists one with `Notification.Persist(ctx, users...)`.

## Queued work
Work a panel queues can tell its user how it ended. `DispatchBatch` dispatches jobs as a Laravel batch:

```go
BulkAction("Publish").
	Authorize(iridiumlaravel.Bulk(policies.UpdatePost)).
	Callback(func(ctx *ctxtable.TableBulkAction[models.Post]) error {
		var publish []any
		for _, post := range ctx.Models {
			if !post.Published {
				publish = append(publish, jobs.PublishPost{PostID: post.ID})
			}
		}
		me, _ := ctx.User()
		_, err := iridiumlaravel.DispatchBatch(ctx.GetRequest().Context(), "Publish posts", publish, iridiumlaravel.Done{
			UserID: me.GetID(),
			Title:  fmt.Sprintf("Published %d posts", len(publish)),
		})
		if err != nil {
			return err
		}
		notification.New("Publishing posts").Info().Send(ctx)
		return nil
	})
```

The job is an ordinary Laravel job:

```go
type PublishPost struct {
	PostID int64 `json:"post_id"`
}

func (j PublishPost) Handle(ctx context.Context) error {
	post, err := model.Find[models.Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &post, db.Values{"published": true})
}
```

`Done` says who to tell, and what:

| Field | |
|---|---|
| `UserID` | The panel user to tell, such as the one who started the work. Empty tells nobody |
| `Title` | What they're told when it succeeds |
| `Failed` | What they're told when it fails. The default names the batch. Laravel reports the error itself |
| `Refresh` | FEIDs to refresh when it ends, either way |

`StartWorkflow(ctx, wf, done)` does the same for a Laravel workflow. Admins can follow, retry and cancel its run on the [workflow runs page](./queues.md#workflow-runs).

When a job of the batch fails, Laravel cancels the rest, and the [failed jobs page](./queues.md#failed-jobs) shows its error. That job can't be retried on its own: run the bulk action again.

To refresh a table as each job lands rather than at the end, add `Progress` as job middleware:

```go
func (PublishPost) Middleware() []queue.Middleware {
	return []queue.Middleware{iridiumlaravel.Progress("posts")}
}
```

With a [`Live`](./live-updates.md) listener on the model, the table already refreshes on each save.
