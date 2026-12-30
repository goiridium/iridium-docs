# Display Fields
Display fields show a record's values in place of inputs: as text, badges, icons, images, colour swatches, a table of key-value pairs, or a list of related items. Use them for view pages, and anywhere in a form your users should see a value rather than change it.

Iridium includes the following for you:
* [Text](./text.md)
* [Badge](./badge.md)
* [Icon](./icon.md)
* [Image](./image.md)
* [Colour](./color.md)
* [Key Value](./key_value.md)
* [Repeater](./repeater.md)

They live in `core/field/display`, and the generated [aliases](../../../getting-started/code_gen.md) name them `Display...`, as form fields are `Form...`: `DisplayText("Name")` is `display.NewText[Plant]("Name")`.

## Getting Started
A display field sits in a form's schema like any field. Grids, cards, fieldsets, tabs and wizards lay it out, and `ColumnSpan`, `Hidden` and `Visible` work as they do for inputs.

The examples on these pages show this plant:

<<< @/sandbox/displayfields/plant.go#model{go}

A view page is a form of display fields:

<<< @/sandbox/displayfields/index.go#view{go}

<IridiumDemo id="display-view" :min-height="620" />

Pass that form to your resource's view page in place of the edit form (see [Resources](../../../resources/index.md)). A view page has no submit button.

### Mixing with inputs
A form can hold display fields and inputs together, say a status badge above the fields that edit the record:

<<< @/sandbox/displayfields/index.go#mixed{go}

<IridiumDemo id="display-mixed" :min-height="360" />

## Read-only
A display field is filled from the record like a field, and never saved. The browser sends nothing for it, so a form holding display fields saves only its inputs.

- A submission that changes a display field's value is rejected as a whole (a 400 asking the user to reload the form), so nothing is saved and the record keeps its value. Underneath, it's a read-only [custom field](../fields/custom.md).
- [Key Value](./key_value.md) and [Repeater](./repeater.md) are a disabled key value field and a disabled repeater underneath, so the server refuses adding, removing or reordering their rows.
- A save never writes to a related record through a display field.

::: warning
Display fields aren't access control: everything they show is in the page. Leave out what a user may not see with `HiddenFn` (or `VisibleFn`), or don't load it.
:::

## Values
A display field shows the value at its name, as a field with that name would hold it. A slice shows each item on its own: one per line as text, a row of badges, a swatch per colour. Blank values are skipped.

### Related Records
A dotted name shows a related record's value, and loads the relation as a field or column on it does. With GORM, `Supplier.Name` preloads `Supplier`:

<<< @/sandbox/displayfields/index.go#related{go}

<IridiumDemo id="display-related" :min-height="200" />

With no related record, the field shows its [placeholder](#placeholder). To list a has-many relation's rows, see [Repeater](./repeater.md).

### State
`StateFn` shows a value you work out in place of the record's, such as one built from several fields. `StateArrFn` shows several. The name needn't be a field on your model:

<<< @/sandbox/displayfields/index.go#state{go}

<IridiumDemo id="display-state" :min-height="200" />

### Options
A field that stores a key shows the key (`low_stock`). Give a text or badge the options its [select](../fields/select.md#options) offers, and it shows the label:

<<< @/sandbox/displayfields/index.go#options{go}

A value that isn't among them shows as it is. `OptionsFn` builds them per request, for labels in the reader's language or from your database. A badge's variant and colour and a link's address are still picked from the stored key.

### True and False
A boolean field of your model shows as a word in the reader's language: `true` in English, `vrai` in French. Your callbacks still get `true` or `false`. Options with those two keys show other words, and an [icon](./icon.md) shows a check or a cross.

### Format
`FormatFn` turns each value into the text shown for it, such as a height in centimetres into metres. Its text wins over an [option](#options)'s label:

<<< @/sandbox/displayfields/index.go#format{go}

<IridiumDemo id="display-format" :min-height="200" />

A badge's variant and colour and an icon are still picked from the value itself (`low_stock`), not the text `FormatFn` returns.

`StateFn`, `StateArrFn` and `FormatFn` run when the field renders, not while the form validates or saves, so they can do work a save shouldn't pay for.

### Placeholder
A field with nothing to show shows its `Placeholder`, or nothing at all. As in a table's [cell](../../../tables/columns/text.md#formatting-values), a value of only spaces or invisible characters counts as nothing:

<<< @/sandbox/displayfields/index.go#placeholder{go}

<IridiumDemo id="display-placeholder" :min-height="260" />

## Common Methods
Text, badge, icon, image and colour fields have `Label`, `Tooltip`, `Description`, `Hidden` / `Visible`, `ColumnSpan...` and `Attributes` (set on the element holding the value), like the [common field methods](../fields/index.md). Most have an `...Fn` variant too (`ColumnSpanFixed` and `ColumnSpanFull` don't). `Inline()` puts the label beside the value:

<<< @/sandbox/displayfields/index.go#common{go}

<IridiumDemo id="display-common" :min-height="240" />

[Key Value](./key_value.md) and [Repeater](./repeater.md) take a smaller set: `Label`, `Hidden` and `Visible` (each with an `...Fn` variant), `ColumnSpan`, `ColumnSpanFixed`, `ColumnSpanFull`, `Attributes` and `Placeholder`.

Text, badges and colours can also be `Copyable()`: a click copies the value.

## Overriding a view
Each display field renders through a named view that's the same for every model, so one override changes it everywhere: `views.DisplayText`, `DisplayBadge`, `DisplayIcon`, `DisplayImage`, `DisplayColor`, `DisplayKeyValue` and `DisplayRepeater`, with `*display.TextConcrete` and so on as their data. See [Component Views](../../../advanced/overriding/component_views.md).
