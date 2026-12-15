---
search: false
---
# Gates
:::warning Under active development
Gates and policies are under active development, and their API may change between releases. They aren't part of Iridium's supported API during the alpha. Until they are, prefer plain checks on your user type: see [Authorization](../index.md#authorization).
:::

Gates are small, named authorization checks you can reuse throughout Iridium. You define a gate once, with a name and a callback, and then
call it by name throughout your application to perform a permission check.

:::info
If you need a set of permissions for a particular model that map to traditional CRUD operations (who can create, update, delete, ... it),
please see [policies](policies.md) instead.
:::

All of this lives in `github.com/goiridium/iridium/bootstrap/auth/gate`.

## Creating a gate
To create a gate, call `DefineGate` with a name and a callback. The callback returns a `bool`: whether the check passed.

<<< @/sandbox/auth/gates.go#define{go}

* `ctx` is the context the gate was called with (`ctxbase.CustomContext`, from `github.com/goiridium/iridium/core/context/ctxbase`). You get the signed in user from it with `ctx.User()`, and [your own type](../logins/user_auth.md#the-current-user) by asserting it (`signedIn.(*User)`), as above: a gate's context is an interface, so it has no `UserAs`.
* `args` are the arguments the gate was called with. You can pass anything, but you have to cast them to use them (and check there are any).

Define your gates once, when your app starts. Gate names must be unique across your application: defining a name twice panics, and the first gate stays.

:::info A panicking gate fails the check
If your callback panics (an `args[0]` without arguments, or a failed cast without `, ok`), the check fails and the panic is logged as an error. Check your arguments anyway: a panic is still a bug in your gate.
:::

### Gates without arguments
If your gate doesn't need arguments, `DefineSimpleGate` saves you the `args`:

<<< @/sandbox/auth/gates.go#simple{go}

## Checking a gate
Call a gate with `gate.Can`, passing the context you have at hand (any Iridium context works), the gate's name, and its arguments:

<<< @/sandbox/auth/gates.go#call{go}

* `Can` checks whether the current user passes the gate. A gate that doesn't exist fails.
* `Cannot` is the opposite.

A simple gate is called without arguments: `gate.Can(ctx, "view-reports")`.

:::warning The first argument is special
If the first argument is a model with a registered [policy](policies.md), Iridium asks the policy instead of your gate, and never reaches the gate. See [special notes](special_notes.md#gates-policy-ordering).
:::

### Several abilities

<<< @/sandbox/auth/gates.go#many{go}

* `Any` passes if the user passes at least one of them.
* `HasAbilities` passes if they pass all of them. It stops at the first failure.

Both give every ability the same arguments. If each needs its own, call `Can` for each.

### Inspect
`Inspect` runs the same check, but returns an `auth.Response` (from `github.com/goiridium/iridium/bootstrap/auth`): `Allowed`, a `Message`, an optional `Code`, and the status a denial is answered with. It's the answer a page's or action's `Authorize` takes, so `return gate.Inspect(ctx, "view-reports"), nil` is a whole access check.

<<< @/sandbox/auth/gates.go#inspect{go}

A denial's `Message` is shown to the user, so a gate's own denials (a gate that refused, one that doesn't exist, one that panicked) carry none: why they refused is logged instead. A policy's `AbilityResponse` that returns `auth.Deny("...")` keeps its message.

`gate.HasGate(name)` tells you whether a gate exists, and `gate.GetDefinedGates()` lists them.

## Where to use them
Anywhere you have a context. A few common places:

A page's [`Authorize`](../../pages/common_methods.md#access), with `Inspect`'s answer:

<<< @/sandbox/auth/gates.go#page{go}

That's the **Reports** page of this example: sign in as **demo@example.com** to open it, or as **viewer@example.com** to find it missing from the sidebar (the password is **password** for both).

<IridiumDemo id="p/auth-permissions/login" :min-height="520" />

An action's [`Authorize`](../../actions/index.md#authorization), which also hides the button from users who can't use it:

```go
Action("Refund").
    Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
        return gate.Inspect(ctx, "refund", 250), nil
    })
```

A field's `HiddenFn` (or `DisabledFn`, ...):

<<< @/sandbox/auth/gates.go#field{go}

## Typed gates
Iridium can cast the user, the context and one argument for you, with `DefineTypedGate`:

<<< @/sandbox/auth/gates.go#typed{go}

The type parameters are inferred from your callback:
* the context: use `ctxbase.CustomContext` to accept any context, or a specific one (like `*ctxpanel.PanelPage`) if the gate is only ever checked there,
* your user type, exactly as your provider returns it (`*User` when `FindByID` returns a `*User`),
* the one argument. Typed gates take a single argument: pass a struct if you need more.

If nobody is signed in, a typed gate fails without calling your callback.

### DefineSimpleTypedGate
A typed gate without an argument:

<<< @/sandbox/auth/gates.go#simple-typed{go}

:::warning Types are checked when the gate runs
Go can't check, at compile time, that a gate is called with the types it was defined with. A mismatch (an argument of another type, no argument, another context) fails the check. In development `Inspect`'s message names the mismatch, otherwise it's logged as an error. See [special notes](special_notes.md#type-safety-is-not-guaranteed).
:::
