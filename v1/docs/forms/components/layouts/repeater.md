# Repeater
A repeater is a form layout that *repeats* a set of fields, once per element of a slice on your model. Your users can add, remove, duplicate and reorder those elements,
which makes it a good fit for one-to-many relationships or an embedded slice of structs.

:::tip
Just a list of string pairs (metadata, labels, headers)? The [key value](../fields/key_value.md) field is a ready-made repeater for that.
:::

## Getting Started
Name the repeater after the slice it edits, and give it a `Schema`: the fields of a single element. Iridium renders one card per element, each with a copy of the schema.

Our examples edit a person's appointments. `Person` has an `Appointments []Appointment` field (it's the model from the [relationships](../../relationships.md) page):

<<< @/sandbox/forms/relations/person.go#models{go}

<<< @/sandbox/misc/repeater/repeater.go#basic{go}

<IridiumDemo id="repeater-basic" :min-height="420" />

The fields inside the schema are named relative to one element: `Name` here is `Appointment.Name`, not `Person.Name`. Under the hood, the inputs of the first card
are posted as `Appointments[0].Name` & `Appointments[0].At`, the second card's as `Appointments[1].Name`, and so on, and come back to you as a slice.

A new record's slice is empty, so the repeater starts with no cards and just its *Add item* button (see [MinCount](#min-max-count) to start with some):

<<< @/sandbox/misc/repeater/repeater.go#empty{go}

<IridiumDemo id="repeater-empty" :min-height="300" />

The slice can also be a fixed size array (`[3]Appointment`). Use [FixedCount](#fixed-count) for those, so users can't add or remove elements the array can't hold.

:::warning One repeater deep
A repeater can't contain another repeater, or a [key value](../fields/key_value.md) field (a repeater underneath): Iridium panics when your form is built. Every other layout ([grids](./grid.md), [cards](./card.md), [fieldsets](./fieldset.md), [tabs](./tabs.md), ...) works inside a repeater's schema.
:::

### Common Methods
For a list of common layout component methods (`Hidden`, `Visible`, `ColumnSpan`, ...), see [here](./index.md).

## Label
The repeater's header defaults to its name [in words](../fields/index.md#label). `Label` (or `LabelFn`) changes it, and an empty label removes the header.

<<< @/sandbox/misc/repeater/repeater.go#label{go}

<IridiumDemo id="repeater-label" :min-height="320" />

## Columns
`SchemaColumnsFixed` and `SchemaColumns` set up the grid inside each card, like any other [layout](./index.md#schemacolumnsfixed):

<<< @/sandbox/misc/repeater/repeater.go#columns{go}

<IridiumDemo id="repeater-columns" :min-height="320" />

## Reorderable, Deletable & Duplicable
By default users can only add cards. Each of these adds a button to every card's toolbar:

* `Reorderable`: a drag handle, to drag the cards into a new order. The up and down arrow keys on a handle move its card one place.
* `Deletable`: a delete button.
* `Duplicable`: a duplicate button, which inserts a copy of the card right after it. The copy takes the values the user can change, and those of read-only [Dehydrated](../fields/index.md#dehydrated) fields; other hidden, disabled and read-only fields start from their defaults.

<<< @/sandbox/misc/repeater/repeater.go#actions{go}

<IridiumDemo id="repeater-actions" :min-height="420" />

Each one has a `*Fn` variant (`ReorderableFn`, `DeletableFn`, `DuplicableFn`) that decides per request. Here the delete buttons go away while the person has no name:

<<< @/sandbox/misc/repeater/repeater.go#actions-fn{go}

These callbacks run once for the whole repeater, so they can read the fields beside it, as `Name` here, and every row follows the answer.

:::warning Newer than v0.4.0-alpha.2
Up to v0.4.0-alpha.2, these callbacks also run inside each row, where the fields beside the repeater can't be found: in development the page answers 500 as soon as the record has a row, and in production each row loses the option. See [Unreleased](../../../getting-started/versions.md#unreleased).
:::

<IridiumDemo id="repeater-actions-fn" :min-height="360" />

## Min & Max Count {#min-max-count}
`MinCount` keeps at least that many cards on screen: the repeater fills up to it with empty cards, and the delete buttons go away once it's reached.
`MaxCount` caps how many cards users can add (it defaults to `100`): at the cap, the add and duplicate buttons go away, and the server refuses any more.
A maximum of `0` allows no cards at all; pass `repeater.NoMaxCount` for no limit.

The server holds every change to the limits too. When your user clicks *Add* six times while the page waits for a slow answer, and only four more cards fit, the repeater adds four and a message says why: *Maximum number of items: 5*. Saving is all or nothing: a save sent with a change that doesn't fit is refused.

<<< @/sandbox/misc/repeater/repeater.go#count{go}

<IridiumDemo id="repeater-count" :min-height="380" />

A record that already has more elements than `MaxCount` still shows all of them (Iridium logs a warning), so nothing gets dropped on the next save.

`MinCountFn` and `MaxCountFn` decide per request.

## Fixed Count
`FixedCount` keeps the repeater at exactly that many cards: users can't add or remove any. Ada has two appointments, so the third card starts empty:

<<< @/sandbox/misc/repeater/repeater.go#fixed{go}

<IridiumDemo id="repeater-fixed" :min-height="420" />

`FixedCountFn` decides per request.

## Collapsible
`Collapsible` (and `CollapsibleFn`) adds a toggle to every card's toolbar, which folds the card down to its toolbar:

<<< @/sandbox/misc/repeater/repeater.go#collapsible{go}

<IridiumDemo id="repeater-collapsible" :min-height="360" />

Cards start open. Folding is client-side only, and a folded card opens again when one of its fields shows a validation error.

## Disabled
A disabled repeater disables every field inside it, and hides the add, delete, duplicate and reorder controls:

<<< @/sandbox/misc/repeater/repeater.go#disabled{go}

<IridiumDemo id="repeater-disabled" :min-height="320" />

Rows are saved whole, so a disabled (or read-only) field inside a repeater still runs its rules when the form is saved. If you tighten a rule, fix any stored values
that break it, or users won't be able to save the form.

## Relationships
A repeater works the same over a has-many relationship as over a plain slice. When the model comes from a database through the
[GORM driver](../../../drivers/data/gorm.md), there are two things to know:

* **Loading:** an edit form asks the driver to preload the relationship named after the repeater (`Appointments`), along with the relationships its fields read,
  beneath it (`Appointments.Doctor` for a `Doctor.Name` field inside). If the rows come from a relationship with another name, set it on the repeater with
  `Relationship(field.Relationship{Name: "..."})`. A repeater over a slice that isn't a relationship (a serialized column, say) isn't preloaded.
* **Saving:** when editing, `ctx.Save()` saves the rows too: new cards are created under the record, edited cards are updated and removed cards are deleted.
  It goes one level deep, and a driver with a global query leaves the rows out unless you call `WithAssociations()`
  (see [saving related records](../../../drivers/data/gorm.md#saving-related-records)).

Rows that came from the record keep their IDs (and any fields your schema doesn't show), and new rows have a zero ID, so GORM can tell them apart.

## Reactivity
Fields inside a repeater work with [reactivity](../../reactivity.md) like any other field. Each card adds a step to the [path](../../reactivity.md#pathing): `[0]` for the first card,
`[1]` for the second, and so on.

:::tip Cards come and go
A path into a card that doesn't exist (`Appointments/[5]/Name` when there are two) makes `Get` and `Set` return an error, so check it when the number of cards can change.
:::

### Pathing inward
From outside the repeater, go through its name and then the card:

<<< @/sandbox/misc/repeater/repeater.go#path-inward{go}

<IridiumDemo id="repeater-path-inward" :min-height="420" />

### Within a card
Fields in the same card reach each other by name:

<<< @/sandbox/misc/repeater/repeater.go#path-relative{go}

<IridiumDemo id="repeater-path-relative" :min-height="420" />

### Between cards
`..` steps out of the card, into the repeater, where the other cards are:

<<< @/sandbox/misc/repeater/repeater.go#path-between{go}

<IridiumDemo id="repeater-path-between" :min-height="420" />

*Change the second appointment's name.*

### Pathing outward
Two `..` reach the form around the repeater: one to leave the card, another to leave the repeater.

<<< @/sandbox/misc/repeater/repeater.go#path-outward{go}

<IridiumDemo id="repeater-path-outward" :min-height="360" />

:::info Repeaters need Iridium's JavaScript
Adding, removing, duplicating and reordering cards goes through Iridium's form scripts. A plain HTML form submit (say, before the page's scripts have started)
posts the cards as they were rendered.
:::
