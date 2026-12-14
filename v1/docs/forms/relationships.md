# Relationships
Iridium supports relationships in its form and table components based on your underlying model and the name associated with your components.

*To access data through a relationship, you can use `dot` notation in your field names*

## Relationships
* [One-to-One](#one-to-one)
* [Belongs To](#belongs-to)
* [One-to-Many](#one-to-many)
* [Many-to-Many](#many-to-many)
* [Saving relationships](#saving-relationships)
* [Relationships that point back](#relationships-that-point-back)

The examples on this page use these GORM models:

<<< @/sandbox/forms/relations/person.go#models{go}

:::info How relationships are loaded
When a form loads its record through a driver, it asks the driver to load every relationship its fields name. The relationship is the part of the
field's name before the first `.`, without any index: `Car.Make` loads `Car`, and `Appointments[0].Name` loads `Appointments`. A
[repeater](#one-to-many) loads the relationship its rows come from.
The [GORM driver](../drivers/data/gorm.md) preloads them for you, skipping any name that isn't a relationship (an embedded struct, say).

The live examples below have no database, so they load their `Person` with [FillModel](./index.md#fillmodel) instead.
:::

## One-to-One
A one-to-one (has one) relationship is reached with dot notation, straight through the related struct:

<<< @/sandbox/forms/relations/relations.go#intro{go}

<IridiumDemo id="relationships-intro" />

## Belongs To
Belongs to relationships work the same way. Here we show the person's company, read-only, next to their name:

<<< @/sandbox/forms/relations/relations.go#belongs-to{go}

<IridiumDemo id="relationships-belongs-to" />

### Picking the related record
To let users change which record it belongs to, put a [select](./components/fields/select.md) on the foreign key, not on the relationship. Option keys are
strings, so key each option by the related record's ID written as a string; Iridium converts the picked key back to your key's type when it saves.
Here a GORM model `Review` belongs to a `Book` (`BookID uint` and `Book Book`), and `db` is your own `*gorm.DB`:

```go
FormSelect("BookID").
	Label("Book").
	OptionsFn(func(ctx *ctxform.Field[models.Review]) ([]Pair, error) {
		var books []models.Book
		if err := db.Order("title").Find(&books).Error; err != nil {
			return nil, err
		}
		options := make([]Pair, 0, len(books))
		for _, b := range books {
			options = append(options, Pair{Key: strconv.FormatUint(uint64(b.ID), 10), Value: b.Title})
		}
		return options, nil
	})
```

`OptionsFn` sends every option to the browser. For a large table, search on the server with
[SearchResultsUsing](./components/fields/select.md#search-results-using), and look up the label of a saved key with
[OptionLabelFromValue](./components/fields/select.md#option-label-from-value):

```go
FormSelect("BookID").
	Label("Book").
	Searchable().
	SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]Pair, error) {
		var books []models.Book
		err := db.Where("LOWER(title) LIKE ?", "%"+strings.ToLower(ctx.Search)+"%").
			Order("title").Limit(20).Find(&books).Error
		options := make([]Pair, 0, len(books))
		for _, b := range books {
			options = append(options, Pair{Key: strconv.FormatUint(uint64(b.ID), 10), Value: b.Title})
		}
		return options, err
	}).
	OptionLabelFromValue(func(ctx *ctxform.Field[models.Review], value string) (string, error) {
		var book models.Book
		err := db.Where("id = ?", value).Take(&book).Error
		return book.Title, err
	})
```

To show the related record in a table, name the column with a dot: `TextColumn("Book.Title")`. See [Columns](../tables/columns/index.md#relationship).

### Naming the relationship yourself
If a field's name doesn't start with the relationship it needs, tell Iridium which one to load with `Relationship`. Here a select over `CompanyID` also wants
the person's current `Company` for its description:

<<< @/sandbox/forms/relations/relations.go#explicit{go}

*Only `Relationship`'s `Name` is used; its other fields are currently ignored.*

## One-to-Many
Index into a has-many relationship to reach one of its records:

<<< @/sandbox/forms/relations/relations.go#has-many{go}

<IridiumDemo id="relationships-has-many" />

These fields always show the same, fixed set of records. If the number of related records varies, use a [repeater](./components/layouts/repeater.md) over the relationship instead:

<<< @/sandbox/forms/relations/relations.go#repeater{go}

<IridiumDemo id="relationships-repeater" :min-height="300" />

A repeater asks for the relationship named by its own name (`Appointments`), and for its fields' relationships beneath it: a `Doctor.Name` field inside it
loads `Appointments.Doctor`. If its rows come from a relationship with another name, set it on the repeater with
`Relationship(field.Relationship{Name: "..."})`.

## Many-to-Many
Many-to-many relationships are read the same way:

<<< @/sandbox/forms/relations/relations.go#many-to-many{go}

<IridiumDemo id="relationships-many-to-many" />

There's no dedicated field for picking related records yet. A common pattern is an [orphaned](./index.md#orphaned-names) multi-select that you fill from the record
and write back yourself:

<<< @/sandbox/forms/relations/relations.go#pick-languages{go}

The select's name, `LanguageIDs`, doesn't name a relationship, so it sets `Relationship` to have the driver load `person.Languages` for `FillState`
(see [Naming the relationship yourself](#naming-the-relationship-yourself)). Without it, the GORM driver leaves `person.Languages` empty and no languages start ticked.

## Saving relationships
The form hands your [Action](./index.md#action) the whole model, related structs included: `ctx.FormModel()` starts from the loaded record, so related
records keep their IDs and any fields your form doesn't show.

What happens next is up to the driver. With the GORM driver, `ctx.Save()`:
* **creates** related records along with a new record (GORM's default association handling), and
* **updates** them when editing: changing `Car.Make` saves the car, and repeater rows are created, updated and deleted to match the form. Only what changed is written, one level deep. See [Saving related records](../drivers/data/gorm.md#saving-related-records) for the details.

A driver with a [global query](../drivers/data/gorm.md#global-queries) skips related records in both cases unless you call `WithAssociations()`.

After an update, the model `Save` returns (and `ctx.Record()` after it) is reloaded with the relationships the form uses. To write related records the form doesn't bind (such as the languages above), do it in your form's [Action](./index.md#action) after `ctx.Save()`.

## Relationships that point back
Iridium turns your model into form values (and a table's rows into cells) by walking its fields, so it refuses a model whose fields lead back to
itself. A has-many with a belongs-to back, like `Book.Reviews []Review` and `Review.Book Book`, makes your app panic when it starts:

```text
Model Book has a self-referential shape at Book.Reviews[].Book. Serialising it to form values would recurse forever ...
```

Tag one side of the pair with `form:"-"` to break the loop. Iridium then skips that field entirely: no form field or column can read through it,
so tag the side you don't show. If your reviews' table shows `Book.Title`, tag the list:

```go
type Book struct {
	ID      uint `gorm:"primaryKey"`
	Title   string
	Reviews []Review `form:"-"`
}

type Review struct {
	ID     uint `gorm:"primaryKey"`
	BookID uint
	Book   Book
	Body   string
}
```

If you'd rather edit a book's reviews in a [repeater](./components/layouts/repeater.md), tag `Review.Book` instead. GORM ignores the `form` tag, so the
relationship still works in your own queries. Iridium doesn't read `json` tags; add `json:"-"` only if your own code encodes these models as JSON and
could meet a loop.
