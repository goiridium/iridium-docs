# Reactivity
When you define a form with components & layouts, Iridium uses your definition to create a navigable component tree at run time to handle your form's request lifecycles.

This allows you to write reactive callbacks on your form components that can navigate and mutate different form elements when a user interacts with them. 

Users then
will see these changes *live* as they interact with your form. On a reasonably fast connection, it will appear like field validation & reactivity is happening client-side, while it actually happens
server-side.

:::tip Try it on this page
Every example below is a real Iridium form, answered by Iridium compiled to WebAssembly and running in your browser. The log under each one lists the requests your interactions send, the same requests your server would see.
:::

### Benefits
* A server-side based reactive form requires you the developer to only write field level validation and reactivity one time (on the server in Go), rather than twice (once in JS on the client for reactivity and validation, and then once in Go for validation).
  * Since you only write field validation on the server, there can be no mismatch between client/server side validation which helps prevent regressions & bugs.

### Drawbacks
* Server-side reactivity is generally limited by how fast your network connection is. On slow connections, your form can take a bit to update after a user has interacted with it.

### When to use Reactivity
* Validate a field's data as a user interacts with it to immediately notify them if they have made an invalid choice.
* Display/Hide certain form elements based on the state of others.
* Mutate the current and other form values based on the state of your form.


## AfterStateUpdated
Form fields contain an `AfterStateUpdated` hook that allows you to write a custom callback that uses the current request to mutate its own value and the values of other fields.

Your callback receives the field's current state and returns the state the field should have afterwards.

:::info Live
After writing a `AfterStateUpdated` method, if you want user input on that form element to trigger its callback in a *live* manner, you'll need to include the `Live()` method on your field. See more about `live` fields [here](#live).

A field that is `Disabled` or `ReadOnly` (or made so by `DisabledFn`/`ReadOnlyFn`) won't send live requests, even with `Live()`.
:::

### Mutate the current value
Here we've set up this `FormInput` to always upper case whatever text is written into it:

<<< @/sandbox/reactivity/reactivity.go#uppercase{go}

<IridiumDemo id="reactivity-uppercase" />

### Validation
When a user changes a `Live` field, its `AfterStateUpdated` method will *never* run if the value they entered does not pass that field's rules/validation hooks. Iridium skips the
callback and shows the user the validation error instead.

This check is about what the *user* sent. A value you pass to [Set](#set) comes from your own code, so the target field's rules don't run before its `AfterStateUpdated` does
along a [chain](#chains) (though `Set` does refuse a value the field [can't hold](#target-types)). If you need a value you can trust from another field, read it with [Get](#get), which always validates.

:::details More on this...
Why do this?

Imagine you're building a page to allow your users to read your app's logs. Perhaps this is an internal company tool and you want your devs to see the logs, but they aren't
allowed ssh access to the actual box.

Take a look at this following setup. Imagine for a moment that `AfterStateUpdated` ran no validation what-so-ever before calling your provided method. Well-mannered users could 
only select a file name from your "logs/" directory, that is then appended to the log path like "logs/2025-01-01.log" and the content is read and passed back.

Of course, someone could try to craft a custom form submission with the value for "file" being a completely different filename/path.

You as the developer of an Iridium app, already specified the available options for this select as 
*whatever is in the logs/ directory* when you used `OptionsFn`, and so you probably expect whenever you use that `state` value passed into your `AfterStateUpdated` method to actually read the file,
that it's one of the options you gave in `OptionsFn`.

Hence this is why we always validate at the boundary before passing you a value.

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

## State Types
Behind the scenes, Iridium stores all form values as string arrays `[]string`. This is inline with how HTML forms work, and the `url.Values` variable in Go's `net/http` package which you generally parse your form data into.

However, working with string arrays directly to set default values, or read field values, would require you to write ugly type casting code everywhere if you intend to do anything useful.

Example:

<<< @/sandbox/reactivity/reactivity.go#no-casting{go}

To avoid this, you can indicate to Iridium the value type for a form component through its different configuration methods and allow it to automatically cast your values for you.

For example, cast your `FormInput` with a call to its `Integer()` method, and it now provides and accepts `int` values instead of `string` values.

<<< @/sandbox/reactivity/reactivity.go#casting{go}

<IridiumDemo id="reactivity-casting" />

You can imagine the usefulness of this, particularly when dealing with a date/time input that already casts a nice array of dates for you to work with.

**Notes:** 
* Of course, inside of Iridium, that `int` is still a `[]string`, but working with [State Types](#state-types) gives you a much nicer developer experience.
* Also, while the first example is ugly since it requires you to write type casting code, it still works fine.

### Typing 'gotchas'
There are a few things to keep in mind when working with type casting.

#### 1. Order Matters
We recommend you write type-dependent methods after calling type mutating methods. 

For example, a `FormInput` for an integer should 
have its `Integer()` method be placed first in the chain.
This allows Iridium to correctly recast your form component with an appropriate type.

<<< @/sandbox/reactivity/reactivity.go#order{go}

#### 2. Empty/Default Single Values
Iridium can struggle to understand when a user input should be considered `null` or the type's default value.

For example, for a `FormInput` marked as `Integer`, does a blank string represent `0` or `null`? Furthermore, should it run the `AfterStateUpdated` callback with a blank string which is type corrected to `0`? If you return the state,
then a blank string magically becomes `0` on your form!

Today, Iridium always runs a typed `AfterStateUpdated` on blank entries and hands it the type's default value. In the [State Types](#state-types) example above,
clear the Age field and the callback receives `0`, so the field comes back as `1`.

`string` and array types aren't ambiguous: they are simply passed blank strings or arrays with lengths of 0.

To tell a blank entry apart from a real `0`, use `AfterStateUpdatedArr`. It works exactly like `AfterStateUpdated`, but does no type casting on your behalf: you get, and return,
the field's raw `[]string`.

<<< @/sandbox/reactivity/live.go#blank{go}

<IridiumDemo id="reactivity-blank" />


## Set
The `Set` method allows you to set the value of another form field. `Set` is a generated method that is received from [type generation](../getting-started/code_gen.md).

Set accepts 4 pieces of information:
* The current field context.
* The path to the field you want to set.
* The value you want to set it to.
* A generic type. (Optional via inference)

It returns an `error`, and changes nothing, if the target can't hold the value (see [Target Types](#target-types)), or if the [chain](#chains) it starts runs into a problem, like a cycle.
A path that doesn't lead to a field is treated as a typo, see [Pathing](#pathing).

### Basic Set Example
Here is a basic example of setting the value of a `FormInput` based on the value of another field.

<<< @/sandbox/reactivity/reactivity.go#set{go}

<IridiumDemo id="reactivity-set" />

### Set Types
`Set` accepts a generic type parameter, to allow you to set the value of a field to a specific type. This type is inferred by Go based on the type of the value you pass to it, so it
can be omitted to save you some typing.

<<< @/sandbox/reactivity/reactivity.go#set-types{go}

#### Target Types
*A `Set` type should match the target field's type.*

*Int Target Example:*

<<< @/sandbox/reactivity/reactivity.go#set-int{go}

<IridiumDemo id="reactivity-set-int" />

*Array Target Example:*

<<< @/sandbox/reactivity/reactivity.go#set-array{go}

<IridiumDemo id="reactivity-set-array" :min-height="300" />

:::info Type Targets at Compile Time
Without more advanced code generation (that may come in the future), Iridium can not enforce correct type targets at compile time.
Please keep this in mind when mutating the underlying type of a targeted field. If a `FormInput` is marked as `Integer`, or `Float`,
you should update `Set` calls targeting it to correctly match its type, and so on for other fields.

`Set` does catch a mismatch when it runs, though: a value the target can't hold (`"abc"` for an `Integer()` input, a value its model field would refuse, a time a
time field can't read) makes `Set` return an error and leaves the target as it was. A typed value is written the way the target writes its values, so a `time.Time` lands in the target's time zone.
:::

Since `Set` can refuse a value, check its error when the value comes from the user:

<<< @/sandbox/reactivity/reactivity.go#set-refused{go}

<IridiumDemo id="reactivity-set-refused" />

*Type `abc`, then `42`, into TypedAge.*

## Get
The `Get` method allows you to retrieve the value of another form field. `Get` is a generated method that is received from [type generation](../getting-started/code_gen.md).

Get accepts 3 pieces of information:
* The current field context.
* The path to the field you want to retrieve.
* A generic type.

### Basic Get Example
Here is a basic example of retrieving the value of a `FormInput` based on the value of another field.

<<< @/sandbox/reactivity/reactivity.go#get{go}

<IridiumDemo id="reactivity-get" :min-height="300" />

*Tip: It'd be a good idea here to also use `Get` inside of `DisabledFn` callback to force a user to select an honorific before entering their name.*

### Get Raw
`Get` not only returns the value of the targeted field, but it also runs any [validation/rules](./validation.md) attached to it. If a targeted field fails validation, an error will be returned.

To retrieve the raw value of a field without running any validation, use `GetRaw`. It has an identical signature to `Get`. Just make sure you're careful to validate the raw value if you intend to use it 
for anything sensitive, and you don't trust your users.

A field's callbacks can read the field's own value this way too (say, in its `LabelFn`): they get the value it holds right now.

<<< @/sandbox/reactivity/reactivity.go#get-raw{go}

:::details Why Validate?
Imagine `Get` did not validate the value before returning it.

See if you can spot the security vulnerability in the following example. Keep in mind that `OptionsUnordered` applies an [implicit](./validation.md#implicit-rules) validation rule so that the only
accepted values are the keys of the map. The server will verify that for you.

<<< @/sandbox/reactivity/reactivity.go#why-validate{go}

*Answer:*

Just because the client and server verify that "folder A" and "folder B" are the only valid options doesn't mean a user couldn't submit their own custom form values with, for example,
"folderC" as the value of "folder". That would fail validation for the "folder" field and warn the user, but your `Get` call would still return "folderC" and end up 
uploading a file to a folder you didn't intend. You would (reasonably) assume when developing that if you said only 2 options are available, you'll only ever get one of the two when using `Get`.
That is why `Get` validates the value before returning it.

TL;DR: If you trust your users, feel free to use `GetRaw` to retrieve the raw value of a field if you need it. Otherwise, you should always use `Get`.

It's also worth mentioning that if you read your context's [FormValues](#data) directly, all those values are RAW and unvalidated. This is nice to have for reading lots of fields at once and sidestepping
Get, but these values are unvalidated since they are literally what the request posted to your server + any mutations applied by you. Point being, please be mindful that the safe way to fetch values is always using `Get`, 
and any other approaches do leave you vulnerable to a crafted form post by an attacker.
:::

## Set/Get in Callbacks
`Get` is not limited to your `AfterStateUpdated` hook. It can be used in any field's configuration callbacks to retrieve values from other fields.

You can set the label of a field based off another, hide a section based on another, or a multitude of other things.

*All field callbacks are re-evaluated on each render. See more about this in the [live](#live) section.*

Keep `Set` inside `AfterStateUpdated` though. Configuration callbacks like `LabelFn` run on every render, and some renders are read-only, where `Set` just returns an error.

### Example
Here we're going to simply change the label of a text area to match a chosen job.

<<< @/sandbox/reactivity/reactivity.go#callbacks{go}

<IridiumDemo id="reactivity-callbacks" :min-height="260" />


## Pathing
Navigation is done by providing a path to [Get](#get)/[GetArr](#getarr) & [Set](#set)/[SetArr](#setarr).

Paths work like directories, starting from the layout your field sits in. A name steps into a field or layout and `..` steps out of one. A path of just `.` is the field itself, while a leading `./` (as in `./Details/LastName`) changes nothing.
There are no absolute paths: to reach the top of your form, climb out with `..` (extra `..` at the top are ignored). Repeaters add their row index to the path, see
[repeater reactivity](./components/layouts/repeater.md#reactivity).

A path that doesn't lead to a field is a bug in your form, not something your users can cause. With `EnableInternalAsserts` on (the default in development), Iridium panics
so you spot the typo straight away; otherwise it logs the problem and `Get`/`Set` return an error.

### Inward
In this example, we'll navigate into a `FormGrid` to set a value:

<<< @/sandbox/reactivity/reactivity.go#path-inward{go}

<IridiumDemo id="reactivity-path-inward" />

### Outward
In this example, we'll navigate out of a grid, to set a field on the main form

<<< @/sandbox/reactivity/reactivity.go#path-outward{go}

<IridiumDemo id="reactivity-path-outward" />

### Relative
Pathing is relative, so if two elements are within the same layout, they can directly reference each other:

<<< @/sandbox/reactivity/reactivity.go#path-relative{go}

<IridiumDemo id="reactivity-path-relative" />

[//]: # ()
[//]: # (This examples shows how to navigate your tree to access different fields.)

[//]: # (* `Name` -> navigates into the details grid to find the last_name via `./details/last_name`)

[//]: # (* `First Name` -> navigates up & out of the grid to the name component to get it's value)

[//]: # ()
[//]: # (**Note**: If last_name wanted to access the first_name field, it could do so with `ctx.Get&#40;"first_name"&#41;` since it's pathing is relative to itself. )

[//]: # ()
[//]: # (:::tip Tip)

[//]: # (Notice how the last_name field inside the grid has it's data pushed to it via the name's `Set` call, and the first_name field fetches the name via it's `Get` function? You're able to pass data around in different ways within your form.)

[//]: # ()
[//]: # (**Note:** `first_name`'s `LabelFn` function is re-run on each render, hence it will always check the `name` field before formatting it's own value.)

[//]: # (:::)

## Chains
When using `Set`, inside one form element to set the value of another, it will also run any `AfterStateUpdated` methods attached to that form element
(the target doesn't need to be `Live`). This chain will continue for as many fields exist with `AfterStateUpdated` methods that set each other's values.

### Example
In this example, if a user updates the `name` field, it will then set the `city` field to "Toronto".
That `city` field's `AfterStateUpdated` method will then run, with the supplied value being "Toronto".

<<< @/sandbox/reactivity/reactivity.go#chains{go}

<IridiumDemo id="reactivity-chains" />

### Infinite Loops & Depth Limits
You may question what happens if two fields continually update each other, or some cycle appears in your chain. By default, Iridium tracks
visited nodes/fields during a chain, and will have your `Set` call return an error if it detects a cycle
(`circular dependency detected! Field Name is already being updated in this chain...`). The field that closed the loop isn't set again.

Additionally, Iridium will limit the depth of the chain to 20 fields as a safety measure, and `Set` returns an error past that. If you're running into this limit, it's a sign you may have overcomplicated your form.

If you return one of these errors from your `AfterStateUpdated`, the live request fails, see [Errors](#errors).

### Chain Validation
When a user interacts with a form component via a `live` request, Iridium runs the validation for the fields the *user* has changed: the one they're editing now, and any
they changed earlier on this form. These validation errors will be displayed to the user, and will re-run on all future live requests until they are cleared.

Fields you change with `Set` along a [chain](#chains) aren't validated during the live request, so they keep whatever validation state the user last saw. Everything is
validated when the form is submitted.

Iridium does not validate the entire form during live requests to avoid blasting the users with errors, if they start editing only one field.

<<< @/sandbox/reactivity/live.go#touched{go}

<IridiumDemo id="reactivity-touched" />

## Live
The `Live` method applies [attributes](../advanced/attributes.md) to your form field that will trigger a request to the server when interacted with. 

For certain form elements the request is triggered
with no delay (say for switches, radios, selects, single date/time pickers, etc.), and for the ones you type into (`FormInput` and `FormTextArea`), the live request is triggered after a [debounce](#debounce).

Any field marked `Live` will run its [AfterStateUpdated](#afterstateupdated) hook when triggered.

If the user changed other fields since the last live request, their values ride along with it, and any of those fields that are `Live` run their `AfterStateUpdated` hooks too.

### Live Attributes
The attributes applied to a live field are similar to the following:

```html
<input name="Name"
    data-iridium-live-field="Name" data-iridium-live-policy="replace"
    hx-post="/admin/users/form/live?feid=iridium-22960f66"
    hx-trigger="input changed delay:500ms"
    hx-target="closest form" hx-swap="outerMorph"/>

<!-- For inputs like a switch, there is no included delay: hx-trigger="change" -->
```

Each live request re-renders your whole form on the server, and the response is morphed into the page, so what the user is typing and where their cursor sits are kept.
While a request is in flight, text fields stay editable and their newest value is sent once it finishes. Switches, selects and other click-to-change fields are locked until it does.

### Debounce
Fields you type into wait for the user to stop typing before sending their live request. That wait comes from the global
[InputDebounceMs](../getting-started/global_config.md#input-debounce) setting, which is `500`ms by default.

Override it per field with `DebounceMs` (or `DebounceMsFn`). `0` sends a request on every keystroke.

<<< @/sandbox/reactivity/live.go#debounce{go}

<IridiumDemo id="reactivity-debounce" />

`DebounceMs` only affects `FormInput` and `FormTextArea`. Other fields accept it, but they send their live request as soon as they change.

A field without a `DebounceMs` of its own reads `InputDebounceMs` each time it renders, so the setting applies wherever you build your forms (a package-level `var` or
an `init` function included).

### LiveFn
Like most field options, `Live` has a callback version. `LiveFn` is re-evaluated on each render, so a field can become live (or stop being live) as the form changes.

<<< @/sandbox/reactivity/live.go#live-fn{go}

<IridiumDemo id="reactivity-live-fn" />

#### Custom Live Triggers
Using Iridium's [attributes](../advanced/attributes.md) you can customize the triggers for your live requests by passing a different "hx-trigger" value to overwrite the default.

For example, some users may type particularly slowly into a `FormInput` field and cause unwanted requests to the server.
You could therefore, change the live trigger from a debounce to a lose-focus event: `"blur"` fires whenever the user leaves the field, while `"change"` only fires when they leave it after changing it.

<<< @/sandbox/reactivity/reactivity.go#live-trigger{go}

<IridiumDemo id="reactivity-live-trigger" />

:::warning Warning
Certain fields handle network requests differently due to their complexity. For example, a `FormSelect` manages its own network requests inside an Alpine.js component.
For V1 of Iridium, these are not overridable using attributes and require [component overriding](../advanced/overriding/index.md).
:::

### Live for validation
If a field does not include a [AfterStateUpdated](#afterstateupdated) hook, `Live` can still be applied to trigger that field's validation lifecycle after it receives some input to provide a warning to 
the user if they have entered incorrect information.

<<< @/sandbox/reactivity/reactivity.go#live-validation{go}

<IridiumDemo id="reactivity-live-validation" />

### Live for form re-renders
`Live` is also useful for re-evaluating your form. When you customize form components with dynamic callbacks, like `LabelFn`, those are re-evaluated on each render,
and every live request re-renders the whole form, not just the field that changed.

This really allows your form elements to be dynamic. A particularly useful example is triggering the hidden state of a `FormGrid` based on the value of another field.

<<< @/sandbox/reactivity/reactivity.go#rerender{go}

<IridiumDemo id="reactivity-rerender" :min-height="260" />


## FieldContext
The field context provides useful methods for mutating your form within the [AfterStateUpdated](#afterstateupdated) method, and for reading it in any field callback.

Its methods work with raw strings. The generated [Set](#set) & [Get](#get) are typed wrappers around them, and behave the same way: setting a field runs its
[chain](#chains), and getting one validates it first.

### Set
The FieldContext's `Set` method can be used to set the values of other fields. *This is a wrapper for [SetArr](#setarr).*

A basic example is as follows. When the user updates the field "name", it will set another form field called "First Name" with the first word in the name.

<<< @/sandbox/reactivity/context.go#ctx-set{go}

<IridiumDemo id="reactivity-ctx-set" />

### SetArr
The FieldContext's `SetArr` method is used to set all of a field's values:

<<< @/sandbox/reactivity/context.go#ctx-set-arr{go}

<IridiumDemo id="reactivity-ctx-set-arr" :min-height="260" />

:::info  Set or SetArr?
All values for the form, including fields that support one or many values, are stored as `[]string` behind the scenes.

`SetArr` allows you to directly set that `[]string` value for each form element, which is necessary if the form element you are mutating has multiple values. [Set](#set-1) is just a convenience
wrapper when your targeted field only supports one value (like a switch).
:::


### Get
The FieldContext's `Get` method is used to fetch a value from another form field. *`Get` is a wrapper for [GetArr](#getarr).*

<<< @/sandbox/reactivity/context.go#ctx-get{go}

<IridiumDemo id="reactivity-ctx-get" />

*This is example is a bit contrived. You'd also want `FormSwitch("UpperCase")` to uppercase everything when toggled as well.*

`Get` returns an error when the targeted field is empty, where `GetArr` just hands you an empty slice.

### GetArr
`GetArr` will return all the values of your targeted field:

<<< @/sandbox/reactivity/context.go#ctx-get-arr{go}

<IridiumDemo id="reactivity-ctx-get-arr" :min-height="260" />

:::info  Get or GetArr?
All values for the form, including fields that support one or many values, are stored as `[]string` behind the scenes.

`GetArr` allows you to directly get that `[]string` value for each form element, which is necessary if the form element you are targeting has multiple values. [Get](#get-1) is just a convenience
wrapper when your targeted field only supports one value (like a switch).
:::

`GetRaw` and `GetRawArr` are the same, minus the validation. See [Get Raw](#get-raw).

### Data
`FormValues` returns everything your form currently holds as `url.Values`: what the browser posted, plus any changes your callbacks have made so far.
It's a copy, so changing it doesn't change your form (use [Set](#set) for that).

These values are RAW and unvalidated, so the same warning as [Get Raw](#get-raw) applies.

<<< @/sandbox/reactivity/context.go#ctx-data{go}

<IridiumDemo id="reactivity-ctx-data" />

### Model
`Record` returns the record your form is editing, loaded through your form's [driver](../drivers/data/index.md). On a create page there's no record yet, so you get `nil`.
This is the saved record, not what the user has typed: for that, use [Get](#get).

<<< @/sandbox/reactivity/context.go#ctx-model{go}


## Client Side Reactivity
Iridium's core focus is on server-side validation & reactivity, however client-side validation & reactivity still has its place. 

Iridium natively supports some basic [HTML input rules](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input) and will support better Alpine.js hook integration in the future.

If you need access to client-side logic today, you'll need to read through our [attributes](../advanced/attributes.md) section.
