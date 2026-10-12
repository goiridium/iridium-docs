# Resolution Pipeline
::: warning Note
This documentation is completely optional. You can easily override your components without understanding our resolution pipeline. We recommend going [there first](./overriding/index.md).

If you need a small tweak, perhaps a simple [attribute](./attributes.md) will suit you better.

Once/If you get into a deeper layer of customization, understanding the pipeline can help you change Iridium to fit your requirements.
:::

Iridium uses a structured way to inject the current request into your resource, form, table, etc. definitions at runtime, to eventually produce a final templ component that can be rendered to the front-end.

This is what allows you to, for example, change the label of a text input with the `LabelFn` callback:

<<< @/sandbox/advanced/pipeline.go#label{go}

Behind the scenes, Iridium registers how to build the context (`FieldContext`, a `*ctxForm.Field[T]`) for your model, builds it for each request, and passes it to your callbacks.
Since the context is typed with your model, you get full type support on things like `ctx.Model`.

## Three stages
Form fields, table columns, etc. go through three stages to be rendered. Each stage is a function stored in the bootstrap registry, so each is overridable:

1. A **context factory** builds a context from the request, for a *resolvable* variant (`bootstrap.RegisterContextFactory`).
2. A **resolver** turns the resolvable into a *concrete* variant, using that context (`bootstrap.RegisterContextResolver`).
3. A **view** turns the concrete into a `templ.Component` (`bootstrap.RegisterNamedView`).

End users mostly interact with the resolvable variants of components, like the `FormInput` whose type is actually `*components.InputResolvable[T, string]`. That is where you define static values for your label, or a callback that decides the label at runtime.

## The registry
Every entry is keyed by a name **and** the Go types of its function:

| Registration | Key |
|---|---|
| `RegisterContextFactory[T, C]` | name, resolvable type `T`, context type `C` |
| `RegisterContextResolver[T, M, C]` | name, resolvable type `T`, context type `C` (it returns concrete `M`) |
| `RegisterNamedView[M]` | name, concrete type `M` |
| `RegisterStaticView` | name only |

The names are constants in `bootstrap/resolvers` and `bootstrap/views`. Because the types are part of the key, one name serves every model: the input resolver for `*components.InputResolvable[User, string]` and the one for `*components.InputResolvable[Post, string]` are two entries. It also means a function with a slightly different type (a value instead of a pointer, another context) is a separate entry that nothing ever looks up.

Iridium walks the stages with the matching `Resolve*` functions. A form does this for each of its inputs:

<<< @/sandbox/advanced/pipeline.go#by-hand{go}

| Function | Does |
|---|---|
| `ResolveContextFromRequest` | Stage 1 |
| `ResolveConcreteWithContext` | Stage 2, with a context you already have |
| `ResolveConcreteWithRequest` | Stages 1 and 2 |
| `ResolveTypedView` | Stage 3 |
| `ResolveComponentFromResolvableWithContext` / `...WithRequest` | Stages 2 and 3, or all three |
| `ResolveStaticView` | Looks up a static view |

### When something fails
Each `Resolve*` function returns an error: nothing registered under the key, a nil context or concrete, or your function's own error. Pages and forms use them directly, and answer the request with an error.

The `Must*` versions (`MustResolveConcreteWithContext`, `MustResolveTypedView`, ...) log the error instead. A `Must` concrete is then `nil` (check it before using it), and a `Must` component is a small inline "rendering error" component, so the rest of the page still renders. Most components render through these: if a piece of your page shows a rendering error, Iridium's log says which key was missing.

## When things are registered
Iridium registers its default views and static views at startup (in `core/iridium`'s `init`). Everything else is registered lazily, the first time a value of that type is built: the input resolvers for model `T` when you first call `FormInput` for `T`, a table's resolvers when you build it, and the table, column, filter and widget views of model `T` when `batch.RegisterUserType[T]()` runs (your generated alias file calls it in its `init`). Each type registers once per process.

That's why overrides should be registered after your components are built: see [where to register](./overriding/index.md#where-to-register) and [resolvers](./overriding/resolvers.md#when-to-register).

::: details Caveats
There are some exceptions to the three stages.
1. To prevent every single form element on the page from building the same context over & over (which would all have the same state), fields are given a context built by their form. So you can't define how the context of a single field is built.
2. Some content just has no resolvable variant, like the root template that defines your base HTML document (scripts, CSS, meta tags, ...). It isn't in the registry at all: use [hooks](./overriding/static_views.md), [assets](../customization/assets.md) and your [config](../getting-started/global_config.md) to change it.
3. Some other content is completely static, like the theme switcher button in the header. You can override these as [static views](./overriding/static_views.md), but with no concrete or resolvable variants, you're just swapping the templ component.
4. Some components take more steps. A table, for example, resolves its columns, filters and actions, each through the pipeline, while it resolves itself.
:::
