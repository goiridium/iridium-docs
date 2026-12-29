# Select
A select lets your users pick from a list of options.

Create one with `FormSelect`:

<<< @/sandbox/fields/select.go#intro{go}

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Getting Started
### Map Ordering
:::info Unsorted Maps
Go does not provide a built-in data structure for maintaining insertion order into maps.

Iridium has its own [ordered map](../../../other/collections/ordered_map.md) collection to solve this issue. To populate a list of dropdown items with a particular order, pass a slice of `Pair`s, or an ordered map's pairs with `Items()`. If you don't care about order, you can pass in a simple `map[string]string` as well.
:::

### Creating an ordered map
Create your ordered map one entry at a time:

<<< @/sandbox/fields/select.go#ordered-map{go}

Or insert many entries at once:

<<< @/sandbox/fields/select.go#ordered-map-pairs{go}

(`NewOrderedMapFromVPairs` does the same with variadic pairs.)


## Options
To set an ordered list of options, pass a slice of `Pair`s to `Options`. The key of each pair is the value submitted with your form, the value is the label your users see.

*`Pair` comes from your [generated aliases](../../../getting-started/code_gen.md): it's shorthand for `collections.Pair[string, string]` (`github.com/goiridium/iridium/core/collections`), so without the aliases you'd write `[]collections.Pair[string, string]{...}`. `collections.Option("toronto", "Toronto")` builds one pair.*

::: code-group
<<< @/sandbox/fields/select.go#options-pairs{go} [static]
<<< @/sandbox/fields/select.go#options-fn{go} [callback]
:::

<IridiumDemo id="select-options-pairs" :min-height="240" />

If you already have an ordered map (see above), pass its pairs with `Items()`:

<<< @/sandbox/fields/select.go#options{go}

<IridiumDemo id="select-options" :min-height="300" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): the server only accepts the keys of your options.*

Keys are always strings, even for a numeric field: to pick a related record by its ID, key each option by the ID as a string (`"42"`), and Iridium saves it into your `uint` field. See [Picking the related record](../../relationships.md#picking-the-related-record).

### When an Option is Gone
A stored value that is no longer one of your options (your options changed, or an `OptionsFn` depends on another field) is kept rather than silently dropped. The select shows it as *No longer available*,
and saving is refused with "This option is no longer available. Choose another." until your user picks one that is.

For example, a member is saved with the team *Sales*, and that team is later deleted. Their edit form shows *No longer available* under Team, and saves again once you pick another team (or clear the field, if it's [Nullable](#nullable)).

Both texts can be [translated](../../../customization/translations.md) (`fields.select.unavailable` and `validation.option_unavailable`), and [ValidationMessages](../../validation.md) words the second for one field.

A value that never was an option is refused with the labels to choose from: "Must be one of: Founders, Research". The value itself isn't repeated.

:::warning Preloading Considerations
By default, when using any of the `Options` methods, all options are sent directly to the client and searched client side.

This works well for a reasonable number of options, but isn't recommended for a very large number of records. To preload a few items
and let users search server side, see [SearchResultsUsing](#search-results-using).
:::

## Options Unordered
As discussed above, you can provide a plain `map[string]string` if the order of options doesn't matter: <Tooltip tip="Iridium wraps the map in an ordered collection, so the order is Go's random map order."/>

::: code-group
<<< @/sandbox/fields/select.go#options-unordered{go} [static]
<<< @/sandbox/fields/select.go#options-unordered-fn{go} [callback]
:::

<IridiumDemo id="select-options-unordered" :min-height="240" />

## Multiple
Allow users to select multiple options with `Multiple`:

::: code-group
<<< @/sandbox/fields/select.go#multiple{go} [static]
<<< @/sandbox/fields/select.go#multiple-fn{go} [callback]
:::

<IridiumDemo id="select-multiple" :min-height="300" />

### Single Line
A multiple select wraps its badges onto new lines, so picking many options makes it grow taller. `SingleLine()` keeps them on one row that scrolls sideways, at the height of a normal input, and scrolls the option just picked into view. `SingleLineFn` decides per request.

<<< @/sandbox/fields/select.go#single-line{go}

<IridiumDemo id="select-single-line" :min-height="300" />

## Min
The `Min` method allows you to specify the minimum number of options a user must select.

::: code-group
<<< @/sandbox/fields/select.go#min{go} [static]
<<< @/sandbox/fields/select.go#min-fn{go} [callback]
:::

<IridiumDemo id="select-min" :min-height="300" />

## Max
The `Max` method allows you to specify the maximum number of options a user can select.

::: code-group
<<< @/sandbox/fields/select.go#max{go} [static]
<<< @/sandbox/fields/select.go#max-fn{go} [callback]
:::

<IridiumDemo id="select-max" :min-height="300" />

### Array Count Between
`ArrayCountBetween` sets both at once, and adds the matching validation rule:

<<< @/sandbox/fields/select.go#array-count-between{go}

<IridiumDemo id="select-array-count-between" :min-height="300" />

### Setting up Multiple
Your struct field should be a `[]string` to hold multiple options.
With `Multiple()` or `MultipleFn`, read the field's state with the `As` builders and a `[]string` (`DefaultValueAs`, `AfterStateUpdatedAs`, ...): a builder that reads one value makes the form's `Schema` panic.
With `MultipleFn` that's the case even on a request where it returns `false`: the value is then a `[]string` holding one element, and the struct field stays a `[]string`.

A multiple select requires at least one selection by default (*implicit rule*). Use [Nullable](#nullable) or `Min(0)` to allow none.

If you're using a `GORM` driver, keep in mind it does not natively support `[]string` as a struct field.

### Tips
* Clicking a selected option in the dropdown deselects it. You can also click a selection's `X` icon, `shift+click` its badge, or clear every selection at once.

## Searchable
`Searchable` adds a search box to your dropdown's popover:

::: code-group
<<< @/sandbox/fields/select.go#searchable{go} [static]
<<< @/sandbox/fields/select.go#searchable-fn{go} [callback]
:::

<IridiumDemo id="select-searchable" :min-height="340" />

### Searchable Notes
* [SearchResultsUsing](#search-results-using) adds this box on its own, and it searches on the server.
* If you've provided `Options` instead, your search box searches in the browser.
* Spaces around what's typed are ignored, so a pasted `" Beta "` finds *Beta*.

## Scrollable
`Scrollable` caps the height of your select options popover and makes it a scrollable area, rather than showing all your options on the screen.
This is the default, and recommended if you have more than a handful of options.

::: code-group
<<< @/sandbox/fields/select.go#scrollable{go} [static]
<<< @/sandbox/fields/select.go#scrollable-fn{go} [callback]
:::

<IridiumDemo id="select-scrollable" :min-height="380" />

`NoScroll` turns it off, so the popover grows to fit every option:

<<< @/sandbox/fields/select.go#no-scroll{go}

<IridiumDemo id="select-no-scroll" :min-height="380" />

## Nullable
`Nullable` lets users deselect an option once it's selected.

Users can deselect an option by clicking their selection in the dropdown, or by clicking the `X` icon in the dropdown button.

Users can always deselect options of a [multiple](#multiple) select, but the server still requires at least one selection. `Nullable` lowers that minimum to zero.

::: code-group
<<< @/sandbox/fields/select.go#nullable{go} [static]
<<< @/sandbox/fields/select.go#nullable-fn{go} [callback]
:::

<IridiumDemo id="select-nullable" :min-height="300" />

## Placeholder Message
You can provide a placeholder message to show in your dropdown while nothing is selected:

::: code-group
<<< @/sandbox/fields/select.go#placeholder{go} [static]
<<< @/sandbox/fields/select.go#placeholder-fn{go} [callback]
:::

<IridiumDemo id="select-placeholder" :min-height="300" />

## No Results Message
You can provide a message to show when your dropdown has no options to list (either due to no options, or a search returning no options):

::: code-group
<<< @/sandbox/fields/select.go#no-results{go} [static]
<<< @/sandbox/fields/select.go#no-results-fn{go} [callback]
:::

<IridiumDemo id="select-no-results" :min-height="340" />


## Search Results Using
*Pair this with [OptionLabelFromValue](#option-label-from-value) (or [ValidateKey](#validate-key)).*

`SearchResultsUsing` searches your dropdown's options on the server, which suits a large number of records. It adds the [search box](#searchable) for you. `Searchable(false)` leaves the box out, so the dropdown lists only what an empty search returns. (Up to v0.4.0-alpha.2, add the box yourself, with `Searchable()`.)

The callback you create will fire whenever a user searches in your dropdown box. `ctx.Search` holds what they typed, without the spaces around it. The results for an empty search are the options the dropdown opens with.

<<< @/sandbox/fields/select.go#search-results-using{go}

<<< @/sandbox/fields/select.go#search-cities{go}

<IridiumDemo id="select-search" :min-height="420" />

`RemoteSearchDebounce(d)` sets how long the dropdown waits after the user stops typing before it searches (`RemoteSearchDebounceFn` decides it per field). It defaults to your app's [`InputDebounceMs`](../../../getting-started/global_config.md).

## Search Results Using Unordered
`SearchResultsUsingUnordered` takes a plain `map[string]string` instead of a callback, and the dropdown lists its entries in Go's random map order.
A search keeps the entries whose label contains the search text, ignoring case, and an empty search returns them all. For ordering or your own matching, use [SearchResultsUsing](#search-results-using).

<<< @/sandbox/fields/select.go#search-results-using-unordered{go}

## Option Label From Value
`OptionLabelFromValue` tells Iridium how to find the label of a key that isn't among the loaded options. With `SearchResultsUsing`, that's any
value beyond the first (empty search) results: a saved value, or a [DefaultValue](./index.md#defaultvalue).

This is not required when using an `Options` method as you already provide all the required labels.

<<< @/sandbox/fields/select.go#option-label-from-value{go}

In the example above, each option's key is a user's ID and its label is the user's name.

:::warning It also decides which keys are valid
A remote-search select only accepts keys found in its first results, or keys `OptionLabelFromValue` can find (it returns no error).
Without it, a user who searches and picks something beyond the first results fails validation. Return an error for any key the current user may not pick.
:::

## Validate Key
If you can't look up a label, `ValidateKey` decides which keys a remote-search select accepts instead:

<<< @/sandbox/fields/select.go#validate-key{go}

## Disabled Options
`DisabledOptions` keeps some options visible, but stops users picking them. The keys must also be among your options.

::: code-group
<<< @/sandbox/fields/select.go#disabled-options{go} [static]
<<< @/sandbox/fields/select.go#disabled-options-fn{go} [callback]
:::

<IridiumDemo id="select-disabled-options" :min-height="300" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): the server rejects a disabled key too, including one already stored on the record.*

## Icons
Like [text inputs](./text.md#icons), selects can show an icon before or after the selection with `PrefixIcon` and `PostfixIcon` (and their `Fn` variants).

<<< @/sandbox/fields/select.go#icons{go}

<IridiumDemo id="select-icons" :min-height="300" />

## Native
By default, Iridium renders its own styled dropdown.

To render your browser's native dropdown instead, use `Native`:

<<< @/sandbox/fields/select.go#native{go}

A native select supports your options, `DisabledOptions` and `Placeholder`. The other options on this page (searching, multiple, icons, ...) only apply to Iridium's dropdown.

<IridiumDemo id="select-native" />
