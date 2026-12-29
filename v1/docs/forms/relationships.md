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
When a form loads its record through a driver, it asks the driver to load every relationship its fields pass through, which is every part of the
field's name before its last `.`, without any index: `Car.Make` loads `Car`, `Customer.Company.Name` loads `Customer` and `Customer.Company`, and `Appointments[0].Name` loads `Appointments`. A
[repeater](#one-to-many) loads the relationship its rows come from.
The [GORM driver](../drivers/data/gorm.md) preloads them for you, skipping any name that isn't a relationship (an embedded struct, say). A list comes in the order of its rows' keys.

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
Two models can point at each other, like `Book.Reviews []Review` and `Review.Book *Book`, and a model can point at itself, like a category with its parent and its children:

```go
type Category struct {
	ID       uint `gorm:"primaryKey"`
	Name     string
	ParentID *uint
	Parent   *Category
	Children []Category `gorm:"foreignKey:ParentID"`
}
```

Forms and tables turn everything a record holds into form values, so a record is shown and saved with whatever it was loaded with: a `Parent.Name` column loads each category's parent, and nothing further up.

What can't work is a record that holds **itself**: a category that is its own `Parent`, or one whose `Children` have their `Parent` pointing back at it. Following it would never end, so its form or view page fails, a table shows an error in its place, and your log says where:

```text
model Category holds itself: Category.Children[0].Parent is Category again. Forms and tables write all that a
record holds, which would never end: leave one of the two out of the record, or tag its field `form:"-"`
```

GORM's preloads never make such a record, since each one loads new values. Your own code can, when it links records it keeps in memory both ways. Link one side of the two, or tag one with `form:"-"`:

```go
type Review struct {
	Title string
	Book  *Book `form:"-"`
}
```

Iridium then skips that field entirely: no form field or column can read through it, so tag the side you don't show. GORM ignores the `form` tag, so the relationship still works in your own queries. Iridium doesn't read `json` tags; add `json:"-"`
only if your own code encodes these models as JSON and could meet a loop.

:::info Up to v0.4.0-alpha.2
Your app panicked when it started with a model like these, unless one side was tagged `form:"-"`. You can now remove that tag to show both sides.
:::

Two shapes still stop your app as it starts: a struct that **embeds** a pointer to itself (give it a field name: `Parent *Category`), and a model with an [interface field](../troubleshooting.md#model-x-has-an-interface-field).
