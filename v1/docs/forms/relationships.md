# Relationships
Iridium supports relationships in its form and table components based on your underlying model and the name associated with your components.

*To access data through a relationship, you can use `dot` notation in your field names*

## Relationships
* [One-to-One](#one-to-one)
* [Belongs To](#belongs-to)
* [One-to-Many](#one-to-many)
* [Many-to-Many](#many-to-many)
* [Saving relationships](#saving-relationships)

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

## Saving relationships
The form hands your [Action](./index.md#action) the whole model, related structs included: `ctx.FormModel()` starts from the loaded record, so related
records keep their IDs and any fields your form doesn't show.

What happens next is up to the driver. With the GORM driver, `ctx.Save()`:
* **creates** related records along with a new record (GORM's default association handling; a driver with a [global query](../drivers/data/gorm.md#global-queries) skips them unless you call `WithAssociations()`), and
* **updates** them when editing: changing `Car.Make` saves the car, and repeater rows are created, updated and deleted to match the form. Only what changed is written, one level deep. See [Saving related records](../drivers/data/gorm.md#saving-related-records) for the details.

The model `Save` returns (and `ctx.Record()` after it) is reloaded with the relationships the form uses. To write related records the form doesn't bind (such as the languages above), do it in your form's [Action](./index.md#action) after `ctx.Save()`.
