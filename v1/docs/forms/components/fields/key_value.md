# Key Value
The key value field edits a list of string pairs: metadata, labels, HTTP headers, a product's specifications. Each pair is a row with a key input and a value input, and your users can add and remove rows.

::: info Not in a release yet
The key value field is on Iridium's `main` branch and ships with the next alpha after v0.1.0-alpha.19.
:::

## Getting Started
The field saves into a `[]Pair` (`collections.Pair[string, string]`, see [Pair](../../../getting-started/code_gen.md#pair)) on your model, in the order the rows are shown. With GORM, the `json` serializer stores the whole slice in one column:

<<< @/sandbox/misc/keyvalue/product.go#model{go}

Name the field after the slice:

<<< @/sandbox/misc/keyvalue/keyvalue.go#basic{go}

<IridiumDemo id="key-value-basic" :min-height="380" />

A new record's slice is empty, so the field starts with no rows and just its *Add row* button (see [Min & Max Count](#min-max-count) to start with some):

<<< @/sandbox/misc/keyvalue/keyvalue.go#empty{go}

<IridiumDemo id="key-value-empty" :min-height="260" />

Under the hood, the rows are a [repeater](../layouts/repeater.md)'s rows, so adding, removing and reordering them are requests the server checks, and a row is saved from the form's draft. That also means a key value field can't sit inside a repeater.

### Common Methods
The key value field is built like a layout, so it takes the [common layout methods](../layouts/index.md) (`Hidden`, `Visible`, `ColumnSpan`, ...) rather than a field's. Its rows are always two columns.

## Keys & Values
Every row needs a key. A row the user adds and leaves without one refuses the save until it gets a key or is deleted.

Keys are also distinct: a key an earlier row already uses (ignoring spaces around it) is refused on the later row, so the pairs always convert to a map. Try renaming *Bulb* to *Colour* in the first example above.

A value may be empty.

## Labels & Placeholders
The field's label defaults to its name, and its columns are headed *Key* and *Value*. `Label`, `KeyLabel` and `ValueLabel` change those (an empty `Label` removes it), `KeyPlaceholder` and `ValuePlaceholder` fill every row's empty inputs, and `AddLabel` names the add button. Each has an `...Fn` variant too:

<<< @/sandbox/misc/keyvalue/keyvalue.go#labels{go}

<IridiumDemo id="key-value-labels" :min-height="380" />

## Reorderable
Rows can't be reordered by default. `Reorderable()` (or `ReorderableFn`) adds a drag handle to each row, and your model's slice takes the new order:

<<< @/sandbox/misc/keyvalue/keyvalue.go#reorderable{go}

<IridiumDemo id="key-value-reorderable" :min-height="380" />

## Deletable
Rows can be deleted by default. `Deletable(false)` (or `DeletableFn`) removes the delete buttons, and the server refuses to delete a row:

<<< @/sandbox/misc/keyvalue/keyvalue.go#deletable{go}

<IridiumDemo id="key-value-deletable" :min-height="380" />

A row your user adds then stays until the form is reloaded, and needs a key before the form saves.

## Min & Max Count {#min-max-count}
`MaxCount` caps the number of rows (100 by default): once it's reached, the add button goes away and the server refuses another row.

`MinCount` is the number of rows always shown, and users can't delete below it. As every row needs a key, it also means at least that many pairs: an empty row shown to make up the count refuses the save.

<<< @/sandbox/misc/keyvalue/keyvalue.go#min-max{go}

<IridiumDemo id="key-value-min-max" :min-height="300" />

`MinCountFn` and `MaxCountFn` decide per request.

## Validation
`KeyRules` adds [rules](../../validation.md) every key must pass, on top of being present and distinct. `ValueRules` does the same for every value, and is where you'd make values required:

<<< @/sandbox/misc/keyvalue/keyvalue.go#rules{go}

<IridiumDemo id="key-value-rules" :min-height="380" />
