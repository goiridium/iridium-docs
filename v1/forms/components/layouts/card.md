# Card
Cards are a layout option that encloses your form components inside a bordered area.

You can create a card as so:
```go
FormCard("user_details")
```

## Title
You can specify the label displayed for the card as so:

```go
// static
FormCard("user_details").
    Label("User Details")

// callback
FormCard("user_details").
    LabelFn(
        func (ctx FieldContext) string {
            return "User Details"
        }
    )
```

## Description
You can specify the description for the card as so:

```go
// static
FormCard("user_details").
    Description("Your details")

// callback
FormCard("user_details")
    DescriptionFn(
        func (ctx FieldContext) string {
            if model, err := ctx.GetModel(); err == nil {
                return "Details for " + model.Name
            }
            return "Your details"
      })
```

## Lateral
The `Lateral` option wil re-orient your card to a horizontal look where the description and title are situated to the left, and the content to the right, instead of the default top->down orientation.
On small screens, the card will revert to a top-down orientation automatically


```go
// static
FormCard("card").
    Lateral()

// dynamic
FormCard("card").
    LateralFn(
        func (ctx FieldContext) bool {
            return true
        })
```

## No Header
You can remove the card's header entirely as so:

```go
// static
FormCard("card").
    NoHeader()

// dynamic
FormCard("card").
    NoHeaderFn(
        func (ctx FieldContext) bool {
            return true
        })
```

## Collapsable
You can allow your card to be collapsable as so:

```go
// static
FormCard("card").
    Collapsable()

// callback
FormCard("card").
    CollapsableFn(
        func (ctx FieldContext) bool {
            return false
        })
```

## Start Collapsed
When [Collapsable](#collapsable) is enabled, you can choose whether your card starts collapsed as so:

```go
// static
FormCard("card").
    StartCollapsed()

// callback
FormCard("card").
    StartCollapsedFn(
        func (ctx FieldContext) bool {
            return false
        })
```

## Collapse Duration
When [Collapsable](#collapsable) is enabled, you can choose how long the collapsing animation takes in milliseconds as so:

```go
// static
FormCard("card").
    CollapseDurationMs(500) // 500 ms is the default collapse duration

// callback
FormCard("card").
    CollapseDurationMsFn(
        func (ctx FieldContext) int {
            return 1500 // 1.5 seconds
        })
```

This is powered by alpine's [collapse plugin](https://alpinejs.dev/plugins/collapse)

## Minimum Collapse Height
When [Collapsable](#collapsable) is enabled, you can use choose the minimum height of your section in pixels as so:

```go
// static
FormCard("card").
    CollapseMinPx(30) // 0px is the def

// callback
FormCard("card").
    CollapseMinPxFn(
        func (ctx FieldContext) int {
            return 245 
        })
```

Zero pixels is the default (in other words, it completely hides your section as its default behaviour).

This is powered by alpine's [collapse plugin](https://alpinejs.dev/plugins/collapse)