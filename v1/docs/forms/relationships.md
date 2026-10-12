# Relationships
Iridium supports relationships in its form and table components based off your underlying model and the name associated with your components.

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
field's name before the first `.`, without any index: `Car.Make` loads `Car`, and `Appointments[0].Name` loads `Appointments`.
The [GORM driver](../drivers/data/gorm.md) preloads them for you.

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

*Only `Relationship`'s `Name` is used for now.*

## One-to-Many
Index into a has-many relationship to reach one of its records:

<<< @/sandbox/forms/relations/relations.go#has-many{go}

<IridiumDemo id="relationships-has-many" />

These fields always show the same, fixed set of records. If the number of related records varies, use a [repeater](./components/layouts/repeater.md) over the relationship instead.
A repeater's own name doesn't ask for the relationship to be loaded (its fields are named `Name`, not `Appointments[0].Name`), so set
[`Relationship`](#naming-the-relationship-yourself) on one of its fields, or preload it in your driver.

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
* **creates** related records along with a new record (GORM's default association handling), but
* **does not update** related records when editing. Changing `Car.Make` on an edit form saves the person, not their car.

To save changes to related records, write them yourself in your form's [Action](./index.md#action), e.g. with GORM's
`db.Session(&gorm.Session{FullSaveAssociations: true}).Save(person)` or `db.Model(person).Association("Languages").Replace(...)`.
