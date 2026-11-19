# Select
Iridium provides a basic select component to allow your users to search through and select from a list of elements. 

You can create a select option simply using 

<<< @/sandbox/fields/select.go#intro{go}

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Getting Started
### Map Ordering
:::info Unsorted Maps
Go does not provide a built-in data structure for maintaining insertion order into maps.

Iridium has its own [ordered_map](https://github.com/goiridium/iridium/blob/main/core/collections/interfaces.go) collection to solve this issue. To populate a list of dropdown items with a particular order, pass a slice of `Pair`s, or an ordered map's pairs with `Items()`. If you don't care about order, you can pass in a simple `map[string]string` as well.
:::

### Creating an ordered map
Singularly create your ordered map:

<<< @/sandbox/fields/select.go#ordered-map{go}

Bulk insert ordered map:

<<< @/sandbox/fields/select.go#ordered-map-pairs{go}

(Also supports spreading via `NewOrderedMapFromVPairs`)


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

A stored value that is no longer one of your options (your options changed, or an `OptionsFn` depends on another field) stays selected
and is shown, so your user sees it. Saving is refused until they pick one of the options, rather than silently dropping the value.

:::warning Preloading Considerations
By default, when using any of the `Options` methods, all options are sent directly to the client and searched client side.

This is nice for reasonably sized options, but is not recommended for very large number of records. To preload a few items,
and then allow users to search server side, see our [SearchResultsUsing](#search-results-using) method.
:::

## Options Unordered
As discussed above, you are able to provide a basic `map[string]string` if the order of elements is no concern: <Tooltip tip="We simply wrap your map in our own ordered collection in a random sequence behind the scenes."/>

::: code-group
<<< @/sandbox/fields/select.go#options-unordered{go} [static]
<<< @/sandbox/fields/select.go#options-unordered-fn{go} [callback]
:::

<IridiumDemo id="select-options-unordered" :min-height="240" />

## Multiple
You can allow users to select multiple options using the `Multiple` method as so:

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
Keep in mind, your targeted struct field should be `[]string` to properly deserialize your multiple options properly.
With `Multiple()` or `MultipleFn`, read the field's state with the `As` builders and a `[]string` (`DefaultValueAs`, `AfterStateUpdatedAs`, ...): a builder that reads one value makes the form's `Schema` panic.
With `MultipleFn` that's the case even on a request where it returns `false`: the value is then a `[]string` holding one element, and the struct field stays a `[]string`.

A multiple select requires at least one selection by default (*implicit rule*). Use [Nullable](#nullable) or `Min(0)` to allow none.

If you're using a `GORM` driver, keep in mind it does not natively support `[]string` as a struct field.

### Tips
* Clicking a selected option in the dropdown deselects it. You can also click a selection's `X` icon, `shift+click` its badge, or clear every selection at once.

## Searchable
Searchable allows you to search your dropdown by providing an input box in your popover:

::: code-group
<<< @/sandbox/fields/select.go#searchable{go} [static]
<<< @/sandbox/fields/select.go#searchable-fn{go} [callback]
:::

<IridiumDemo id="select-searchable" :min-height="340" />

### Searchable Notes
* If you've enabled `SearchResultsUsing`, your search box will perform a backend searching using HTMX.
* If you've provided `Options` instead, your search box will perform a client side search using Alpine.Js

## Scrollable
Scrollable caps the height of your select options popover and makes it a scrollable area, rather than showing all your options on the screen.
This is the default, and highly recommended if your options will be longer than a handful.

::: code-group
<<< @/sandbox/fields/select.go#scrollable{go} [static]
<<< @/sandbox/fields/select.go#scrollable-fn{go} [callback]
:::

<IridiumDemo id="select-scrollable" :min-height="380" />

`NoScroll` turns it off, so the popover grows to fit every option:

<<< @/sandbox/fields/select.go#no-scroll{go}

<IridiumDemo id="select-no-scroll" :min-height="380" />

## Nullable
Nullable will allow users to deselect options once they've been selected.

Users can deselect an option by click on their selection in the dropdown, or by clicking the `X` icon in the dropdown button

Users can always deselect options of a [multiple](#multiple) select, but the server still requires at least one selection. `Nullable` lowers that minimum to zero.

::: code-group
<<< @/sandbox/fields/select.go#nullable{go} [static]
<<< @/sandbox/fields/select.go#nullable-fn{go} [callback]
:::

<IridiumDemo id="select-nullable" :min-height="300" />

## PlaceHolder Message
You can provide a placeholder message to display in your dropdown if a user has not made any selections as so:

::: code-group
<<< @/sandbox/fields/select.go#placeholder{go} [static]
<<< @/sandbox/fields/select.go#placeholder-fn{go} [callback]
:::

<IridiumDemo id="select-placeholder" :min-height="300" />

## No Results Message
You can provide a message to display if a no options are present in your select dropdown (either due to no options, or a search returning no options):

::: code-group
<<< @/sandbox/fields/select.go#no-results{go} [static]
<<< @/sandbox/fields/select.go#no-results-fn{go} [callback]
:::

<IridiumDemo id="select-no-results" :min-height="340" />


## Search Results Using
*Pair this with [OptionLabelFromValue](#option-label-from-value) (or [ValidateKey](#validate-key)).*

The `SearchResultsUsing` method allows your user to search in your dropdown on the server side. This is excellent for a large number of records. 

The callback you create will fire whenever a user searches in your dropdown box. The results for an empty search are the options the dropdown opens with.

<<< @/sandbox/fields/select.go#search-results-using{go}

<<< @/sandbox/fields/select.go#search-cities{go}

<IridiumDemo id="select-search" :min-height="420" />

## Search Results Using Unordered
*Pair this with [OptionLabelFromValue](#option-label-from-value) (or [ValidateKey](#validate-key)).*

If you do not care about the ordering of elements, you can also use the unordered method variant. <Tooltip text="More.." tip="Golang does not respect insertion order in maps, so for ordered elements you need to use or satisfy our ordered collection struct/interface. If you don't care about order, you can use our 'Unordered' functions. <a href='../../../other/collections/ordered_map'>See more here</a>"/>

<<< @/sandbox/fields/select.go#search-results-using-unordered{go}

## Option Label From Value
`OptionLabelFromValue` tells Iridium how to find the label of a key that isn't among the loaded options. With `SearchResultsUsing`, that's any
value beyond the first (empty search) results: a saved value, or a [DefaultValue](./index.md#defaultvalue).

This is not required when using an `Options` method as you already provide all the required labels.

<<< @/sandbox/fields/select.go#option-label-from-value{go}

In the example above, you can see we map a user's ID to a user's name. Therefore the options for your dropdown have a key of User Ids, and labels of User Names.

:::warning It also decides which keys are valid
A remote-search select only accepts keys found in its first results, or keys `OptionLabelFromValue` can find (it returns no error).
Without it, a user who searches and picks something beyond the first results fails validation. Return an error for any key the current user may not pick.
:::

## Validate Key
If you can't look up a label, `ValidateKey` decides which keys a remote-search select accepts instead:

<<< @/sandbox/fields/select.go#validate-key{go}

## Remote Search Debounce
You can specify the search debounce, a `time.Duration`, when performing a remote search as so:

::: code-group
<<< @/sandbox/fields/select.go#remote-search-debounce{go} [static]
<<< @/sandbox/fields/select.go#remote-search-debounce-fn{go} [callback]
:::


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
By default, Iridium renders a custom, styled, dropdown as part of your views.

If you'd rather render your browser's native dropdown, you can do so as follows:

<<< @/sandbox/fields/select.go#native{go}

A native select supports your options, `DisabledOptions` and `Placeholder`. The other options on this page (searching, multiple, icons, ...) only apply to Iridium's dropdown.

<IridiumDemo id="select-native" />
