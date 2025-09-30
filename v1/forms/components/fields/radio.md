# Radio
The radio component allows users to select option(s) from a predefined list.


## Map Ordering
:::info Unsorted Maps
Go does not provide a built-in data structure for maintaining insertion order into maps.

Iridium has it's own [ordered_map](https://github.com/iridiumgo/iridium/blob/main/core/collections/interfaces.go) collection to solve this issue. This means you're required to use or satisfy our `ordered_map` struct/interface, to populate a list of radio options with a particular order. If you don't care about order, you can pass in a simple `map[string]string` as well.
:::

