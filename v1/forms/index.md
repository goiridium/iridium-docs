# Forms

Iridium's Forms allow you to use a DSL to define different form elements, how they appear, interact, hydrate, etc.

## Form Generation
Iridium statically types form elements for you based on the underlying struct you define them for. For example, a form based on a `User` struct will define a TextInput, Grid, Section, etc. with `User` as their generic type.

This can produce a verbose DSL that is ugly to look at, hence why iridium bundles in code generators for your resources to smooth over some visual noise when creating forms. The generated files are placed next to the file you create your form with the same name + a suffix of `_iridium`

### Example
Simple text area definition before generation 
```go
// form.go
components.NewTextAreaResolvable[models.User]("text-area").
    Live().
    AfterStateUpdated(
        func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
            ctx.Set("name", state[0])
            return state, nil
        }
    ),
```

After type generation
```go
// form.go
FormTextArea("text-area").
    Live().
    AfterStateUpdated(
        func(state []string, ctx FieldContext) ([]string, error) {
            ctx.Set("name", state[0])
            return state, nil
        },
    ),
```
```go
// form_iridium.go
type FieldContext = *context.FieldContext[models.User]

func FormTextArea(name string) *components.TextAreaResolvable[models.User] {
	return components.NewTextAreaResolvable[models.User](name)
}
//... More aliases.
```

::: info Note
Iridium's documentation operates on the assumption you are generating type aliases for your forms, resources, tables, etc.

You DO NOT have to generate these type aliases for Iridium to function. This is a nice to have. If you prefer to use the more verbose definitions, you are free to do so.
:::