# Cards
Cards are a layout option that encloses your form components inside a bordered area

You can create a card as so:
```go
FormCard("user_details")
```

## Title
You can specify the title displayed for the card as so:

```go
// static
FormCard("user_details").
    Title("User Details")

// callback
FormCard("user_details").
    TitleFn(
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
      }
    )
```