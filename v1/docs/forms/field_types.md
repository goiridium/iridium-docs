# Field Types
Behind the scenes, Iridium stores all form values as string arrays `[]string`. This is in line with how HTML forms work, and with the `url.Values` type in Go's `net/http` package that form data is usually parsed into.

Working with string arrays directly to set default values or read field values would mean converting types by hand everywhere.

So every field also has a **type**: the Go type Iridium casts its values to and from for you. It decides what your field's callbacks receive & return, and each typed builder has an `As` twin that reads the value as a type you name instead.

<<< @/sandbox/reactivity/reactivity.go#no-casting{go}

Use the `As` builders instead, and your callbacks get and return `int` values. The type comes from the callback, not from `Integer()`, which makes the field a whole-number input in the browser:

<<< @/sandbox/reactivity/reactivity.go#casting{go}

<IridiumDemo id="reactivity-casting" />

*Inside Iridium that `int` is still a `[]string`; the typed builders do the conversion for you. The untyped version above works too.*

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
A model field of your own string type (`type Genre string`) works like a `string` one, in fields and in [table filters](../tables/filters/index.md). Columns and [display fields](./components/display/index.md#options) show its stored value, or its label when you give them the field's [Options](../tables/columns/text.md#options).

### Your model's types
Besides Go's own types, forms, tables and display fields show and save these model fields as one value:

| Model field | As |
|---|---|
| `sql.NullString`, `sql.NullInt64`, `sql.NullTime`, `sql.Null[T]`, ... | The value it holds. An emptied field saves `NULL` |
| A type that writes itself as text, like `uuid.UUID` or `decimal.Decimal` | Its text. Text it can't read is refused |
| A JSON document, like `datatypes.JSON`, `datatypes.JSONMap` or `json.RawMessage` | Its JSON text, for a [text area](./components/fields/text_area.md) say. Text that isn't JSON is refused |

So a select over a `uuid.UUID` foreign key takes the ID's text as its option keys, and an amount in a `decimal.Decimal` keeps every digit.

:::warning Number limits
The checks on a number input are narrower than some model fields. `Integer()` and `NullableInteger()` check the input as Go's `int`, so a `uint64` field refuses values above `math.MaxInt64` (and an `int64` field values above 2,147,483,647 on 32-bit platforms). `Float()` checks as a `float32`, so a `float64` field refuses values beyond about 3.4e38. `MinValue`, `MaxValue`, `NumberBetween` and `Step` are `float64`, which is exact only up to 2^53. For larger numbers or exact decimals, use a text input with a pattern rule.
:::

An `As` builder can read the value as text (`string`, `[]string`), as what the field holds (a number, a `bool`, a `time.Time`), or as its model field's type.
The form's `Schema` checks this when the form is built, and panics on a type the field's model field can't hold, or on a builder that reads one value of a field that holds several.

The model field check needs a model field with the field's name, so it is skipped for fields in a [repeater](./components/layouts/repeater.md)'s rows, on a relationship, or with no model field of their name. There, a type the value can't be read as shows up as an error when the callback runs, so test those callbacks.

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
A blank entry is ambiguous: it could mean `null` or the type's zero value.

For example, for a `FormInput` marked as `Integer`, does a blank string represent `0` or `null`? Iridium always runs a typed `AfterStateUpdatedAs` on blank entries and hands it the type's zero value. If you return the state, the blank entry becomes `0` on your form. In the [example above](#field-types), clear the Age field and the callback receives `0`, so the field comes back as `1`.

`string` and slice types aren't ambiguous: they get blank strings or empty slices.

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
Iridium can't check `Set`'s type against the target field at compile time.
Keep this in mind when changing what a targeted field holds. If a `FormInput` is marked as `Integer`, or `Float`,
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
