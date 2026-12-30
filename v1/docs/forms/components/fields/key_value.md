# Key Value
The key value field edits a list of string pairs: metadata, labels, HTTP headers, a product's specifications. Each pair is a row with a key input and a value input, and your users can add and remove rows.

## Getting Started
The field saves into a `[]Pair` (`collections.Pair[string, string]`, see [Pair](../../../getting-started/code_gen.md#pair)) on your model, in the order the rows are shown. With GORM, the `json` serializer stores the whole slice in one column:

<<< @/sandbox/misc/keyvalue/product.go#model{go}

Name the field after the slice:

<<< @/sandbox/misc/keyvalue/keyvalue.go#basic{go}

<IridiumDemo id="key-value-basic" :min-height="380" />

A new record's slice is empty, so the field starts with no rows, only its *Add row* button (see [Min & Max Count](#min-max-count) to start with some):

<<< @/sandbox/misc/keyvalue/keyvalue.go#empty{go}

<IridiumDemo id="key-value-empty" :min-height="260" />

The rows work like a [repeater](../layouts/repeater.md)'s: adding, removing and reordering them are requests the server checks. For the same reason, a key value field can't sit inside a repeater.

### Common Methods
The key value field is built like a layout, so it takes the [common layout methods](../layouts/index.md) (`Hidden`, `Visible`, `ColumnSpan`, ...) rather than a field's. Its rows are always two columns.

## Keys & Values
Every row needs a key. A row the user adds and leaves without one refuses the save until it gets a key or is deleted.

Keys are also distinct: a key an earlier row already uses, or one that looks the same, is refused on the later row, so the pairs always convert to a map. Try renaming *Bulb* to *Colour* in the first example above.

Two keys look the same when only spaces around them, characters that don't show (a zero-width space from a copied text) or the way an accent was typed tell them apart. *Café* and *Cafe* are two keys, and so are *colour* and *Colour*.

A value may be empty. Keys and values are saved without the spaces around them, as a [text input](./text.md#spaces)'s text is.

## Labels & Placeholders
The field's label defaults to its name [in words](./index.md#label), and its columns are headed *Key* and *Value*. `Label`, `KeyLabel` and `ValueLabel` change those (an empty `Label` removes it), `KeyPlaceholder` and `ValuePlaceholder` fill every row's empty inputs, and `AddLabel` names the add button. Each has an `...Fn` variant too:

<<< @/sandbox/misc/keyvalue/keyvalue.go#labels{go}

<IridiumDemo id="key-value-labels" :min-height="380" />

## Reorderable
Rows can't be reordered by default. `Reorderable()` (or `ReorderableFn`) adds a drag handle to each row, and your model's slice takes the new order. The up and down arrow keys on a handle move its row too:

<<< @/sandbox/misc/keyvalue/keyvalue.go#reorderable{go}

<IridiumDemo id="key-value-reorderable" :min-height="380" />

## Deletable
Rows can be deleted by default. `Deletable(false)` (or `DeletableFn`) removes the delete buttons, and the server refuses to delete a row. Like the
other callbacks of the field, `DeletableFn` runs once for the field, so it can read the fields beside it:

<<< @/sandbox/misc/keyvalue/keyvalue.go#deletable{go}

:::warning Newer than v0.4.0-alpha.2
Up to v0.4.0-alpha.2, these callbacks also run inside each row, where the fields beside the key-value field can't be found: in development the page answers 500 as soon as the record has a row, and in production each row loses the option. See [Unreleased](../../../getting-started/versions.md#unreleased).
:::

<IridiumDemo id="key-value-deletable" :min-height="380" />

A row your user adds then stays until the form is reloaded, and needs a key before the form saves.

## Min & Max Count {#min-max-count}
`MaxCount` caps the number of rows (100 by default): once it's reached, the add button goes away and the server refuses another row.
`0` allows no rows; `repeater.NoMaxCount` lifts the cap.

`MinCount` is the number of rows always shown, and users can't delete below it. As every row needs a key, it also means at least that many pairs: an empty row shown to make up the count refuses the save.

<<< @/sandbox/misc/keyvalue/keyvalue.go#min-max{go}

<IridiumDemo id="key-value-min-max" :min-height="300" />

`MinCountFn` and `MaxCountFn` decide per request. Their callbacks take the form's context, a `*ctxform.FormSubmit[T]`, rather than a `*ctxform.Field[T]`.

## Validation
`KeyRules` adds [rules](../../validation.md) every key must pass, on top of being present and distinct. `ValueRules` does the same for every value, and is where you'd make values required:

<<< @/sandbox/misc/keyvalue/keyvalue.go#rules{go}

<IridiumDemo id="key-value-rules" :min-height="380" />
