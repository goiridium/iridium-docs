# Repeater
The repeater display field shows each item of a slice (a `[]struct`, or a has-many relation) with the display fields in its schema, as a [repeater](../layouts/repeater.md) edits them.

## Getting Started
Name the field after the slice, and give it a schema of display fields. Their names are the item's fields: `Plant.Sizes` is a `[]PlantSize`, so `DisplayText("Name")` shows each size's `Name`:

<<< @/sandbox/displayfields/repeater.go#repeater-basic{go}

<IridiumDemo id="display-repeater-basic" :min-height="560" />

Underneath, it's a disabled repeater: its items come from the record, and the server refuses adding, removing or reordering them. As with a [repeater](../layouts/repeater.md), its schema can't hold another repeater or a key value field (a display one included): Iridium panics when your form is built.

## Columns
`SchemaColumnsFixed` lays each item's fields out side by side, and `SchemaColumns` takes a column count per screen size, as a [grid](../layouts/grid.md) does:

<<< @/sandbox/displayfields/repeater.go#repeater-columns{go}

<IridiumDemo id="display-repeater-columns" :min-height="380" />

## Relationships
A has-many relation's rows are loaded with the record, as for a repeater: `DisplayRepeater("Orders")` loads `Orders`. To load the items from a relation with another name, pass it to `Relationship`, as you would a [repeater's](../layouts/repeater.md). See [Relationships](../../relationships.md).

## Placeholder
With no items, the field shows its `Placeholder`, or just its label:

<<< @/sandbox/displayfields/repeater.go#repeater-placeholder{go}

<IridiumDemo id="display-repeater-placeholder" :min-height="160" />

Like a layout, it takes `Label`, `Hidden` / `Visible`, `ColumnSpan...` and `Attributes`, rather than every display field's methods.
