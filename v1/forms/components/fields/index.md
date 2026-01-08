# Fields
Fields are the specific components that allow you define & set values for different elements.

Iridium includes the following for you:
* [Text](./text.md)
* [Select](./select.md) 
* [Date Time](time.md)
* [Radio](./radio.md)
* [Range](./range.md)
* [Switch](./switch.md)
* [Text Area](./text_area.md)
* [File Upload](./file_upload.md)
* [Custom](./custom.md)

# Common Functions
Components share a set of similar functions that can be applied to any one. 

## Required
An alias for the `RuleRequired` as part of our [validation](../../validation.md) section.

Will add the `Required` rule to your component, which requires a non-empty string to pass validation. This will also mark your field with a red asteriks.
```go
TextInput("name").Required()
```

You can customize the `required` status using a callback
```go
TextInput("name").
    RequiredFn(
        func(ctx FieldContext) bool {
            return false
        }
    )
```

## Label
Set the label of your component. 

Labels automatically convert the first letter of words to uppercase and add spaces where underscores are. For example, `last_name` is auto converted to the label `Last Name`

```go
TextInput("name").Label("Name")
```

You can customize the label using a callback.
```go
TextInput("name").
    LabelFn(
        func(ctx FieldContext) string {
            return "name"
        }
    )   
```

## Default Value
Set the default value of your component when the form is *hydrated*.

```go
TextInput("name").DefaultVal("Joe Smith")
```

You can customize the default value using a callback.

```go
TextInput("name").
    DefaultValFn(
        func (ctx FieldContext) string {
            return "Harry smith"
        }
    )
```

## Disable
The disable method will disable your input & prevent users from entering values.

:::warning 
`Disable` is front-end validation. It simply adds the `disabled` html element to your `<input/>`.

A skilled user can absolutely sidestep this & submit a value. Please remember to add the [Prohibited](../../validation.md) rule to enforce this item is not edited on the server side. 
:::

```go
TextInput("name").Disable()
```

You can customize the disabled state with a callback
```go
TextInput("name").
    DisabledFn( 
        func(ctx FieldContext) bool {
            return false
        }
    )
```

## Attributes
*Please see our [attributes](../../../advanced/attributes.md) section for additional details.*

Apply any number of attributes to your `<input/>` tag using the `Attributes` or `AttributesFn` method on your component.

### Example
Here I am making the input log the word `hello` whenever it is clicked using [Alpine.js](https://alpinejs.dev/).

```go
TextInput("name").
    Attributes(map[string]any{
        "@click": "console.log('hello')",
    })
```

You can customize the attributes of the item with a callback
```go
TextInput("name").
    AttributesFn(func (ctx FieldContext) map[string]any {
        if ctx.HasModel() {
            return map[string]any {
                "disabled": true,
            }
        } else {
            return map[string]any {
                "disabled": false, // Could also be removed.
            }
        }
    })
```

## Column Span 
Each form component is placed inside a tailwind grid. You're able to define how many columns your component takes up with the `ColumnSpan`, `ColumnSpanFn`, `ColumnSpanFixed`, `ColumnSpanFixedFn`, & `ColumnSpanFull` or `ColumnSpanFullFn`


### Fixed size
```go
// static definition
TextInput("name").ColumnSpanFixed(2)

// callback defintion
TextInput("name").
    ColumnSpanFixedFn(func (ctx FieldContext) int {
        return 2;
    })
```

### Dynamic size
You can customize the sizing of your elements by providing a map of columns to your component. This allows tailwind to natively resize your component based on your user's view port. Our tailwind config supports up to columns sizes of 12.

:::info
The column span applies tailwinds' `col-span-X` attribute to a containing div for your element. Each `col-span-X` divs need a containing div with a `grid-cols-X` method in order to render properly. [Tailwind reference](https://tailwindcss.com/docs/grid-column)

Iridium forms default to a 2 grid columns setup. To change this grid size, please see our [form](../../../forms/index.md) documentation.
:::

```go
TextInput("name").
    ColumnSpan(map[string]int{
        "xs": 2,
        "sm": 3,
        "md": 4,
        "lg": 5,
        "xl": 6,
    })

// callback function
TextInput("name").
    ColumSpanFn(func (ctx FieldContext) map[string]int {
        return map[string]int {
            "xs": 2,
            "sm": 3,
            "md": 4,
            "lg": 5,
            "xl": 6,
        }
    })
```

This will apply the relevant tailwind column sizes as so `col-span-2 sm:col-span-3` and so forth to your components grid div.

### Full Size
You can easily expand your components to take an entire grid row using `ColumnSpanFull` or `ColumnSpanFullFn`

```go
// fixed
FormInput("name").
    ColumnSpanFull() // sets full span to `true`

// callback
FormInput("name").
    ColumnSpanFullFn(func (ctx FieldContext) bool{
        return true;
    })
```

`ColumnSpanFull` ignores any other column span methods. If you dynamically set the `ColumnSpanFull` to false, you can still define the span using any other method in this section.