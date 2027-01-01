# Reactivity
When you define a form with components & layouts, Iridium uses your definition to create a navigable component tree at run time to handle your form's request lifecycles.

This allows you to write reactive callbacks on your form components that can navigate and mutate different form elements when a user interacts with them.

Users see these changes *live* as they interact with your form. On a reasonably fast connection, it looks like field validation & reactivity happen client-side, while they actually happen
server-side.

:::tip Try it on this page
Every example below is a real Iridium form, answered by Iridium compiled to WebAssembly and running in your browser. The log under each one lists the requests your interactions send, the same requests your server would see.
:::

### Benefits
* With server-side reactivity you write field-level validation and reactivity once (on the server, in Go), rather than twice (once in JS on the client for reactivity and validation, and again in Go for validation).
  * Since you only write field validation on the server, client and server validation can't drift apart, which helps prevent regressions & bugs.

### Drawbacks
* Server-side reactivity is limited by how fast your network connection is. On slow connections, your form can take a bit to update after a user has interacted with it.

### When to use Reactivity
* Validate a field's data as a user interacts with it to immediately notify them if they have made an invalid choice.
* Display/Hide certain form elements based on the state of others.
* Mutate the current and other form values based on the state of your form.

## Live
Everything on this page starts with `Live`. A `Live` field sends a request to the server when the user changes it, and the server:

1. Validates what the user changed, and shows any errors.
2. Runs the field's [AfterStateUpdated](#afterstateupdated) hook, if it has one.
3. Re-renders your whole form, so every callback (`LabelFn`, `HiddenFn`, `OptionsFn`, ...) runs again with the new values.

The response is morphed into the page, so what the user is typing and where their cursor sits are kept.

Switches, radios, selects, single date/time pickers, etc. send their request as soon as they change. The fields you type into (`FormInput` and `FormTextArea`) wait for the user to stop typing, see [Debounce](#debounce).
If the user changed other fields since the last live request, their values ride along with it, and any of those fields that are `Live` run their `AfterStateUpdated` hooks too.

### Live for validation
A field doesn't need an `AfterStateUpdated` hook to be `Live`. On its own, `Live` gives the user a warning as soon as they've entered something invalid:

<<< @/sandbox/reactivity/reactivity.go#live-validation{go}

<IridiumDemo id="reactivity-live-validation" />

### Live for form re-renders
Because every live request re-renders the whole form, `Live` is also how you make the rest of your form react. A particularly useful example is hiding a `FormGrid` based on the value of another field:

<<< @/sandbox/reactivity/reactivity.go#rerender{go}

<IridiumDemo id="reactivity-rerender" :min-height="260" />

### Debounce
Fields you type into wait for the user to stop typing before sending their live request. That wait comes from the global
[InputDebounceMs](../getting-started/global_config.md#input-debounce) setting, which is `500`ms by default.

Override it per field with `Debounce` (or `DebounceFn`), a `time.Duration`. `0` sends a request on every keystroke. Other fields accept it, but they send their live request as soon as they change.

<<< @/sandbox/reactivity/live.go#debounce{go}

<IridiumDemo id="reactivity-debounce" />

### LiveOnBlur
`LiveOnBlur()` makes a field live, but a field you type into sends its change once, when the user leaves it, instead of while they type. Switches, selects, pickers, etc. send each change as it's made either way.

<<< @/sandbox/reactivity/live.go#live-on-blur{go}

<IridiumDemo id="reactivity-live-on-blur" />

`LiveOnBlurFn` is its callback version.

### LiveFn
Like most field options, `Live` has a callback version. `LiveFn` is re-evaluated on each render, so a field can become live (or stop being live) as the form changes.

<<< @/sandbox/reactivity/live.go#live-fn{go}

<IridiumDemo id="reactivity-live-fn" />

A field that is `Disabled` or `ReadOnly` (or made so by `DisabledFn`/`ReadOnlyFn`) won't send live requests, even with `Live()`.

### Custom Live Triggers
Using Iridium's [attributes](../advanced/attributes.md) you can customize the triggers for your live requests by passing a different "hx-trigger" value to overwrite the default.

For example, some users may type particularly slowly into a `FormInput` field and cause unwanted requests to the server.
[LiveOnBlur](#liveonblur) covers the usual fix, but with attributes you can pick any trigger: `"blur"` fires whenever the user leaves the field, while `"change"` only fires when they leave it after changing it.

<<< @/sandbox/reactivity/reactivity.go#live-trigger{go}

<IridiumDemo id="reactivity-live-trigger" />

:::warning Warning
Certain fields handle network requests differently due to their complexity. For example, a `FormSelect` manages its own network requests inside an Alpine.js component.
These can't be changed with attributes; use [component overriding](../advanced/overriding/index.md).
:::

:::details What Live adds to your field
The attributes applied to a live field are similar to the following:

```html
<input name="Name"
    data-iridium-live-field="Name" data-iridium-live-policy="replace"
    hx-post="/admin/users/form/live?feid=iridium-22960f66"
    hx-trigger="input changed delay:500ms"
    hx-target="closest form" hx-swap="outerMorph"/>

<!-- For inputs like a switch, there is no included delay: hx-trigger="change" -->
```

While a request is in flight, text fields stay editable and their newest value is sent once it finishes. Switches, selects and other click-to-change fields are locked until it does, and the pointer over them shows that they wait.
:::

## AfterStateUpdated
Form fields contain an `AfterStateUpdated` hook that allows you to write a custom callback that uses the current request to mutate its own value and the values of other fields.
It runs when the field's [live](#live) request comes in, so add `Live()` to the field as well.

Your callback receives the field's current state and returns the state the field should have afterwards. Here we've set up this `FormInput` to always upper case whatever text is written into it:

<<< @/sandbox/reactivity/reactivity.go#uppercase{go}

<IridiumDemo id="reactivity-uppercase" />

The state has the field's own type: a `FormInput` hands you a `string`, a `FormSwitch` a `bool`, and so on. To read it as another type, such as an `int` from an `Integer()` input, use `AfterStateUpdatedAs`. See [Field Types](./field_types.md).

### Validation
When a user changes a `Live` field, its `AfterStateUpdated` method will *never* run if the value they entered does not pass that field's rules/validation hooks. Iridium skips the
callback and shows the user the validation error instead.

:::details More on this...
Why do this?

Imagine you're building a page to allow your users to read your app's logs. Perhaps this is an internal company tool and you want your devs to see the logs, but they aren't
allowed SSH access to the actual box.

Take a look at this following setup. Imagine for a moment that `AfterStateUpdated` ran no validation whatsoever before calling your provided method. Well-mannered users could
only select a file name from your "logs/" directory, that is then appended to the log path like "logs/2025-01-01.log" and the content is read and passed back.

Of course, someone could try to craft a custom form submission with the value for "file" being a completely different filename/path.

You as the developer of an Iridium app, already specified the available options for this select as
*whatever is in the logs/ directory* when you used `OptionsFn`, and so you probably expect whenever you use that `state` value passed into your `AfterStateUpdated` method to actually read the file,
that it's one of the options you gave in `OptionsFn`.

That expectation holds because `OptionsFn` comes with an [implicit rule](./validation.md#implicit-rules): an `In` rule built from the
keys of the options it returns for that request. A crafted value that isn't one of those keys fails the rule, so the user sees a validation
error and your `AfterStateUpdated` never runs. You didn't write that rule yourself, which is why it's easy to miss.

This is why Iridium always validates at the boundary before passing you a value.

<<< @/sandbox/reactivity/reactivity.go#validation{go}

<IridiumDemo id="reactivity-validation" :min-height="280" />
:::

### Errors
`AfterStateUpdated` returns an `error`, but that's for things going genuinely wrong. Returning one ends the live request, and the user just sees a generic
"Request error" notification.

To tell the user their input isn't acceptable, call `ctx.Fail` instead. The message shows under the field, just like a failing [rule](./validation.md), and
the form keeps working. For a problem that isn't about the field's value (a lookup that failed, say), return [ctx.Halt](./index.md#halt): the form is re-rendered
with the user's input in place, and your message shows as a notification.

<<< @/sandbox/reactivity/live.go#fail{go}

<IridiumDemo id="reactivity-fail" />

:::warning Live requests only
`AfterStateUpdated` only runs on live requests and during [chains](#chains), never when the form is submitted. Type "admin" above and hit Submit: it goes straight through.
A check that has to hold belongs in a [custom rule](./validation.md#custom-rules), which runs on live requests *and* on submit.
:::

## Reading & changing other fields
Inside a callback, `ctx.GetAs` reads another field and `ctx.Set` changes one. Both are methods on the field context, and both take
a [path](#pathing) to the other field and a type: `GetAs` names it (`ctx.GetAs[int]("Age")`), `Set` takes it from the value (see [Field Types](./field_types.md#get-set) for matching it to the other field).

### Get
`GetAs` returns the other field's value. Here we'll automatically prepend the user's chosen honorific to their name:

<<< @/sandbox/reactivity/reactivity.go#get{go}

<IridiumDemo id="reactivity-get" :min-height="300" />

`GetAs` not only returns the value of the targeted field, but it also runs any [validation/rules](./validation.md) attached to it. If a targeted field fails validation, an error will be returned. An empty field gives you the type's zero value (`""`, `0`, ...).

To retrieve the raw value of a field without running any validation, use `GetRawAs`. It has an identical signature to `GetAs`. Just make sure you're careful to validate the raw value if you intend to use it
for anything sensitive, and you don't trust your users. A field's callbacks can read the field's own value this way too (say, in its `LabelFn`): they get the value it holds right now.

<<< @/sandbox/reactivity/reactivity.go#get-raw{go}

:::details Why Validate?
Imagine `GetAs` did not validate the value before returning it.

See if you can spot the security vulnerability in the following example. Keep in mind that `OptionsUnordered` applies an [implicit](./validation.md#implicit-rules) validation rule so that the only
accepted values are the keys of the map. The server will verify that for you.

<<< @/sandbox/reactivity/reactivity.go#why-validate{go}

*Answer:*

Just because the client and server verify that `folderA` and `folderB` are the only valid options doesn't mean a user couldn't submit their own custom form values with, for example,
`folderC` as the value of "Folder". That would fail validation for the "Folder" field and warn the user, but your `GetAs` call would still return `folderC` and end up
uploading a file to a folder you didn't intend. You would (reasonably) assume when developing that if you said only 2 options are available, you'll only ever get one of the two when using `GetAs`.
That is why `GetAs` validates the value before returning it.

TL;DR: If you trust your users, feel free to use `GetRawAs` to retrieve the raw value of a field if you need it. Otherwise, you should always use `GetAs`.
:::

### Set
`Set` changes another field's value. Here, when a user enters their full name, we grab their last name and set the "LastName" field:

<<< @/sandbox/reactivity/reactivity.go#set{go}

<IridiumDemo id="reactivity-set" />

Setting a field also runs that field's own `AfterStateUpdated`, see [Chains](#chains).

`Set` returns an `error`, and changes nothing, if the target can't hold the value (`"abc"` for an `Integer()` input, say). It also returns one if the [chain](#chains) it starts runs into a problem, like a cycle; the target keeps its new value then.
So check it when the value comes from the user:

<<< @/sandbox/reactivity/reactivity.go#set-refused{go}

<IridiumDemo id="reactivity-set-refused" />

*Type `abc`, then `42`, into TypedAge.*

A value you pass to `Set` comes from your own code, so the target's rules don't run before its `AfterStateUpdated` does. If you need a value you can trust from another field, read it with [GetAs](#get), which always validates.

### In other callbacks
`GetAs` is not limited to your `AfterStateUpdated` hook. It can be used in any field's configuration callbacks to retrieve values from other fields: set the label of a field based off another, hide a section based on another, or a multitude of other things.
These callbacks are re-evaluated on each render, so with a [live](#live) field driving them, they follow along as the user changes things:

<<< @/sandbox/reactivity/reactivity.go#callbacks{go}

<IridiumDemo id="reactivity-callbacks" :min-height="260" />

Keep `Set` inside `AfterStateUpdated` though. Configuration callbacks like `LabelFn` run on every render, and some renders are read-only, where `Set` just returns an error.

### The field context
The field context also has methods that work with the raw strings Iridium stores. You'll mostly want `GetAs` & `Set`, but these are handy for fields that hold many values, or when you'd rather do the casting yourself:

| Method | Does |
|---|---|
| `ctx.Get(path)` / `ctx.GetArr(path)` | Read a field's first value, or all of them, validated. `Get` errors when the field holds no value at all, where `GetArr` hands you an empty slice |
| `ctx.GetRaw(path)` / `ctx.GetRawArr(path)` | The same, minus the validation |
| `ctx.SetArr(path, values)` | Set all of a field's values. Runs its [chain](#chains), like `Set` (which writes a string as the browser sends it) |
| `ctx.FormValues()` | Everything your form holds as `url.Values` |
| `ctx.Record()` | The record your form is editing |
| `ctx.Fail(message)` | Show an error under the field, see [Errors](#errors) |

`SetArr` is how you set a field that holds many values, like a `Multiple()` select:

<<< @/sandbox/reactivity/context.go#ctx-set-arr{go}

<IridiumDemo id="reactivity-ctx-set-arr" :min-height="260" />

`FormValues` returns everything your form currently holds: what the browser posted, plus any changes your callbacks have made so far. It's a copy, so changing it doesn't change your form (use [Set](#set) for that).
These values are RAW and unvalidated, so the same warning as `GetRaw` applies.

<<< @/sandbox/reactivity/context.go#ctx-data{go}

<IridiumDemo id="reactivity-ctx-data" />

`Record` returns the record your form is editing, loaded through your form's [driver](../drivers/data/index.md). On a create page there's no record yet, so you get `nil`.
This is the saved record, not what the user has typed: for that, use [GetAs](#get).

<<< @/sandbox/reactivity/context.go#ctx-model{go}

## Pathing
`GetAs` & `Set` find the other field by its path. Paths work like directories, starting from the layout your field sits in. A name steps into a field or layout and `..` steps out of one. A path of just `.` is the field itself, while a leading `./` (as in `./Details/LastName`) changes nothing.
There are no absolute paths: to reach the top of your form, climb out with `..` (extra `..` at the top are ignored). Repeaters add their row index to the path, see
[repeater reactivity](./components/layouts/repeater.md#reactivity).

A path that doesn't lead to a field is a bug in your form, not something your users can cause. With `EnableInternalAsserts` on (the default in development), Iridium panics
so you spot the typo straight away; otherwise it logs the problem and `GetAs`/`Set` return an error that wraps `ctxform.ErrNoField`.

### Inward
In this example, we'll navigate into a `FormGrid` to set a value:

<<< @/sandbox/reactivity/reactivity.go#path-inward{go}

<IridiumDemo id="reactivity-path-inward" />

### Outward
In this example, we'll navigate out of a grid, to set a field on the main form:

<<< @/sandbox/reactivity/reactivity.go#path-outward{go}

<IridiumDemo id="reactivity-path-outward" />

### Relative
Pathing is relative, so if two elements are within the same layout, they can directly reference each other:

<<< @/sandbox/reactivity/reactivity.go#path-relative{go}

<IridiumDemo id="reactivity-path-relative" />

### By data path
Code that knows your model's fields but not your form's layout (a rule shared by several forms, say) can ask for the path rather than spell it out.
`ctx.PathOf` takes where the field's value sits in your model, struct fields joined with `.` and a repeater's row in brackets, and returns the path
`GetAs`, `Get` and `Set` take, whatever grids, sections and tabs sit between:

```go
path, err := ctx.PathOf("Items[1].Name")
if errors.Is(err, ctxform.ErrNoField) {
	// the form has no field for Items[1].Name
}
name, err := ctx.Get(path)
```

A model field your form doesn't edit, or a row that doesn't exist, is an answer rather than a bug, so `PathOf` doesn't panic: its error wraps `ctxform.ErrNoField`.
So does the error of a `Get` or `Set` whose row doesn't exist. Test for it with `errors.Is`, never by its message. In a [rule](./validation.md#custom-rules),
use `ctxrules.PathOf(ctx, "Items[1].Name")`; `ctxrules.ErrNoField` is the same error.

## Chains
When you use `Set` inside one form element to set the value of another, Iridium also runs any `AfterStateUpdated` methods attached to that form element
(the target doesn't need to be `Live`). The chain continues for as long as fields with `AfterStateUpdated` methods keep setting each other's values.

In this example, if a user updates the `Name` field, it sets the `City` field to "Toronto".
The `City` field's `AfterStateUpdated` method will then run, with the supplied value being "Toronto".

<<< @/sandbox/reactivity/reactivity.go#chains{go}

<IridiumDemo id="reactivity-chains" />

### Infinite Loops & Depth Limits
You may wonder what happens if two fields continually update each other, or some cycle appears in your chain. By default, Iridium tracks
visited nodes/fields during a chain, and will have your `Set` call return an error if it detects a cycle
(`circular dependency detected! Field Name is already being updated in this chain...`). The field that closed the loop isn't set again.

Additionally, Iridium will limit the depth of the chain to 20 fields as a safety measure, and `Set` returns an error past that. If you're running into this limit, it's a sign you may have overcomplicated your form.

If you return one of these errors from your `AfterStateUpdated`, the live request fails, see [Errors](#errors).

### Chain Validation
During a live request, Iridium validates the fields the *user* has changed: the one they're editing now, and any they changed earlier on this form. Those errors stay
until they're fixed. Fields you change with `Set` along a chain aren't validated then, so they keep whatever validation state the user last saw.

Everything is validated when the form is submitted. If that save is refused, every field it checked counts as changed, so its errors stay until they're fixed too.

Iridium doesn't validate the entire form during live requests, so a user who has only started on one field isn't shown errors for all the others.

<<< @/sandbox/reactivity/live.go#touched{go}

<IridiumDemo id="reactivity-touched" />

## Client Side Reactivity
Iridium's core focus is on server-side validation & reactivity, however client-side validation & reactivity still has its place.

Iridium natively supports some basic [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input).

For other client-side logic, see the [attributes](../advanced/attributes.md) section.
