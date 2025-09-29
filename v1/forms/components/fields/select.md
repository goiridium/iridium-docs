# Select
Iridium provides a basic select component to allow your users to search through and select from a list of elements. <Tooltip text="What's coming?" tip="We'll be expanding the select's options soon, with live searching from the component itself. Right now, options are all preloaded"/>

You can create a select option simply using 

```go
FormSelect("cities")
```

## Map Ordering
:::info Unsorted Maps
Go does not provide a built-in data structure for maintaining insertion order into maps.

Iridium has it's own [ordered_map](https://github.com/iridiumgo/iridium/blob/main/core/collections/interfaces.go) collection to solve this issue. This means you're required to use or satisfy our `ordered_map` struct/interface, to populate a list of dropdown items with a particular order. If you don't care about order, you can pass in a simple `map[string]string` as well.
:::

### Creating an ordered map
Singularly create your ordered map:
```go
import "github.com/iridiumgo/iridium/core/collections"

myOrderedMap := collections.NewOrderedMap[string,string]()
myOrderedMap.Set("toronto", "Toronto")
// ... add more if desired
```

Bulk insert ordered map (also supports spreading):
```go
import "github.com/iridiumgo/iridium/core/collections"

pairs := []collections.Pair[string,string]{
	{Key: "toronto", Value: "The 6ix"},
	{Key: "vancouver", Value: "Vancity"},
	{Key: "montreal", Value: "Sin City"},
    {Key: "calgary", Value: "Cowtown"},
}

myOrderedMap := collections.NewOrderedMapFromPairs(pairs)
```

## Options
To set an ordered list of options, you can use the following methods:

```go
// static
FormSelect("cities").
    Options(myOrderedMap) // <- look up a section on how to create

// callback
FormSelect("cities").
    OptionsFn(
        func(ctx FieldContext) collections.IOrderedMap {
            // This is alow a great spot to access your database
            // or a model from the `ctx` variable to set your options!
            om := collections.NewOrderedMap[string,string]()
            om.Set("toronto", "Toronto")
            return om
        }
    )
```

## Options Random
As discussed above, you are able to provide a basic `map[string]string` if the order of elements is no concern: <Tooltip tip="We simply wrap your map in our own ordered collection in a random sequence behind the scenes."/>

```go
// static
FormSelect("cities").
    OptionsRandom(map[string]string{"toronto", "Toronto"})

// callback
FormSelect("cities").
    OptionsRandomFn(
        func (ctx FieldContext) map[string]string {
            return map[string]string{"toronto", "Toronto"}
        }
    )
```