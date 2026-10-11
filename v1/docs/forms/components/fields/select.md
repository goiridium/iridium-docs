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

Iridium has it's own [ordered_map](https://github.com/goiridium/iridium/blob/main/core/collections/interfaces.go) collection to solve this issue. This means you're required to use or satisfy our `ordered_map` struct/interface and `pair` interface, to populate a list of dropdown items with a particular order. If you don't care about order, you can pass in a simple `map[string]string` as well.
:::

### Creating an ordered map
Singularly create your ordered map:

<<< @/sandbox/fields/select.go#ordered-map{go}

Bulk insert ordered map:

<<< @/sandbox/fields/select.go#ordered-map-pairs{go}

(Also supports spreading via `NewOrderedMapFromVPairs`)


## Options
To set an ordered list of options, you can use the following methods:

::: code-group
<<< @/sandbox/fields/select.go#options{go} [static]
<<< @/sandbox/fields/select.go#options-fn{go} [callback]
:::

<IridiumDemo id="select-options" :min-height="300" />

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

### Setting up Multiple
Keep in mind, your targeted struct field should be `[]string` to properly deserialize your multiple options properly.

If you're using a `GORM` driver, keep in mind it does not natively support `[]string` as a struct field.

### Tips
* By default, `cmd+click` will remove an option you click. You have the option to clear all options, or click an option's `X` icon to deselect your row as well.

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
Scrollable enables your select options popover to be a scrollable area, rather than showing all your options on the screen.
This is highly recommended if your options will be longer than a handful.

::: code-group
<<< @/sandbox/fields/select.go#scrollable{go} [static]
<<< @/sandbox/fields/select.go#scrollable-fn{go} [callback]
:::

<IridiumDemo id="select-scrollable" :min-height="380" />

## Nullable
Nullable will allow users to deselect options once they've been selected. This option is always true if [multiple](#multiple) is enabled.

Users can deselect an option by click on their selection in the dropdown, or by clicking the `X` icon in the dropdown button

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
*[OptionLabelFromValue](#option-label-from-value) is required when using this method.*

The `SearchResultsUsing` method allows your user to search in your dropdown on the server side. This is excellent for a large number of records. 

The callback you create will fire whenever a user searches in your dropdown box.

<<< @/sandbox/fields/select.go#search-results-using{go}

<<< @/sandbox/fields/select.go#search-cities{go}

<IridiumDemo id="select-search" :min-height="420" />

## Search Results Using Unordered
*[OptionLabelFromValue](#option-label-from-value) is required when using this method*

If you do not care about the ordering of elements, you can also use the unordered method variant. <Tooltip text="More.." tip="Golang does not respect insertion order in maps, so for ordered elements you need to use or satisfy our ordered collection struct/interface. If you don't care about order, you can use our 'Unordered' functions. <a href='../../../other/collections/ordered_map'>See more here</a>"/>

<<< @/sandbox/fields/select.go#search-results-using-unordered{go}

## Option Label From Value
`OptionLabelFromValue` is a method that is **required** for any `SearchResultsUsing` method and your DefaultValue method.

Iridium needs you to specify how to find the label for any option. This is not required when using an `Options` method as you already provide all the required labels.

<<< @/sandbox/fields/select.go#option-label-from-value{go}

In the example above, you can see we map a user's ID to a user's name. Therefore the options for your dropdown have a key of User Ids, and labels of User Names.

## Remote Search Debounce
You can specify the search debounce when performing a remote search as so:

::: code-group
<<< @/sandbox/fields/select.go#remote-search-debounce{go} [static]
<<< @/sandbox/fields/select.go#remote-search-debounce-fn{go} [callback]
:::


## Native
By default, Iridium renders a custom, styled, dropdown as part of your views.

If you'd rather render your browser's native dropdown, you can do so as follows:

<<< @/sandbox/fields/select.go#native{go}

<IridiumDemo id="select-native" />
