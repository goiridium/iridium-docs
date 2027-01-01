# Validation
A panel's form can run the same rules as your Laravel handler, from the handler's form struct. `laravelrules` turns the struct into Iridium [field rules](../docs/forms/validation.md).

The handler's form struct:

```go
type StorePost struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]()).Label("title"),
		rule.Field(&f.Body, rule.Required).Label("body"),
	)
}
```

The panel's form:

```go
var storePost = laravelrules.For[models.Post, posts.StorePost]()

Form(d).ID("post").
	BeforeAction(storePost.Rest).
	Schema(
		FormInput("Title").Required().MaxLength(255).Rules(storePost.Rule()),
		FormTextArea("Body").Required().Rules(storePost.Rule()),
		FormSwitch("Published"),
	)
```

`Required()` and `MaxLength` give the browser hints. The form struct's rules decide.

## How it runs
1. The submitted values are read into the model by Go path, each decoded by the Iridium field there (a time in the field's zone).
2. They're copied into the form struct field by field, by matching Go name.
3. Laravel's validator runs the struct's `Rules`.

Each field's `Rule()` shows the messages for its own Go path. In a repeater, `items.1.name` is `Items[1].Name`, so a message lands on the row it's about. Sections, grids and tabs add nothing to a field's path, so arrange the form however you like.

* **On submit** every rule runs once, however many fields ask. `Rest`, run before the action, halts the submit with the messages no field showed.
* **On a live check** (a form with live fields), a change to one field checks the fields the user has changed so far, and runs only their rules. Another field's `Unique` doesn't query the database each time.

## Options
`For` takes options:

| Option | Does |
|---|---|
| `Map(func(m *M, f *F))` | Fills form struct fields whose names differ from the model's |
| `Prepare(func(ctx, f *F) error)` | Sets what the rules need besides the values |
| `Authorize()` | Runs the form struct's authorization, in `Rest` only |

`Prepare` is how an edit form's `Unique` rule ignores the record being saved:

```go
func editing(ctx *ctxform.FormSubmit[models.Post], f *posts.StorePost) error {
	if ctx.Operation != enum.FormOperationEdit.String() {
		return nil
	}
	post, err := ctx.Record()
	if err != nil {
		return err
	}
	f.Editing(post) // the struct's Rules call Unique().Ignore(post)
	return nil
}

var storePost = laravelrules.For[models.Post, posts.StorePost](laravelrules.Prepare(editing))
```

## Forms without a driver
A form on a struct of its own works the same way. Here a repeater writes several posts, each checked by `StorePost`'s rules:

```go
type Drafts struct{ Posts []Draft }
type Draft struct{ Title, Body string }

// posts.StorePosts is struct{ Posts []StorePost }
var storePosts = laravelrules.For[Drafts, posts.StorePosts]()

form.New[Drafts](nil).
	Schema(
		repeater.NewRepeater[Drafts]("Posts").Schema(
			layout.NewGrid[Drafts]("Draft").Schema(
				fields.NewInput[Drafts]("Title").Rules(storePosts.Rule()),
				fields.NewTextArea[Drafts]("Body").Rules(storePosts.Rule()),
			),
		),
	).
	BeforeAction(storePosts.Rest)
```

## One field's rules
To check a single field with Laravel rules, without a form struct:

```go
FormInput("Title").Rules(laravelrules.Check[models.Post]("Title", rule.Max(255)))
```
