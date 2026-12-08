---
search: false
---
# Policies
:::warning Under active development
Gates and policies are under active development, and their API may change between releases. They aren't part of Iridium's supported API during the alpha. Until they are, prefer plain checks on your user type: see [Authorization](../index.md#authorization).
:::

Policies are a group of authorization checks that concern one model in particular. They traditionally map to CRUD
operations (who can create, update, delete, ... a model), and can be extended beyond those as well.

For example, you can set conditions based on the currently signed in user to prevent them from, say, deleting an
account if their role isn't `admin`.

:::info Policies are only checked when you ask
Iridium doesn't check your policies on resource pages for you: a table's delete action or an edit page runs whether or not you registered a policy.
Call them yourself, through [gates](gates.md), wherever you need them (page [`CanAccess`](../../pages/common_methods.md#access), action [`Can`](../../actions/index.md#authorization), ...).
The one exception is a table's [select column](../../tables/columns/index.md#select-column), which asks your `update` policy before letting users change a row.
:::

Here's the policy below at work. Sign in as **demo@example.com** (an admin) and you can change every account's plan and delete accounts. Sign in as **viewer@example.com** and you can only change your own plan, and the delete buttons are gone. Both use the password **password**.

<IridiumDemo id="p/auth-permissions/login" :min-height="520" />

*Sign out from the menu at the bottom of the sidebar to switch accounts. The **Reports** page is behind a [gate](gates.md#where-to-use-them).*

## Defining a policy
We recommend one policy per model, in a `policies` directory of your application (see [best practices](../../getting-started/best_practices.md)): an `Account` model gets an `account_policy.go` file.

The quickest way to build one is `policy.For[Model]()` (from `github.com/goiridium/iridium/bootstrap/auth/policy`), with a check for each ability. Each check takes Iridium's `ctxbase.CustomContext` and the record the check was called with, as a pointer.

Below, we define a policy for an `Account` model. <Tooltip tip="Account is a stand-in for any model in your application. It's not an Iridium type, just an example."/>

<<< @/sandbox/auth/policies.go#policy{go}

* `Ability(name, check)` takes a check that returns a `bool`.
* `AbilityResponse(name, check)` takes one that returns `auth.Allow()` or `auth.Deny(message, code)` (from `github.com/goiridium/iridium/bootstrap/auth`), to say why it refused. Read it with [`gate.Inspect`](gates.md#inspect). Its check also gets any arguments given to the gate after the record.
* Ability names are matched exactly: `"view-any"` and `"viewAny"` are two different abilities. Use the same spelling everywhere you check it.
* The check gets the record as `*Account` whether the gate was given an `Account` or a `*Account`. Called with a `nil` `*Account`, it gets `nil`, so check for it if you allow that.
* A record of another type, or a check that panics, fails the check (the panic is logged as an error).

### Before & After
`BeforeFn` runs ahead of every ability on the policy. Return a pointer to `true` or `false` to decide right away, or `nil` to carry on to the ability's check. It's handy for super-admins.

`AfterFn` is only asked about abilities the policy has no check for (with `result` always `false`). Return `true` to allow one anyway. It doesn't run after the policy's own checks.

<<< @/sandbox/auth/policies.go#hooks{go}

### Implementing Policy yourself
A policy is anything that implements `policy.Policy`:

```go
type Policy interface {
    Authorize(ctx ctxbase.CustomContext, ability string, args ...any) (response auth.Response, defined bool)
}
```

`args` are the arguments the gate was given, the record first. Return `defined` as `false` for an ability the policy has no check for. A `switch` on the ability does the job:

<<< @/sandbox/auth/policies.go#authorize{go}

Give your type a `Before(ctx, ability string) *bool` or an `After(ctx, ability string, result bool) bool` method (`policy.PolicyWithBefore`, `policy.PolicyWithAfter`) for the hooks above.

## Registering Policies
Register each policy with its model when your app starts. You can do this all together, in a function called from your `main`, or in an `init` in each policy file. The choice is yours.

`RegisterPolicy` takes an instance of the model (a pointer or not) and the policy:

<<< @/sandbox/auth/policies.go#register{go}

`RegisterTypedPolicy` names the model as a type parameter instead:

<<< @/sandbox/auth/policies.go#register-typed{go}

`RegisterPolicies` registers several at once:

<<< @/sandbox/auth/policies.go#register-many{go}

Use pointers as the map's keys: a model with a slice or map field can't be a map key, and panics.

## Common Abilities
Here is a list of abilities commonly found in policies. None of them are required: name your abilities as you like, and check them throughout Iridium.

* `viewAny`: can the user list this model at all?
* `view`: can they see this record?
* `create`: can they create one?
* `update`: can they edit this record? This is what [select columns](../../tables/columns/index.md#select-column) ask by default.
* `delete`: can they delete it?
* `restore`: can they restore a soft-deleted record?
* `forceDelete`: can they permanently delete it?

## Calling a policy
Policies are called through the [gate](gates.md) functions: `Can`, `Cannot`, `Inspect`, ... The first argument picks the policy: if a policy is registered for its type, the policy decides the ability.

<<< @/sandbox/auth/policies.go#call{go}

When the model's policy has no check for the ability (and its `After` doesn't allow it), the check fails. It doesn't fall back to a gate of the same name, see [special notes](special_notes.md).

From a table row, as in the example above:

<<< @/sandbox/auth/policies.go#row-action{go}

From a [select column](../../tables/columns/index.md#select-column), whose default is the `update` ability:

<<< @/sandbox/auth/policies.go#select-column{go}

The example's accounts page puts both together:

<<< @/sandbox/auth/permissions.go#accounts-page{go}

### Call your policy directly
`policy.Check` runs a policy's check for an ability, without the registry or the `Before` and `After` hooks:

<<< @/sandbox/auth/policies.go#direct{go}

:::info If I can call policies directly, why go through gates?
To be clear, this is a completely reasonable way to use policies.

Going through gates gives you one way of checking everything (`gate.Can(ctx, ability, model)`), whether a model has a policy or not, `Before` and `After` hooks, `Inspect` for debugging, and the select column's default.

Iridium's policies and gates are inspired by Laravel's authorization workflow, but whether to use them at all is your choice. Plain Go functions of the user work just as well.
:::

`policy.HasPolicy(model)`, `policy.GetPolicyFor(model)` and `policy.GetRegisteredPolicies()` let you look at what's registered.
