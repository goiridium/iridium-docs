# Select Filter
A select filter inserts a select box with predefined options that allows users to select one or many
options to filter by.

### Common Methods
For a list of common filter methods, see [here](./index.md).

:::tip
The examples on this page use `AboveTable()` so the filter sits in plain sight. See [Position](./index.md#position).
:::

## Getting Started
You can create a select filter as so:

<<< @/sandbox/filters/select.go#intro{go}

<IridiumDemo id="filter-select-intro" :min-height="320" />

The key of each option is the value the filter sends to your driver, which by default matches the field of the same name
(see [How a filter matches](./index.md#how-a-filter-matches)). The value is the label your users see, both in the dropdown and in the
*Active filters* bar.

## Options
:::info Unsorted Maps
Go does not provide a built-in data structure for maintaining insertion order into maps.

Iridium has its own [ordered_map](https://github.com/goiridium/iridium/blob/main/core/collections/interfaces.go) collection to solve this issue.
To list your options in a particular order, pass a slice of `Pair`s to `Options`, as above. If you don't care about order, you can pass in a
simple `map[string]string` as well.
:::

The examples on this page spell the pairs out as `collections.Pair[string, string]` (from `github.com/goiridium/iridium/core/collections`). With your
[generated aliases](../../getting-started/code_gen.md#pair), `Pair` is shorthand for it, so `[]Pair{...}` works too.

To build the options on each request (from your data, the current user, ...), use `OptionsFn`:

<<< @/sandbox/filters/select.go#options-fn{go}

<IridiumDemo id="filter-select-options-fn" :min-height="320" />

## Unordered Options
If order is no concern in your select's available options, you can use the `OptionsUnordered` method like so:

<<< @/sandbox/filters/select.go#options-unordered{go}

<IridiumDemo id="filter-select-options-unordered" :min-height="320" />

## Placeholder, Searchable & NoResults
`Placeholder` sets the text shown while nothing is picked. `Searchable` adds a search box to the top of the dropdown, which
filters its options as you type, and `NoResults` sets the message shown when that search finds nothing:

<<< @/sandbox/filters/select.go#searchable{go}

<IridiumDemo id="filter-select-searchable" :min-height="360" />

## Nullable
By default, once an option is picked a single select can only be cleared from the *Active filters* bar.
`Nullable` adds a clear (X) button to the select itself:

<<< @/sandbox/filters/select.go#nullable{go}

<IridiumDemo id="filter-select-nullable" :min-height="320" />

## Multiple
You can enable selecting multiple values in your options as so:

<<< @/sandbox/filters/select.go#multiple{go}

<IridiumDemo id="filter-select-multiple" :min-height="320" />

The filter then sends every picked key, and the default match keeps a record holding any one of them.
In a [custom query](./index.md#custom-queries), read them all with `f.GetAll()`.

### Single Line
`SingleLine()` keeps the picked badges on one row that scrolls sideways, instead of wrapping them onto new lines (`SingleLineFn` decides per request):

<<< @/sandbox/filters/select.go#single-line{go}

<IridiumDemo id="filter-select-single-line" :min-height="320" />

## Disabled Options
`DisabledOptions` keeps some options visible, but stops them from being picked. The keys must also be in your options:

<<< @/sandbox/filters/select.go#disabled-options{go}

<IridiumDemo id="filter-select-disabled-options" :min-height="320" />

## Prefix & Postfix Icons
You can place an icon before (`PrefixIcon`) and after (`PostfixIcon`) your select:

<<< @/sandbox/filters/select.go#icons{go}

<IridiumDemo id="filter-select-icons" :min-height="320" />

## Scrollable & NoScroll
By default, the dropdown becomes a scrollable area once its options are taller than 300px.
`NoScroll()` turns that off, so the dropdown grows to fit every option, and `Scrollable()` turns it back on:

::: code-group
<<< @/sandbox/filters/select.go#scrollable{go} [Scrollable]
<<< @/sandbox/filters/select.go#no-scroll{go} [NoScroll]
:::

## Callbacks
Besides `OptionsFn`, the select's own setters have callback twins taking a `*ctxdriver.Column`: `PlaceholderFn`, `NoResultsFn`,
`SearchableFn`, `NullableFn`, `MultipleFn`, `DisabledOptionsFn`, `PrefixIconFn` and `PostfixIconFn`.
