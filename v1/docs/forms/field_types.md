# Field Types
Behind the scenes, Iridium stores all form values as string arrays `[]string`. This is inline with how HTML forms work, and the `url.Values` variable in Go's `net/http` package which you generally parse your form data into.

However, working with string arrays directly to set default values, or read field values, would require you to write ugly type casting code everywhere if you intend to do anything useful.

So every field also has a **type**: the Go type Iridium casts its values to and from for you. It decides what your field's callbacks receive & return, and each typed builder has an `As` twin that reads the value as a type you name instead.

<<< @/sandbox/reactivity/reactivity.go#no-casting{go}

Make it a number input with `Integer()` and use the `As` builders, and your callbacks now get and return `int` values instead of `string` values:

<<< @/sandbox/reactivity/reactivity.go#casting{go}

<IridiumDemo id="reactivity-casting" />

*Of course, inside of Iridium, that `int` is still a `[]string`, but working with typed values gives you a much nicer developer experience. The untyped version above still works fine, it's just ugly.*

## Each field's type
| Field | Type | `As` builders |
|---|---|---|
| `FormInput` | `string` | After `Integer()`, `Number()`, `Float()`, `NullableInteger()` or `NullableFloat()`, also a number (`int`, `float32`, `*int`, ...) |
| `FormTextArea` | `string` | |
| `FormSelect` | `string` | With `Multiple()` or `MultipleFn(...)`, only a list: `[]string` |
| `FormRadio` | `string` | With `Multiple()` or `MultipleFn(...)`, only a list: `[]string` |
| `FormSwitch` | `bool` | |
| `FormTime` | `time.Time` | With `Multiple()` or `Range()`, only a list: `[]time.Time` |
| `FormRange` | `float64` | |
| `FormColorPicker` | `string` | |
| `FormFileUpload` | `string` | With `Multiple()` or `MultipleFn(...)`, only a list: `[]string` |

The type is about your callbacks, not your model. The value is still saved into your model field in that field's own type: `Number()` on a `float64` field keeps its decimals when it's saved, whatever type your callbacks read it as.

An `As` builder can read the value as text (`string`, `[]string`), as what the field holds (a number, a `bool`, a `time.Time`), or as its model field's type.
Any other type makes the form's `Schema` panic when the form is built, and so does a builder that reads one value of a field that holds several.

## Where the type shows up
Everything on a field that hands you or takes a value uses its type:

* [AfterStateUpdated](./reactivity.md#afterstateupdated) receives and returns it.
* `DefaultValue` takes it, and `DefaultValueFn` returns it.
* `FormatStateUsing`, `MutateStateBeforeFill` and `MutateStateBeforeValidation` receive and return it.

Each has an `As` twin (`AfterStateUpdatedAs`, `DefaultValueAs`, `DefaultValueFnAs`, ...) for another type.
[GetAs & Set](./reactivity.md#reading-changing-other-fields) name their own type, see [below](#get-set).

## Call order
`Integer()`, `Multiple()` and the other type methods don't change the field's type, so you can call them anywhere in the chain.
A plain builder reads the field's own type, and an `As` builder the type you name, wherever they sit.

## Blank values
Iridium can struggle to understand when a user input should be considered `null` or the type's default value.

For example, for a `FormInput` marked as `Integer`, does a blank string represent `0` or `null`? Iridium always runs a typed `AfterStateUpdatedAs` on blank entries and hands it the type's zero value. If you return the state, then a blank string magically becomes `0` on your form! In the [example above](#field-types), clear the Age field and the callback receives `0`, so the field comes back as `1`.

`string` and array types aren't ambiguous: they are simply passed blank strings or arrays with lengths of 0.

You have two ways to tell a blank entry apart from a real `0`:

* Read it as a pointer. An `As` callback that takes a `*int` (or `*float32`, ...) gets `nil` for a blank entry:

<<< @/sandbox/reactivity/types.go#nullable{go}

* Read it as a `[]string`. `AfterStateUpdatedAs` with a `[]string` does no type casting on your behalf: you get, and return, the field's raw values.

<<< @/sandbox/reactivity/live.go#blank{go}

<IridiumDemo id="reactivity-blank" />

## Multiple values
A field that holds more than one value is read with the `As` builders and a slice, so your callbacks get every value:

<<< @/sandbox/reactivity/types.go#multiple{go}

A multiple `FormFileUpload` works the same way: read it as a `[]string` to get every stored file.

## Get & Set
[ctx.GetAs & ctx.Set](./reactivity.md#reading-changing-other-fields) take a type parameter too. Go infers it from the value you pass to `Set`, so it can be left out there, while `GetAs` needs it spelled out:

<<< @/sandbox/reactivity/reactivity.go#set-types{go}

*A `Set` type should match the target field's type.* Setting an `Integer()` input takes an `int`:

<<< @/sandbox/reactivity/reactivity.go#set-int{go}

<IridiumDemo id="reactivity-set-int" />

And a `Multiple()` select takes a `[]string`:

<<< @/sandbox/reactivity/reactivity.go#set-array{go}

<IridiumDemo id="reactivity-set-array" :min-height="300" />

:::info Type Targets at Compile Time
Without more advanced code generation (that may come in the future), Iridium can not enforce correct type targets at compile time.
Please keep this in mind when changing what a targeted field holds. If a `FormInput` is marked as `Integer`, or `Float`,
you should update `Set` calls targeting it to correctly match its type, and so on for other fields.

`Set` does catch a mismatch when it runs, though: a value the target can't hold (`"abc"` for an `Integer()` input, a value its model field would refuse, a time a
time field can't read) makes `Set` return an error and leaves the target as it was, see [Set](./reactivity.md#set). A typed value is written the way the target writes its values, so a `time.Time` lands in the target's time zone.
:::

## Raw values
Every typed method has a raw version that works with the `[]string` Iridium actually stores, when you'd rather do the casting yourself:

| Typed | Raw |
|---|---|
| `AfterStateUpdated` | `AfterStateUpdatedAs` with a `[]string` |
| `ctx.GetAs[T]` / `ctx.GetRawAs[T]` | `ctx.GetArr` / `ctx.GetRawArr` |
| `ctx.Set` | `ctx.SetArr` |

See [the field context](./reactivity.md#the-field-context) for the rest of the raw methods.
