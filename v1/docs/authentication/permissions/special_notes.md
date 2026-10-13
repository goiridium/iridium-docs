# Special Notes on Permissions
Here are some notes and considerations when working with Iridium's authorization system.

## Type safety is not guaranteed
Gates aren't statically typed behind the scenes, to allow maximal flexibility in what arguments you provide.

Iridium's [typed gates](gates.md#typed-gates) fake static typing by casting to the types of your gate's definition, but Iridium cannot enforce
that you call a gate with the types it was defined with. <Tooltip text="Why?" tip="This is beyond the scope of what generics can do in Go. How could Go know, from a string, what function signature the Can method should accept? And this includes you providing your own user model that we'd type for you in our context. We'd probably need code generation here and that's too much hassle. Feel differently or see another approach we don't? Let us know!"/>

**This means you *MUST* call your gate with the *EXACT* types you provided in the definition.**

That is obvious, but Iridium itself cannot enforce this for you. A typed gate called with the wrong types fails the check. With [internal asserts](../../getting-started/global_config.md#enable-internal-asserts) on (in development), `gate.Inspect`'s message names the mismatch; with them off, the mismatch is logged as an error.

Plain gates are your own code: a failed cast without `, ok` panics, and the check fails. Policy checks built with `policy.For` get the record as the model's type: a record of another type fails the check too.

## Gates & Policy Ordering
When you call a gate with an argument, Iridium always checks whether a policy is registered for the first argument's type, before searching for your gate.
If there is one, **the policy decides**, even when it has no check for that ability. Your gate is never reached.

### Example
Say you define a gate called `archive`, and also register `accountPolicy` (which has no `archive` check) for your `Account` model:

<<< @/sandbox/auth/policies.go#collision{go}

Called with an account, the check finds `accountPolicy` and asks it about `archive`. It has no check for it, so it fails with "Policy found but ability 'archive' not defined". Called without an argument, there's no policy to look up, and your gate runs.

The same goes for a gate named after an ability the policy *does* have: `gate.Can(ctx, "update", account)` always runs the policy's `update` check, never an `update` gate.

### Avoiding this
* Anything about a model that has a policy belongs in its policy: add an `archive` ability to `accountPolicy`.
* Or give your gate a first argument that isn't the model (an ID, or a struct of your own).
* A policy's `AfterFn` (or `After` method) can also allow abilities it has no check for.

## Special behaviour of the first argument
This is worth repeating. The first argument of a gate is special: Iridium always inspects it to find a related policy.

For example, if you call a gate with an `Account` (or a `*Account`) as the first argument, Iridium checks whether you registered a policy for `Account`.
That is how policies are matched. All arguments, the first included, are then passed to the policy (an `AbilityResponse` check gets the ones after the record) or to your gate's callback.
A `nil` first argument skips the policy lookup.
