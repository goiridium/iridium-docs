# Radio
The radio component lets users pick an option (or, with [Multiple](#multiple), several) from a predefined list.

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Options Ordering
:::info Unsorted Maps
Go maps don't keep the order you inserted items in. To show your radio options in a particular order, pass them as a
slice of `Pair`s (Iridium's key/value [pair](../../../other/collections/ordered_map.md)) to `Options`. If you don't care about order, you can pass in a simple `map[string]string` with [OptionsUnordered](#options-unordered) instead.
:::

The examples on this page use this list of options:

<<< @/sandbox/fields/radio.go#drinks{go}

## Options
Set your radio options with `Options`:

::: code-group
<<< @/sandbox/fields/radio.go#options{go} [static]
<<< @/sandbox/fields/radio.go#options-fn{go} [callback]
:::

<IridiumDemo id="radio-options" />

The key of each pair is the value submitted with your form, the value is the label your users see.

*`Pair` comes from your [generated aliases](../../../getting-started/code_gen.md): it's shorthand for `collections.Pair[string, string]` (`github.com/goiridium/iridium/core/collections`), so without the aliases you'd write `[]collections.Pair[string, string]{...}`.*

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): the server only accepts the keys of your options.*

When a record's stored option [is gone](./select.md#when-an-option-is-gone), nothing is picked, and saving is refused with "This option is no longer available. Choose another." until your user picks one.

## Options Unordered
If you don't care about order, you can also provide a `map[string]string` for your options:

::: code-group
<<< @/sandbox/fields/radio.go#options-unordered{go} [static]
<<< @/sandbox/fields/radio.go#options-unordered-fn{go} [callback]
:::

<IridiumDemo id="radio-options-unordered" />

## Descriptions
You can provide descriptions for each of your radio options using the `Descriptions` or `DescriptionsFn` methods.

A description only renders when its key matches the key of one of your options.

::: code-group
<<< @/sandbox/fields/radio.go#descriptions{go} [static]
<<< @/sandbox/fields/radio.go#descriptions-fn{go} [callback]
:::

<IridiumDemo id="radio-descriptions" />

## Grouped
You can group radio options by placing each inside its own card. This is a purely cosmetic choice.

::: code-group
<<< @/sandbox/fields/radio.go#grouped{go} [static]
<<< @/sandbox/fields/radio.go#grouped-fn{go} [callback]
:::

<IridiumDemo id="radio-grouped" />

## Multiple
`Multiple` lets users pick more than one option, rendering your options as checkboxes. Like a [multiple select](./select.md#multiple), its struct field should be a `[]string`.

::: code-group
<<< @/sandbox/fields/radio.go#multiple{go} [static]
<<< @/sandbox/fields/radio.go#multiple-fn{go} [callback]
:::

<IridiumDemo id="radio-multiple" />

With `Multiple()` or `MultipleFn`, read the field's state with the `As` builders and a `[]string` (`DefaultValueAs`, `AfterStateUpdatedAs`, ...):
a builder that reads one value makes the form's `Schema` panic. With `MultipleFn` that's the case even on a request where it returns `false`: the value is then a `[]string` holding one element,
and the struct field stays a `[]string`.
