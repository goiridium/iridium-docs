# Custom Field
You can provide your own custom templ component as a field apart of your form. This does not have to be a traditional form element with a `<input/>`, it can be anything you need within your form. If you want to create a custom element that works similarly to other form elements, with the same hooks, that is possible as well.

You can create a custom field as so:
```go
FormCustom("my-custom-field")
```
:::tip Creating your component
It's best to freshen up on [templ's documentation](https://templ.guide/core-concepts/components) for how to create a custom component.

Here, for the purposes of illustration, we're using templ component functions to inline our custom components. We [recommend](../../../getting-started/best_practices.md) for larger component, placing them in their own area in your project with a dedicated `.templ` file.
:::

## Component
The component method allows you to provide a single `.templ` component to be rendered as a field on your form.

```go
// Iridium has it's own `context` package, so please be mindful of collisions.
// You can alias either one to avoid this.
import netCtx "context"

FormCustom("custom").
    Component(
        templ.ComponentFunc(
            func(netCtx netCtx.Context, w io.Writer) error {
                _, err := io.WriteString(
                    w, "<span>Hey! This is a custom field!</span>",
                )
                return err
            },
        ),
    )

```

## Component Callback
The `ComponentFn` method allows you to customize what templ component gets rendered based on the current request. You'll be provided the current form context, and can return the appropriate component based on your callback method

```go
// Iridium has it's own `context` package, so please be mindful of collisions.
// You can alias either one to avoid this.
import netCtx "context"

FormCustom("Custom").
    ComponentFn(
        func(ctx *FieldContext) templ.Component {
            return templ.ComponentFunc(
                func(netContext netContext.Context, w io.Writer) error {
                    name := "Default"
                    if val, err := ctx.GetModel; err != nil {
                        name = val
                    }
                    
                    _, err := io.WriteString(
                        w, fmt.Sprintf(`
                            <button class="btn btn-destructive">%s</button>
                        `, name),
                    )
                    return err
                },
            )
        },
    ),

```

## Your input tag
:::info
This is optional, and only required if you want your custom form field to actualy behave like a legitimate form field.
:::