# Policies
Policies are a group of authorization checks that concern one model in particular. They traditionally map to CRUD
operations (who can create, update, delete, ... a model), and can be extended beyond those as well.

For example, you can set conditions based on the currently signed in user to prevent them from, say, deleting an
account if their role isn't `admin`.

:::info Policies are only checked when you ask
Iridium doesn't check your policies on resource pages for you: a table's delete action or an edit page runs whether or not you registered a policy.
Call them yourself, through [gates](gates.md), wherever you need them (page [`CanAccess`](../../pages/index.md#access), action [`Can`](../../actions/index.md#authorization), ...).
The one exception is a table's [select column](../../tables/columns/index.md#select-column), which asks your `update` policy before letting users change a row.
:::

:::warning No live examples here
Policies are called through reflection, which makes a WebAssembly build of the docs far bigger, so the examples on this page are compiled, but don't run in your browser. See [binary size](#binary-size).
:::

## Defining a policy
We recommend one policy per model, in a `policies` directory of your application (see [best practices](../../getting-started/best_practices.md)): an `Account` model gets an `account_policy.go` file.

A policy is a struct whose methods are the checks. Each method takes Iridium's `context.CustomContext` first, then the arguments the check was called with, and returns a `bool` or an `auth.Response`.

Below, we define a policy for an `Account` model. <Tooltip tip="Account is a stand-in for any model in your application. It's not an Iridium type, just an example."/>

<<< @/sandbox/auth/policies.go#policy{go}

* Every argument given to the check is passed to the method, the model included. That's why `Create` takes an (empty) account too.
* A method can return `auth.Allow()` or `auth.Deny(message, code)` (from `github.com/goiridium/iridium/bootstrap/auth`) instead of a `bool`, to say why it refused. Read it with [`gate.Inspect`](gates.md#inspect).
* If a method panics, or doesn't take the arguments it was called with, the check fails.

:::warning Method names and receivers
Iridium finds the method from the ability's name with its first letter capitalized: `"update"` calls `Update`, `"changePlan"` calls `ChangePlan`. Write abilities in camelCase: `"change-plan"` matches no method.

Methods must be on the type you register. If they have pointer receivers (`func (p *AccountPolicy) ...`), register `&AccountPolicy{}`: with `AccountPolicy{}`, Iridium can't find them and every check fails.
:::

### Before
A `Before` method runs ahead of every ability on the policy. Return a pointer to `true` or `false` to decide right away, or `nil` to carry on to the ability's method. It's handy for super-admins:

<<< @/sandbox/auth/policies.go#before{go}

There's also `After(ctx, ability string, result bool) bool`, called when the policy has no method for the ability. Return `true` to allow it anyway.

## Registering Policies
Register each policy with its model when your app starts. You can do this all together, in a function called from your `main`, or in an `init` in each policy file. The choice is yours.

`RegisterPolicy` takes an instance of the model (a pointer or not) and the policy:

<<< @/sandbox/auth/policies.go#register{go}

`RegisterTypedPolicy` names the model as a type parameter instead:

<<< @/sandbox/auth/policies.go#register-typed{go}

`RegisterPolicies` registers several at once:

<<< @/sandbox/auth/policies.go#register-many{go}

Use pointers as the map's keys: a model with a slice or map field can't be a map key, and panics.

## Common Authorization Methods
Here is a list of methods commonly found in policies. None of them are required: name your methods as you like, and call them throughout Iridium.

* `ViewAny`: can the user list this model at all? (call it as `"viewAny"`)
* `View`: can they see this record?
* `Create`: can they create one?
* `Update`: can they edit this record? This is what [select columns](../../tables/columns/index.md#select-column) ask by default.
* `Delete`: can they delete it?
* `Restore`: can they restore a soft-deleted record?
* `ForceDelete`: can they permanently delete it?

## Calling a policy
Policies are called through the [gate](gates.md) functions: `Can`, `Cannot`, `Inspect`, ... The first argument picks the policy: if a policy is registered for its type, its method for the ability is called.

<<< @/sandbox/auth/policies.go#call{go}

When the model's policy has no method for the ability (and no `After`), the check fails. It doesn't fall back to a gate of the same name, see [special notes](special_notes.md).

From a table row:

<<< @/sandbox/auth/policies.go#row-action{go}

From a [select column](../../tables/columns/index.md#select-column), whose default is the `update` ability:

<<< @/sandbox/auth/policies.go#select-column{go}

### Call your policy directly
You can of course call your policy's methods yourself:

<<< @/sandbox/auth/policies.go#direct{go}

:::info If I can call policies directly, why go through gates?
To be clear, this is a completely reasonable way to use policies. You get type checking, and no reflection.

Going through gates gives you one way of checking everything (`gate.Can(ctx, ability, model)`), whether a model has a policy or not, `Before` hooks, `Inspect` for debugging, and the select column's default.

Iridium's policies and gates are inspired by Laravel's authorization workflow, but whether to use them at all is your choice.
:::

`policy.CallPolicyMethod(policy, ability, ctx, args...)` is the lookup gates use, if you want it without the registry. `policy.HasPolicy(model)`, `policy.GetPolicyFor(model)` and `policy.GetRegisteredPolicies()` let you look at what's registered.

## Binary size
Iridium calls policy methods by name, through reflection (`reflect.Value.MethodByName`). When a program can call any method by name, Go's linker has to keep every exported method of every type, used or not, so your binary grows by tens of megabytes. That happens as soon as anything in your app can reach a gate check: `gate.Can` & co, or a select column's default authorization.

It doesn't change how your app behaves, but it's why the docs can't run these examples in your browser. If binary size matters to you, call your checks as plain Go functions (or policy methods directly), and give select columns your own `AuthorizeUsing`.
