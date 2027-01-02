# Models
`laraveldriver` is an Iridium [data driver](../docs/drivers/data/index.md) on Laravel's ORM (`go.laravel.com/model`). Tables and forms on it use the app's own database pool and transactions, and your models' hooks, events and scopes.

```go
import "github.com/goiridium/iridium-laravel/laraveldriver"

posts := laraveldriver.New[models.Post]()
post_resource.New(posts)
```

## Models
A model is a Laravel model: a struct with an `ID` field, whose relationships are `model`-tagged fields. Laravel's `model.Model` embed is optional.

```go
type Post struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

Iridium's names map to Laravel's: the field `CountryCode` is the column `country_code`, and `Author.Name` loads the `author` relationship.

## Which database
Queries run on the database the context carries. On a request that's the app's, which Laravel sets on every request, so you don't configure anything.

For code outside a request, bind the driver with `On(conn)`. It still joins a transaction the context carries.

## Scopes
`WithQuery` takes a Laravel scope. Every read, update and delete stays within it:

```go
laraveldriver.New[models.Post]().WithQuery(models.Published)
```

`WithQueryContext` builds the scope from the request, for example from the signed-in user:

```go
func posts() *laraveldriver.Driver[models.Post] {
	return laraveldriver.New[models.Post]().
		WithQueryContext(func(ctx context.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.Scope(models.VisibleTo(models.CurrentUser(ctx)))
		})
}
```

```go
// VisibleTo is the posts user may see: every post for an admin, and
// otherwise the published posts and the user's own.
func VisibleTo(user *User) func(*model.Builder[Post]) *model.Builder[Post] {
	return func(q *model.Builder[Post]) *model.Builder[Post] {
		if user != nil && user.IsAdmin {
			return q
		}
		return q.WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			q = q.WhereEq("published", true)
			if user != nil {
				q = q.OrWhereEq("user_id", user.ID)
			}
			return q
		})
	}
}
```

An update or delete outside the driver's scopes returns `driver.ErrNotFound`. So does an edit that would move a record out of them.

## Filters, search and sorts
On columns these work like [`gormdriver`](../docs/drivers/data/gorm.md)'s:
* a filter compares a field in its own type;
* search matches the rows where any searched column holds the text, ignoring case, with `%` and `_` taken literally.

A field through a relationship needs a Laravel query of its own. Without one it's an error, as is an unknown name:

```go
laraveldriver.New[models.Post]().
	WithSearch("Author.Name", func(q *model.Builder[models.Post], s driver.Search) *model.Builder[models.Post] {
		return q.HasWhere("author", func(users *model.Builder[models.User]) *model.Builder[models.User] {
			return users.WhereContains("name", s.Value)
		})
	}).
	WithSort("Author.Name", func(q *model.Builder[models.Post], s driver.Sort) *model.Builder[models.Post] {
		name := db.Table("users").Select("name").WhereColumn("users.id", "=", "posts.user_id")
		if s.Direction.Desc() {
			return q.OrderBySubDesc(name)
		}
		return q.OrderBySub(name)
	})
```

`WithFilter` takes a function of the same shape for a filter, with a `driver.Filter`.

## Writes
Writes go through `model.Create`, `model.Update` (only the columns that changed) and `model.Delete`, one transaction per call, so your model hooks and events run. A `Creating` hook can fill in the author from the signed-in user:

```go
func (p *Post) Creating(ctx context.Context) error {
	if p.UserID != nil {
		return nil
	}
	if id := auth.ID(ctx); id != "" {
		author, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return err
		}
		p.UserID = &author
	}
	return nil
}
```

| Option | Does |
|---|---|
| `WithAfterSave(fn)` | Calls `fn` with each record it created, updated or upserted, once the write commits. Laravel's `model.Created` and `model.Updated` events still fire |
| `WithFastDelete()` | Deletes with one statement, without hooks or events |

On Postgres, an upsert that creates a record with its own ID moves the key's sequence past it.

## Relationships
Relationships are saved only when you register them with `Saves`:

```go
laraveldriver.New[models.Post]().Saves[models.Comment]("Comments")
```

An edit that names a relationship you didn't register leaves it alone, with one warning in the log.

The list in a form is the whole list: when a user removes a comment's row, the comment is deleted. So if your form has its own `FillModel`, read the relationships it edits there. When a record was read without a list at all, its rows stay as they are, as long as your model embeds `model.Model`, which remembers what was read.

### Many-to-many
`Saves` links a post to the tags its list holds, by their IDs. It never creates, changes or deletes the tags themselves:

```go
laraveldriver.New[models.Post]().Saves[models.Tag]("Tags", visibleTags)
```

```go
// visibleTags keeps the tags the signed-in user may see.
func visibleTags(ctx context.Context, q *model.Builder[models.Tag]) *model.Builder[models.Tag] {
	return q.Scope(models.TagsFor(models.CurrentUser(ctx)))
}
```

* Only the links that changed are written. The others keep their join row and any extra columns on it. A new link gets the join table's defaults.
* `visibleTags` is optional, and has the same shape as the function [`WithQueryContext`](#scopes) takes. With it, users see and link only the tags it keeps, and links to the others stay when they save. Without it, users can link any tag that exists.
* Linking a tag that doesn't exist, or one the user can't see, fails the save and writes nothing.
* A change of links alone fires no model event. If a live table shows the tags, call [`Refresh`](./live-updates.md) after the save.

#### Tags as rows
Iridium has no field that picks related records yet. A [repeater](../docs/forms/components/layouts/repeater.md) with a select works with `ctx.Save()` as it is:

```go
FormRepeater("Tags").Deletable().Schema(
	FormSelect("ID").Label("Tag").Required().OptionsFn(tagOptions),
)
```

Offer only the tags `visibleTags` keeps. A saved row's tag can't be changed: users remove the row and add another.

#### Tags in one select
One select for all the tags takes more code, as your form fills it and saves what was picked:

```go
Form(posts).Schema(
	FormSelect("TagIDs").Label("Tags").Multiple().Nullable().OptionsFn(tagOptions).
		Relationship(field.Relationship{Name: "Tags"}), // reads the post with its tags, for FillState
).FillState(func(ctx *ctxform.FormSubmit[models.Post]) error {
	post, err := ctx.Record()
	if err != nil || post == nil { // nil on a create form
		return err
	}
	ids := make([]string, len(post.Tags))
	for i, tag := range post.Tags {
		ids[i] = strconv.FormatInt(tag.ID, 10)
	}
	return ctx.SetStateValue("TagIDs", formstate.Present(ids...))
}).Action(func(ctx *ctxform.FormSubmit[models.Post]) error {
	picked, _ := ctx.State().Get("TagIDs")
	post, err := ctx.Save()
	if err != nil {
		return err
	}
	post.Tags = nil
	for _, id := range picked.Values() {
		if n, err := strconv.ParseInt(id, 10, 64); err == nil { // "" when none is picked
			post.Tags = append(post.Tags, models.Tag{ID: n})
		}
	}
	_, err = ctx.Driver.Update(driver.WithRelations(ctx.GetRequest().Context(), "Tags"), post)
	return err
})
```

The links are a second save, so the post's other fields are already saved if it fails.

## Panels on GORM
Panels still on Iridium's `gormdriver` need a GORM pool. `WithGORM()` opens one on `DATABASE_URL` through Laravel's own driver (SQLite or Postgres), so both pools share Laravel's settings, and writes timestamps in UTC as Laravel does:

```go
var admin = iridiumlaravel.New(panels.NewAdminApp).WithGORM()

// in the builder, which runs after the pool is opened
orders := gormdriver.New[models.Order](admin.DB())
```

Other databases, such as MySQL, need a dialector: `WithGORM(iridiumlaravel.GORMDialector(fn))`.

A GORM pool can't see a test's transaction. Prefer `laraveldriver` for new panels.
