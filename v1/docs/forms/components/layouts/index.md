# Layouts
Layouts allow you to group form elements into a defined area in your form. This can be for organization/display purposes or for representing
model relationships cleanly.

Iridium has 4 built-in form layouts
* [Grid](./grid.md)
* [Card](./card.md)
* [FieldSet](./fieldset.md)
* [Tabs](./tabs.md)
* [Repeater](./repeater.md)

Additionally, layouts can be nested within each-other for multiple layers of grouping.

----
# Common methods
All layouts share the same common methods.

## Schema
The schema method allows you to pass in [components](../../index.md#form-components) (which are fields or layouts) to be rendered inside your chosen layout. You can nest components infinitely if you'd like.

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

## SchemaColumnsFixed
You can set a fixed number of columns for your layout's internal grid as so:

```go
// static
FormGrid("grid").
    SchemaColumnsFixed(3)

// callback
FormGrid("grid").
    SchemaColumnsFixedFn(
        func (ctx FieldContext) int {
            return 3
        })
```

## SchemaColumns
You can allow your layout's columns to dynamically change with the view port as so:

```go
// static
FormGrid("grid").
    SchemaColumns(map[string]int{
        "xs": 1,
        "sm": 2,
        "lg": 4,
    })
    
// callback
FormGrid("grid").
    SchemaColumnsFn(
        func (ctx FieldContext) map[string]int {
            return map[string]int{
                "xs": 1,
                "lg: 6,
            }
        })
```

These breakpoints are based off [tailwind's grid column span breakpoints](https://tailwindcss.com/docs/grid-column). 

## Fixed Columns
You can set a fixed number of columns that your layout will take up within whatever schema it resides as so:

```go
// static
FormGrid("grid").
    ColumnsFixed(2)

// callback
FormGrid("grid").
    ColumnsFixedFn(
        func (ctx FieldContext) int {
            return 2
        })
```

## ColumnSpan
You can allow your layout to dynamically change the number of columns it takes up within what schema it resides as so:

```go
// static
FormGrid("grid").
    ColumnSpan(map[string]int{
        "xs": 1,
        "md": 3,
    })

// callback
FormGrid("grid").
    ColumnSpanFn(
        func (ctx FieldContext) map[string]int {
            return map[string]int{
                "md": 3,
                "xl" 6,
            }
        })
```

These breakpoints are based off [tailwind's grid column span breakpoints](https://tailwindcss.com/docs/grid-column).


## ColumnSpanFull
You can set your layout to take up an entire row of its surrounding schema as so:

```go
// static
FormGrid("grid").
    ColumnSpanFull()

// callback
FormGrid("grid").
    ColumnSpanFullFn(
        func (ctx FieldContext) bool {
            return true
        })
```

## Hidden
`Hidden` will hide your layout from the form. 

*Hidden does NOT apply a `hidden` attribute to your component, it prevents it from rendering entirely.*

```go
// static
FormGrid("grid").
    Hidden()
    
// callback
FormGrid("grid").
    HiddenFn(
        func (ctx FieldContext) bool {
            return true
        })
```

## Visible
`Visible` will show your layout on the form. By default, all components are visible. It is the inverse of [Hidden](#hidden).

```go
// static
FormGrid("Name").
    Visible()
    
// static with var
FormGrid("Name").
    Visible(false)
    
// callback
FormGrid("Name").
    VisibleFn(func(ctx *ctxPage.Field[T]) bool {
        return true
    })
```

## Attributes
You can apply any number of arbitrary attributes to your layout's main container as so:

```go
// static
FormGrid("grid").
    Attributes(map[string]any{
        "@click": "console.log('Hello Iridium!')",
    })

// callback
FormGrid("grid").
    AttributesFn(
        func (ctx FieldContext) map[string]any {
            return map[string]any{
                "@click": "console.log('Hello Iridium!'),
            }
        })
```

Learn more about [attributes](../../../advanced/attributes.md). 