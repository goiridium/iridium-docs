# Overriding Resolvers
:::warning Read Me
Overriding resolvers can be more complex and confusing than other parts of Iridium.

There is no, and likely will never be a definitive guide for overriding all our resolvers, considering they are all different, and the source code already does a better job of explaining how they work
than we can in our documentation.

The tools to override our resolvers are there, but you should question whether you need to work in this area before you begin. Are you just trying to override a [view](./component_views.md), could an
[attribute](../attributes.md) or a middleware work instead?

For Iridium's alpha, we're going light on documentation here. Please read our source code for more information! Ask in [GitHub Discussions](https://github.com/goiridium/iridium/discussions) for more help.
:::

Resolvers take a *resolvable* variant and produce a *concrete* variant. For example, the input resolver takes a `*fields.InputResolvable[T]` and produces a `*fields.InputConcrete`.
Before that, a **context factory** builds the context the resolver (and your callbacks) receive from the request.

## Why would I want to override a resolver?
Overriding resolvers can be useful if you need full control over your components before they become concrete.

These are two examples:
* You need to change a component based on data from the current request, or elsewhere, that its configuration methods can't express.
* You want to forcefully add rules or alter how components are validated in a form lifecycle.

*These examples may seem vague because we don't expect individuals who are not maintainers/plugin-authors to need to override resolvers. But the options are there if you need them!*

## The two registrations
`OverrideResolver` lives in `github.com/goiridium/iridium/bootstrap` and `RegisterContextFactory` in `bootstrap/extend`. Both are keyed by a resolver name (a constant from `bootstrap/resolvers`) **and** the exact types in their signature:

```go
// resolvable T + context C -> concrete M
func OverrideResolver[T any, M any, C ctxBase.CustomContext](name string, fn func(ctx C, v T) (M, error))

// request -> context C, for resolvable T
func RegisterContextFactory[T any, C ctxBase.CustomContext](name string, factory func(w http.ResponseWriter, r *http.Request, v T) (C, error))
```

(`extend.RegisterContextResolver`, with the same signature as `OverrideResolver`, registers a resolver the way Iridium registers its own. See [when to register](#when-to-register).)

`T`, `M` and `C` must be pointers or interfaces (registering panics otherwise), and the types must match Iridium's exactly: a function for other types is stored under a different key and never used.

Context factories only exist where a request starts: pages, forms (one per form route), tables, widgets and actions (actions register theirs internally, so an app can't replace them). A form's fields don't get a factory of their own: they share the context the form built.

## Example
Here's a resolver override for the text inputs of one model. It runs Iridium's resolver, which it gets from `bootstrap.ResolverFor`, and adds a description to inputs that have none:

<<< @/sandbox/advanced/resolvers.go#wrap-resolver{go}

Building on Iridium's resolver keeps everything it does (validation, live attributes, ...): read the resolver you're replacing before you write one from scratch.

And here's a context factory for the form pages (`PanelFormPage`) of one model, that does what Iridium's does, and puts a value on the request:

<<< @/sandbox/advanced/resolvers.go#context-factory{go}

Two things to note. Only the page's first render goes through it: the form's own routes (live updates, submits) build their contexts with their own factories. And a value on the request is usually a job for a middleware, which every route of your panel goes through.

## When to register
Iridium registers a component's resolvers and context factories the **first time a component of that type is built** (for example, the first `FormInput` of model `T` registers the input resolver for `*fields.InputResolvable[T]`, and the first `PanelFormPage` of `T` its context factory), and that registration replaces whatever was there.

* `OverrideResolver` doesn't care: overrides are checked first, so yours wins whenever you register it, before or after Iridium's.
* Context factories have no override: register yours after the components it targets have been built, e.g. from `main`, after building your panels.

## Getting Started
To begin exploring resolvers, fork our repository and visit our list of resolver names in `bootstrap/resolvers/resolvers.go`.
Search for where those constants are used to find their registrations (`Register*Resolver*` functions next to each component) and the resolvers themselves!
