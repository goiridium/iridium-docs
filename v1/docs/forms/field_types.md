# Field Types
Behind the scenes, Iridium stores all form values as string arrays `[]string`. This is inline with how HTML forms work, and the `url.Values` variable in Go's `net/http` package which you generally parse your form data into.

However, working with string arrays directly to set default values, or read field values, would require you to write ugly type casting code everywhere if you intend to do anything useful.

So every field also has a **type**: the Go type Iridium casts its values to and from for you. It's the second type parameter you see on a field (`*components.InputResolvable[User, string]`), and it decides what your field's callbacks receive & return.

<<< @/sandbox/reactivity/reactivity.go#no-casting{go}

Tell Iridium the field holds an `int` instead, with its `Integer()` method, and it now provides and accepts `int` values instead of `string` values:

<<< @/sandbox/reactivity/reactivity.go#casting{go}

<IridiumDemo id="reactivity-casting" />

*Of course, inside of Iridium, that `int` is still a `[]string`, but working with typed values gives you a much nicer developer experience. The untyped version above still works fine, it's just ugly.*

## Each field's type
| Field | Type | Change it with |
|---|---|---|
| `FormInput` | `string` | `Integer()` or `Number()` → `int`, `Float()` → `float32`, `NullableInteger()` → `*int`, `NullableFloat()` → `*float32` |
| `FormTextArea` | `string` | |
| `FormSelect` | `string` | `Multiple()` or `MultipleFn(...)` → `[]string` |
| `FormRadio` | `string` | `Multiple()` or `MultipleFn(...)` → `[]string` |
| `FormSwitch` | `bool` | |
| `FormTime` | `time.Time` | `Multiple()` or `Range()` → `[]time.Time` |
| `FormRange` | `float64` | |
| `FormColorPicker` | `string` | |
| `FormFileUpload` | `string` | stays `string`, even with `Multiple()` (see [multiple values](#multiple-values)) |

The type is about your callbacks, not your model. The value is still saved into your model field in that field's own type: a `Float()` input on a `float64` field hands your callbacks a `float32`, and `Number()` on a `float64` field keeps its decimals when it's saved.

## Where the type shows up
Everything on a field that hands you or takes a value uses its type:

* [AfterStateUpdated](./reactivity.md#afterstateupdated) receives and returns it.
* `DefaultValue` takes it, and `DefaultValueFn` returns it.
* `FormatStateUsing` receives and returns it.
* [Get & Set](./reactivity.md#reading-changing-other-fields) read and write it, see [below](#get-set).

## Call type methods first
We recommend you write type-dependent methods after calling type mutating methods.

For example, a `FormInput` for an integer should have its `Integer()` method be placed first in the chain. The methods you call before it were written for the old type, so they keep it:

<<< @/sandbox/reactivity/reactivity.go#order{go}

## Blank values
Iridium can struggle to understand when a user input should be considered `null` or the type's default value.

For example, for a `FormInput` marked as `Integer`, does a blank string represent `0` or `null`? Iridium always runs a typed `AfterStateUpdated` on blank entries and hands it the type's zero value. If you return the state, then a blank string magically becomes `0` on your form! In the [example above](#field-types), clear the Age field and the callback receives `0`, so the field comes back as `1`.

`string` and array types aren't ambiguous: they are simply passed blank strings or arrays with lengths of 0.

You have two ways to tell a blank entry apart from a real `0`:

* Use a nullable type. `NullableInteger()` and `NullableFloat()` hand you `nil` for a blank entry:

<<< @/sandbox/reactivity/types.go#nullable{go}

* Use `AfterStateUpdatedArr`. It works exactly like `AfterStateUpdated`, but does no type casting on your behalf: you get, and return, the field's raw `[]string`.

<<< @/sandbox/reactivity/live.go#blank{go}

<IridiumDemo id="reactivity-blank" />

## Multiple values
Fields that can hold more than one value switch to a slice type when you ask them to, so your callbacks get every value:

<<< @/sandbox/reactivity/types.go#multiple{go}

`FormFileUpload` is the exception: it stays a `string` even with `Multiple()`, so its typed callbacks only see the first file. Use `AfterStateUpdatedArr` (and `GetArr`) to work with all of them.

## Get & Set
The generated [Get & Set](./reactivity.md#reading-changing-other-fields) take a type parameter too. Go infers it from the value you pass to `Set`, so it can be left out there, while `Get` needs it spelled out:

<<< @/sandbox/reactivity/reactivity.go#set-types{go}

*A `Set` type should match the target field's type.* Setting an `Integer()` input takes an `int`:

<<< @/sandbox/reactivity/reactivity.go#set-int{go}

<IridiumDemo id="reactivity-set-int" />

And a `Multiple()` select takes a `[]string`:

<<< @/sandbox/reactivity/reactivity.go#set-array{go}

<IridiumDemo id="reactivity-set-array" :min-height="300" />

:::info Type Targets at Compile Time
Without more advanced code generation (that may come in the future), Iridium can not enforce correct type targets at compile time.
Please keep this in mind when mutating the underlying type of a targeted field. If a `FormInput` is marked as `Integer`, or `Float`,
you should update `Set` calls targeting it to correctly match its type, and so on for other fields.

`Set` does catch a mismatch when it runs, though: a value the target can't hold (`"abc"` for an `Integer()` input, a value its model field would refuse, a time a
time field can't read) makes `Set` return an error and leaves the target as it was, see [Set](./reactivity.md#set). A typed value is written the way the target writes its values, so a `time.Time` lands in the target's time zone.
:::

## Raw values
Every typed method has a raw version that works with the `[]string` Iridium actually stores, when you'd rather do the casting yourself (or a field's type doesn't fit, like a multiple file upload):

| Typed | Raw |
|---|---|
| `AfterStateUpdated` | `AfterStateUpdatedArr` |
| `Get[T]` / `GetRaw[T]` | `ctx.GetArr` / `ctx.GetRawArr` |
| `Set[T]` | `ctx.SetArr` |

See [the field context](./reactivity.md#the-field-context) for the rest of the raw methods.
