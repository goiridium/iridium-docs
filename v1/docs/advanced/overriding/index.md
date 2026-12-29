# Overriding Introduction
Overriding lets you replace how Iridium turns your components into HTML. Every component goes through Iridium's **bootstrap registry**, a table (behind the `bootstrap` package) of the functions that build each component. Overriding means registering your own function under the same key, so Iridium calls yours instead.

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
    LabelStr tools.Resolvable[*ctxform.Field[T], string]
    // ...
}
```

`tools.Resolvable` holds either a static string, or a callback that returns one when given the field's context (`*ctxform.Field[T]`). <Tooltip text="Why LabelStr not just Label?" tip="Go doesn't allow a field and a method with the same name. Most code calls the Label method rather than reading the field, so the method got the shorter name."/>

:::info Are a FormInput and InputResolvable[T] different?
No, `FormInput` is a function from your [generated aliases](../../getting-started/code_gen.md) that returns a `*fields.InputResolvable[T]` for your model.
:::

### Resolvable to concrete
When a request comes in, Iridium builds a context for it (for a form field, a `*ctxform.Field[T]` holding the request, the record, the form's state, ...), and passes it to a **resolver** that runs your callbacks and produces the *concrete* variant.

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

## The registry
Each of those steps is a function stored in the bootstrap registry, so each is overridable:

1. A **context factory** builds a context from the request, for a *resolvable* variant (`extend.RegisterContextFactory`, from `bootstrap/extend`).
2. A **resolver** turns the resolvable into a *concrete* variant, using that context (registered with `extend.RegisterContextResolver`, overridden with `bootstrap.OverrideResolver`).
3. A **view** turns the concrete into a `templ.Component` (`bootstrap.RegisterNamedView`, overridden with `bootstrap.OverrideView`).

Every entry is keyed by a name **and** the Go types of its function:

| Registration | Override | Key |
|---|---|---|
| `RegisterContextFactory[T, C]` | | name, resolvable type `T`, context type `C` |
| `RegisterContextResolver[T, M, C]` | `OverrideResolver[T, M, C]` | name, resolvable type `T`, context type `C` (it returns concrete `M`) |
| `RegisterNamedView[M]` | `OverrideView[M]` | name, concrete type `M` |
| `RegisterStaticView` | `OverrideStaticView` | name only |

The names are constants in `bootstrap/resolvers` and `bootstrap/views`. Because the types are part of the key, one name serves every model: the input resolver for `*fields.InputResolvable[User]` and the one for `*fields.InputResolvable[Post]` are two entries. It also means a function with a slightly different type (an interface where Iridium uses a pointer type or the reverse, another context) is a separate entry that nothing ever looks up. A type that is neither a pointer nor an interface panics when you register it.

For a view, the compiler tells you: its name knows the type it renders (`views.FormInput` is a `views.Name[*fields.InputConcrete]`), so a function for another type doesn't compile. It can't check a resolver, or the view of a column or a tab filter, which [take your model in their type](./component_views.md#table-column-views).

Iridium walks the steps with its registry's `Resolve*` functions, which are internal to it. A package that adds a component of its own walks them with the `Must*` versions in `bootstrap/extend`. A form does this for each of its inputs:

<<< @/sandbox/advanced/pipeline.go#by-hand{go}

| Function | Does |
|---|---|
| `extend.MustResolveConcreteWithContext` | Step 2, with a context you already have |
| `extend.MustResolveConcreteWithRequest` | Steps 1 and 2 |
| `extend.MustResolveTypedView` | Step 3 |
| `extend.MustResolveComponentFromResolvableWithRequest` | All three |
| `bootstrap.ResolveConcreteWithRequest` | Steps 1 and 2, returning the error (for your tests) |

### When something fails
Each `Resolve*` function returns an error: nothing registered under the key, a nil context or concrete, or your function's own error. Iridium's pages and forms use them, and answer the request with an error.

The `Must*` versions (`extend.MustResolveConcreteWithContext`, `extend.MustResolveTypedView`, ...) log the error instead. A `Must` concrete is then `nil` (check it before using it), and a `Must` component is a small inline "rendering error" component, so the rest of the page still renders. Most components render through these: if a piece of your page shows a rendering error, Iridium's log says which key was missing.

So when a resolver of yours returns an error, what your users see depends on the component:
* **A form field, a display field or a column**: the request fails, as it does for a [callback's error](../../getting-started/concepts.md). A page load gets the error page, anything else an error toast, and your log names the field or column: `page "/people/{id}/edit" failed: Email: its resolver failed`.
* **A table's cell**: the rendering error shows in that cell.
* **An action**: its button is left out.
* **A [widget](../../widgets/index.md)**: the rendering error shows in its place, and the rest of the page is fine.

## What you can override

| What | Overridden with | Read more |
|---|---|---|
| The view a concrete component renders with | `bootstrap.OverrideView` | [Component views](./component_views.md) |
| The form a single form page renders in | `PanelFormPage.ViewFn` | [Component views](./component_views.md#a-single-form-page) |
| Hooks (empty slots in the layout), error pages, theme & sidebar switchers | `bootstrap.OverrideStaticView` | [Static views](./static_views.md) |
| How a resolvable becomes a concrete, and the context it gets | `bootstrap.OverrideResolver`, `extend.RegisterContextFactory` | [Resolvers](./resolvers.md) |

## Where to register
The registry is global: an override applies to every panel in your app. Register your overrides once, at startup: from `main`, or an `init` in one of your packages.

Overrides are kept apart from Iridium's own registrations, and checked first, so an override wins whenever you make it. That matters because Iridium registers some of its own lazily: a model's column and tab filter views the first time one renders, a field type's resolver the first time a field of that type is built. A plain `Register...` call is a registration like Iridium's, and the last one under a key wins: one made too early is silently replaced.

`bootstrap.ViewFor`, `StaticViewFor` and `ResolverFor` return the view or resolver an override replaces (Iridium's, or whatever was registered under the key), so your override can wrap it. Call them inside your override, when it runs: some are only registered once they're first needed. An override of the same key made later replaces yours.

:::tip Only some components
An override replaces the view for every component of that type. To change just some of them, check something on the concrete (like an attribute you set) or in the request's context (like the panel), and hand the rest to the view you replaced. Both [component views](./component_views.md) and [static views](./static_views.md) show how.
:::

## Optional advanced reading
Please do not consider this page an exhaustive introduction to Iridium's rendering pipeline. To fully understand how a particular component renders, read its source.

For example, while it's true most components have a three-step journey, some, like the `Table`, take more steps due to their complex nature (it resolves its columns, filters and actions, each through the pipeline, while it resolves itself). And internally, to keep things orthogonal, views often receive an interface rather than a concrete type.

::: details Other exceptions to the three steps
1. To prevent every single form element on the page from building the same context over & over (which would all have the same state), fields are given a context built by their form. So you can't define how the context of a single field is built.
2. Some content just has no resolvable variant, like the root template that defines your base HTML document (scripts, CSS, meta tags, ...). It isn't in the registry at all: use [hooks](./static_views.md), [assets](../../customization/assets.md) and your [config](../../getting-started/global_config.md) to change it.
3. Some other content is completely static, like the theme switcher button in the header. You can override these as [static views](./static_views.md), but with no concrete or resolvable variants, you're just swapping the templ component.
:::

Most apps never need more than overriding views. If yours does, the tools are there, but past a certain point it's worth asking whether forking Iridium would be simpler.
