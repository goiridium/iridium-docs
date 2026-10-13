# Ordered Map
Go's maps have no order: ranging over one gives you its keys in a different order every time. Where order matters, like the options of a [select](../../forms/components/fields/select.md#options) or the tabs of a [tab filter](../../tables/filters/tabs.md), Iridium uses its own ordered map, from `github.com/goiridium/iridium/core/collections`.

It works like a map, but remembers the order its keys were first added in.

## Building one
<<< @/sandbox/customization/ordered_map.go#build{go}

`Set` adds a key at the end, or updates the value of a key that's already there without moving it. `NewOrderedMapFromVPairs` takes the pairs as arguments, as above, `NewOrderedMapFromPairs` a slice of them, and `NewOrderedMapWithCapacity(n)` pre-sizes an empty one.

The [generated aliases](../../getting-started/code_gen.md#pair) give you `Pair` as shorthand for `collections.Pair[string, string]`, so in a package with aliases you can write `Pair{Key: "red", Value: "Red"}`.

## Reading it
<<< @/sandbox/customization/ordered_map.go#read{go}

`Keys`, `Values` and `Items` all return copies in insertion order. `DeepCopy` returns an independent copy of the whole map.

## Using it
Methods that take ordered data accept one directly, for example a select's `OptionsOrderedMap`:

<<< @/sandbox/customization/ordered_map.go#use{go}

These take the `collections.IOrderedMap[K, V]` interface, so you can also pass your own type implementing it (`Set`, `Get`, `Delete`, `Keys`, `Values`, `Items`, `Len` and `DeepCopy`, keeping insertion order).

:::info
An `OrderedMap` isn't safe for concurrent use: build it, then hand it over, rather than changing it while requests read it.
:::
