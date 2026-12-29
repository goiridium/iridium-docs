# Text Columns

The text column renders text inside a cell of your table.

You can create a text column like so:

<<< @/sandbox/columns/text.go#intro{go}

<IridiumDemo id="text-column-intro" />

### Common Methods
For a list of common column component methods, see [here](./index.md).

## Numeric
`Numeric` marks the column as holding numbers. Values are right-aligned, use tabular figures so the digits line up down the column, and plain decimal numbers get the thousands and decimal separators of your user's locale (`4300.5` becomes `4,300.5`).

<<< @/sandbox/columns/text.go#numeric{go}

<IridiumDemo id="text-column-numeric" />

Only plain numbers (like `1250` or `-12.5`) are regrouped. Anything else, say `$49.99`, is shown as is, but still right-aligned.

Leave `Numeric` off numbers that aren't amounts, such as years, IDs and codes: `2024` would show as `2,024`.

## Options
A column whose field stores a key (`draft`) shows the key. Give it the options the field's [select](../../forms/components/fields/select.md#options) offers, and it shows the label:

<<< @/sandbox/columns/text.go#options{go}

A value that isn't among them shows as it is. `OptionsFn` builds them once per request, for labels in the reader's language or from your database. Sorting, searching and the column's callbacks still use the stored key.

[Badge columns](./badge.md) have both too.

## Formatting values
A text column shows its field's value as a string, which isn't always what you want to read: floats keep however many decimals they have, and times look like `2026-01-05T09:00:00.000`. A boolean shows as a word in the reader's language: `true` in English, `vrai` in French.

`Date`, `DateTime`, `Money`, `Limit`, `Prefix`, `Suffix` and `Placeholder` format a column as they do a [display text field](../../forms/components/display/text.md):

```go
TextColumn("CreatedAt").Date(),         // 5 Jan 2026, or 5 janv. 2026 to a French reader
TextColumn("Price").Money("USD"),       // $1,250.00, in your user's locale
TextColumn("Description").Limit(40),    // cut to 40 characters, the full text in its title
TextColumn("Stock").Suffix(" left").Placeholder("-"),
```

`Date` and `DateTime` write a date the way the [reader's language](../../forms/components/display/text.md#dates) does. A Go [time layout](https://pkg.go.dev/time#Layout) of your own, such as `Date("Jan 2, 2006")`, reads the same in every language, with the month in English.

A field of your own string type (`type Genre string`) shows its stored value, such as `sci_fi`: map it to a label with [Options](#options).

A list's items are formatted one by one, then joined with commas: `TextColumn("Prices").Money("USD")` shows "$1.50, $1,200.00". `Prefix` and `Suffix` go around each item, and `Limit` cuts the whole text.

For anything else, use [StateFn](./index.md#state). The callback gets the cell's current value and its row's `Model`, so you can work with the real type:

::: code-group
<<< @/sandbox/columns/text.go#format-price{go} [price]
<<< @/sandbox/columns/text.go#format-date{go} [date]
<<< @/sandbox/columns/text.go#format-bool{go} [boolean]
:::

<IridiumDemo id="text-column-formatting" />

`StateFn` and the formats above only change what's displayed. Sorting and searching still use the field's real value.

A cell shows its `Placeholder` when its value is empty, or nothing but spaces and invisible characters, such as the no-break and zero-width spaces that imported data often holds.

## Computed columns
A text column doesn't need a matching field. Give it any name and build its value in `StateFn`:

<<< @/sandbox/columns/text.go#computed{go}

<IridiumDemo id="text-column-computed" />

Since there's no field behind it, such a column can't use the default [sorting](./index.md#sortable) or [searching](./index.md#searchable). Register your own with `WithSort` / `WithSearch` on your driver if you need them.
