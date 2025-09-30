# Radio
The radio component allows users to select option(s) from a predefined list.


## Map Ordering
:::info Unsorted Maps
Go does not provide a built-in data structure for maintaining insertion order into maps.

Iridium has it's own [ordered_map](https://github.com/iridiumgo/iridium/blob/main/core/collections/interfaces.go) collection to solve this issue. This means you're required to use or satisfy our `ordered_map` struct/interface, to populate a list of radio options with a particular order. If you don't care about order, you can pass in a simple `map[string]string` as well.
:::

## Options
You can specify your radio options via:

```go
// static
FormRadio("beverages").
    Options(beveragesMap())

// callback
FormRadio("beverages").
    OptionsFn(
        func(ctx FieldContext) collections.IOrderedMap[string,string] {
            return beveragesMap()
        }
    )

// Example of creating an in order map
func beveragesMap() collections.IOrderedMap[string, string]{
    pairs := []collections.Pair[string, string]{
        {Key: "coffee", Value: "Coffee"},
        {Key: "tea", Value: "tea"},
        {Key: "kombucha", Value: "Kombucha"},
    }
    return collections.NewOrderedMapFromPairs(pairs)
}

```

## Options Random
If you don't care about order, you can also provide a `map[string]string` for your options

```go
// static
FormRadio("beverages").
    OptionsRandom(map[string]string{
        "coffee": "Coffee",
        "tea" : "Tea",
        "kombucha": "Kombucha",
    })

// callback
FormRadio("beverages").
    OptionsRandomFn(
        func(ctx FieldContext) map[string]string {
            return map[string]string{
                "coffee": "Coffee",
                "tea" : "Tea",
                "kombucha": "Kombucha",
            }
        }
    )
```