# Overriding Introduction
Overriding lets you replace how Iridium turns your components into HTML. Every component goes through Iridium's **bootstrap registry**, a table (in the `bootstrap` package) of the functions that build each component. Overriding means registering your own function under the same key, so Iridium calls yours instead.

We recommend giving the [variants](#variants) section a quick read before progressing.

## Variants
A *variant* is just the term Iridium uses to describe the **state** of a component at different points in its rendering journey. There are three typical variants:

* Resolvable
* Concrete
* View

### Resolvable
A *resolvable* is the entry point to most of Iridium's components. It's a representation of some state that needs to be *resolved* at runtime.

A `FormInput` field on your form is a typical example. You can give it static state, like a label, through its `Label` method, or a callback (`LabelFn`) that uses the current request to decide the label:

<<< @/sandbox/advanced/pipeline.go#label{go}

Behind the scenes, `Label` and `LabelFn` set the same field, either as a static value or as a callback:

```go
type BaseFieldResolvable[T core.Model] struct {
    LabelStr tools.Resolvable[*ctxForm.Field[T], string]
    // ...
}
```

`tools.Resolvable` holds either a static string, or a callback that returns one when given the field's context (`*ctxForm.Field[T]`). <Tooltip text="Why LabelStr not just Label?" tip="Simple Go limitation unfortunately. Fields & methods can't have the same name. Most users call the Label method, not interact with the field, so the shortest name was left to the method"/>

:::info Are a FormInput and InputResolvable[T, Val] different?
No, `FormInput` is a function from your [generated aliases](../../getting-started/code_gen.md) that returns a `*components.InputResolvable[T, string]` for your model.
:::

### Resolvable to concrete
When a request comes in, Iridium builds a context for it (for a form field, a `*ctxForm.Field[T]` holding the request, the record, the form's state, ...), and passes it to a **resolver** that runs your callbacks and produces the *concrete* variant.

### Concrete
The concrete variant is your component with everything resolved for the current request: plain values, no callbacks.

```go
type BaseFieldConcrete struct {
    LabelStr string
    // ...
}
```

:::tip
Concrete variants can live on their own. You can build them directly to borrow our components in your own custom pages, see [using our components](../../customization/using_our_components.md).
:::

### Concrete to view
Finally the concrete is handed to a **view**: a function, registered for the concrete's type under a view name, that returns the `templ.Component` that gets rendered. This is Iridium's default for inputs:

<<< @/sandbox/advanced/pipeline.go#default-view{go}

If you're looking to do some overriding, you're almost certainly interested in this step. [Skip to view overriding here!](./component_views.md)

## What you can override

| What | Registered with | Read more |
|---|---|---|
| The view a concrete component renders with | `bootstrap.RegisterNamedView` | [Component views](./component_views.md) |
| The form a single form page renders in | `PanelFormPage.View` | [Component views](./component_views.md#a-single-form-page) |
| Hooks (empty slots in the layout), error pages, theme & sidebar switchers | `bootstrap.RegisterStaticView` | [Static views](./static_views.md) |
| How a resolvable becomes a concrete, and the context it gets | `bootstrap.RegisterContextResolver`, `bootstrap.RegisterContextFactory` | [Resolvers](./resolvers.md) |

## Where to register
The registry is global: an override applies to every panel in your app, and the last registration under a key wins. So register your overrides once, at startup, **after Iridium has registered its own**:

* Iridium registers its default views in an `init` function of `github.com/goiridium/iridium/core/iridium`, which your `main` package imports. Anything you register from `main` (before you serve) runs after it.
  An `init` in one of your own packages may run *before* Iridium's, unless that package imports `core/iridium` itself, and Iridium's default would then replace your override.
* The views of tables, columns, tab filters and table widgets are registered per model, when the model is: in your generated alias file's `init` (`batch.RegisterUserType[T]()`), or when you build a table page.
* Resolvers are registered the first time a component of that type is built, see [resolvers](./resolvers.md#when-to-register).

:::tip Only some components
An override replaces the view for every component of that type. To change just some of them, check something on the concrete (like an attribute you set) or in the request's context (like the panel), and fall back to Iridium's own view for the rest. Both [component views](./component_views.md) and [static views](./static_views.md) show how.
:::

## Optional advanced reading
Please do not consider this page an exhaustive introduction to Iridium's rendering pipeline. For the details of the registry (how its keys work, and what happens when something is missing), see [the resolution pipeline](../resolution_pipeline.md). To fully understand how a particular component renders, read its source.

For example, while it's true most components have a three-step journey, some, like the `Table`, take more steps due to their complex nature. And internally, to keep things orthogonal, views often receive an interface rather than a concrete type.

The good news is, it's very unlikely you'll need to do anything more than change your views! If you need more, the tools are there,
but we recommend you question, if at a certain point, you just need to fork our repository. That is your choice :)
