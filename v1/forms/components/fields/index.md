# Fields
Fields are the specific components that allow you define & set values for different elements.

Iridium includes the following for you:
* [Text](./text.md)
* [Select](./select.md) 
* [Date Time](./date_time.md)
* [Radio](./radio.md)
* [Slider](./slider.md)
* [Text Area](./text_area.md)
* [File Upload](./file_upload.md)

## Common Functions
Components share a set of similar functions that can be applied to any one. 

### Required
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

### Label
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

### Default Value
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

### Disable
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

### Attributes
Please see our attributes section for additional details.

Add any number of attributes to your `<input/>` tag.

#### Example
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