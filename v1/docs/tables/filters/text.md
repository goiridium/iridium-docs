# Text Filter
A text filter adds a text input to your table, so users can type to filter records.

### Common Methods
For a list of common filter methods, see [here](./index.md).

:::tip
The examples on this page use `AboveTable()` so the filter sits in plain sight. See [Position](./index.md#position).
:::

## Getting Started
You can create a text filter like so:

<<< @/sandbox/filters/text.go#intro{go}

<IridiumDemo id="filter-text-intro" :min-height="300" />

The table refreshes as you type (see [Debounce](#debounce)), and the input has a clear (X) button (see [Clearable](#clearable)).

:::warning Exact matches
Without a query of your own, a text filter only matches the **exact** text: type `Ada Lovelace` above, not `Ada`.
See [How a filter matches](./index.md#how-a-filter-matches).
:::

Spaces around the text don't count, so a pasted `" Ada Lovelace "` matches too, and a box with only spaces in it filters nothing. A query of your own gets the text without them.

## Partial Matches
For the usual "contains" search, register a query for your filter on the driver:

<<< @/sandbox/filters/text.go#contains{go}

<IridiumDemo id="filter-text-contains" :min-height="300" />

The name filters in the examples below run on this driver too.

## Type
You can set the [type](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input#type) of your text filter with
`Text()` (the default), `Email()`, `URL()`, `Password()`, `Number()` or `Telephone()`, or pass a type to `Type(...)`.

A number filter on a number field matches it by value:

<<< @/sandbox/filters/text.go#number{go}

<IridiumDemo id="filter-text-number" :min-height="300" />

## Integer & Float
`Integer()` makes a number input that steps by whole numbers, `Float()` one that accepts decimals:

::: code-group
<<< @/sandbox/filters/text.go#integer{go} [Integer]
<<< @/sandbox/filters/text.go#float{go} [Float]
:::

## NumericStep
When your input is a *Number* [type](#type), `NumericStep` sets how far its arrows step: `125` in the [Type](#type) example above.

## Min & Max Value
`MinValue` and `MaxValue` set the `min` and `max` of a number input (see [Integer](#integer-float)).

## Min & Max Length
`MinLength`, `MaxLength` and `Length` (both at once) set how many characters the input takes:

<<< @/sandbox/filters/text.go#length{go}

:::info
These are hints to the browser only. Like every other filter value, the server takes whatever the request sends.
:::

## Mode
You can set the [mode](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input#inputmode) of your text filter,
which picks the keyboard a phone shows, with `ModeText()`, `ModeDecimal()`, `ModeEmail()`, `ModeNone()`, `ModeNumeric()`,
`ModeSearch()`, `ModeTelephone()` or `ModeURL()`:

<<< @/sandbox/filters/text.go#mode{go}

## Placeholder
You can set the greyed out text shown while the filter is empty like so:

<<< @/sandbox/filters/text.go#placeholder{go}

<IridiumDemo id="filter-text-placeholder" :min-height="300" />

## Prefix & Postfix Icons
You can place an icon before and after your text input like so:

<<< @/sandbox/filters/text.go#icons{go}

<IridiumDemo id="filter-text-icons" :min-height="300" />

## Debounce
The table waits for a pause in your users' typing before it refreshes: 500ms by default (your app's global input debounce).
You can change it per filter with `Debounce`, which takes a `time.Duration`:

<<< @/sandbox/filters/text.go#debounce{go}

<IridiumDemo id="filter-text-debounce" :min-height="300" />

## Clearable
A text filter has a clear (X) button by default. `Clearable(false)` removes it (`Clearable()` puts it back):

<<< @/sandbox/filters/text.go#clearable{go}

<IridiumDemo id="filter-text-clearable" :min-height="300" />

## Autocomplete
Text filters ask the browser not to autocomplete them. You can turn your browser's autocomplete back on like so:

<<< @/sandbox/filters/text.go#autocomplete{go}

As on a [text input](../../forms/components/fields/text.md#autocomplete), you can name what the filter holds instead: `Autocomplete("email")`.
