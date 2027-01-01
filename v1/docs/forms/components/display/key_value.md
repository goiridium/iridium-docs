# Key Value
The key value display field shows a list of string pairs, the value a [key value field](../fields/key_value.md) edits, as a table of keys and values.

## Getting Started
Name the field after a `[]Pair` (`[]collections.Pair[string, string]`) on your model. The rows are shown in their stored order:

<<< @/sandbox/displayfields/keyvalue.go#key-value-basic{go}

<IridiumDemo id="display-key-value-basic" :min-height="260" />

Underneath, it's a disabled key value field: its rows come from the record, and the server refuses adding, removing or reordering them.

## Labels
The field's label defaults to its name in words, and its columns are headed *Key* and *Value*. `Label`, `KeyLabel` and `ValueLabel` change those:

<<< @/sandbox/displayfields/keyvalue.go#key-value-labels{go}

<IridiumDemo id="display-key-value-labels" :min-height="260" />

## Placeholder
With no pairs, the field shows its `Placeholder`, or just its label:

<<< @/sandbox/displayfields/keyvalue.go#key-value-placeholder{go}

<IridiumDemo id="display-key-value-placeholder" :min-height="160" />

Like a layout, it takes `Label`, `Hidden` / `Visible`, `ColumnSpan...` and `Attributes`, rather than every display field's methods.
