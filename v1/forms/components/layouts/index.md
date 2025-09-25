# Layouts
Layouts allow you to organize form components into different areas. 

Iridium has 3 built-in form layouts
* [Grid](./grid.md)
* [Cards](./card.md)
* [Tabs](./tabs.md)

*Layout names must be unique to your form*

----
# Common methods
All layouts share the same common methods.

## Schema
The schema method allows you to pass in components or layouts to be rendered inside of your chosen layout. You can nest components infinitely if you'd like.

```go
FormInput("age"), // input on root form
FormGrid("my-grid"). // grid layout
    Schema(
        FormInput("name"), // name input inside "my-grid"
        FormCard("my-inner-card"). // a form card layout inside "my-grid"
            Schema(
                // a form input inside "my-inner-card" inside "my-grid"
                FormInput("last-name") 
            ),
        FormSwitch("developer"), // a switch inside "my-grid"
    ),
```

## GridColumns
The GridColumns method defines how many tailwind columns your content grid will have. Each layout has a containing grid which your components are rendered into.

### Static Columns
You can set a static amount of columns using the `GridColumnsFixed` or `GridColumnsFixedFn` methods.
```go
// fixed
FormGrid("my-grid").
    GridColumnsFixed(2)

// callback
FormGrid("my-grid").
    GridColumnsFixed(func (ctx FieldContext) int{
        return 2
    }),
```

### Dynamic Columns
You can allow tailwind to change the number of columns in your container grid based on the viewport size

```go
// fixed
FormGrid("my-grid").
    GridColumns(map[string]int{
        "xs": 2,
        "sm": 3,
        "md": 4,
        "lg": 5,
        "xl": 6,
    })

// callback
FormGrid("my-grid").
    GridColumnsFn(func (ctx FieldContext) map[string]int{
        return map[string]int{
            "xs": 2,
            "sm": 3,
            "md": 4,
            "lg": 5,
            "xl": 6,
        }
    })
```