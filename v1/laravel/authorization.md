# Authorization
Gate the panels with the same Laravel abilities your handlers use, such as your policies. Each helper turns an ability into the callback Iridium's `Authorize` takes:

```go
ListPage(...).Authorize(iridiumlaravel.Page(policies.ViewAnyPost()))
EditPage(...).Authorize(iridiumlaravel.Record(policies.UpdatePost))
RowAction("Delete").Authorize(iridiumlaravel.Row(policies.DeletePost))
BulkAction("Publish").Authorize(iridiumlaravel.Bulk(policies.UpdatePost))
```

| Helper | For | The ability |
|---|---|---|
| `Page(ability)` | A page, a resource | One ability, such as `ViewAnyPost()` |
| `Record(ability)` | A record's page or header action | A function of the record, such as `UpdatePost` |
| `Row(ability)` | A row action. Rows it refuses show no button | A function of the row's record |
| `Bulk(ability)` | A bulk action. Every selected row must pass | A function of each record |
| `For[C](ability)` | Any other callback that takes context `C` | One ability |

The policies are plain Laravel abilities:

```go
// UpdatePost lets authors change their own posts.
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		if !post.WrittenBy(user) {
			return auth.Deny("You do not own this post.")
		}
		return nil
	})
}
```

And a resource uses them on each page and action:

```go
func New(d driver.IDriver[models.Post]) *resource.BaseResource[models.Post] {
	return resource.New[models.Post]("Post").
		Authorize(iridiumlaravel.Page(policies.ViewAnyPost())).
		Pages(List(d), View(d), Create(d), Edit(d))
}

func Edit(d driver.IDriver[models.Post]) *pages.PanelFormRecordPage[models.Post] {
	return pages.NewPanelFormRecordPage[models.Post]("Edit", "{id}/edit", RecordForm(d)).
		Authorize(iridiumlaravel.Record(policies.UpdatePost))
}
```

## Denials
Each helper answers with Iridium's `auth.Response`, keeping the denial's message and status:

| Laravel | Response |
|---|---|
| `auth.Deny("...")` | 403, with the message |
| `auth.DenyAsNotFound()` | 404 |
| `auth.DenyWithStatus(...)` | That status |

An ability that fails, returning an error or panicking, is the check's error: Iridium fails the request with it and never allows it.

## Checking inline
`Allows` checks an ability inside a callback and returns `(auth.Response, error)`, the same as the helpers:

```go
res, err := iridiumlaravel.Allows(ctx, policies.CreatePost())
if err != nil {
	return err
}
if !res.Allowed {
	// ...
}
```

## Scoping queries
Authorization decides what a user may do. To limit what they see, scope the driver with the same rule as a query. See [Models](./models.md#scopes).
