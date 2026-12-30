# Forms
Iridium's forms let you define form elements in Go with typed builders: how they look, how they react to the user, where their data comes from and how it's saved.

## Getting Started
Each form and all its dependent structs like fields, layouts, actions, etc. are typed with the struct you provide when instantiating them.

This tells Iridium which model your form operates on. Iridium then uses reflection to read and set that model's fields during
the different phases of your form's lifecycle.

An example explains this best. Here's the underlying model/struct for our form, `Order`:

<<< @/sandbox/forms/order.go#model{go}

And a form that operates over it:

<<< @/sandbox/forms/index.go#intro{go}

<IridiumDemo id="forms-intro" />

`Form()` is a function created through [type generation](../getting-started/code_gen.md). It's equivalent to `form.New[Order](nil)`, but it's aliased to reduce visual noise.

## Form components
A form's `Schema` allows you to list form components that will then be displayed. They are split into two categories:

### **[Fields](./components/fields/index.md)**
* [Text](./components/fields/text.md)
* [Select](./components/fields/select.md)
* [Time](./components/fields/time.md)
* [Radio](./components/fields/radio.md)
* [Range](./components/fields/range.md)
* [Switch](./components/fields/switch.md)
* [Colour Picker](./components/fields/color.md)
* [Text Area](./components/fields/text_area.md)
* [File Upload](./components/fields/file_upload.md)
* [Custom](./components/fields/custom.md)


### **[Layouts](./components/layouts/index.md)**
* [Grid](./components/layouts/grid.md)
* [Card](./components/layouts/card.md)
* [Fieldset](./components/layouts/fieldset.md)
* [Tabs](./components/layouts/tabs.md)
* [Wizard](./components/layouts/wizard.md)
* [Repeater](./components/layouts/repeater.md)

## Naming Components
The names components receive, like `FormInput("Name")`, have special properties and caveats. The examples in this section use this struct:

<<< @/sandbox/forms/naming/settings.go#model{go}

### Binding
To bind a component name to a struct's field, their names must be exact matches, and the struct field *must* be public:

<<< @/sandbox/forms/naming/naming.go#binding{go}

<IridiumDemo id="forms-binding" />

*Fill in all three and submit: Go only receives `Name`.*

A name that doesn't bind is treated as an [orphaned](#orphaned-names) name, so it saves without an error.

### Slice/Array Binding
If you have a fixed number of form components that you want to bind to a slice or array in your struct, use slice/array bindings.

:::tip Undefined size
If your slice has no fixed size, use a [repeater](./components/layouts/repeater.md) instead.
:::
#### Example:
Imagine you have a configuration screen where users can enable 3 different services through toggles.
Using slice bindings lets Iridium automatically insert the appropriate values into a slice for you when the form submits.

<<< @/sandbox/forms/naming/naming.go#slice{go}

<IridiumDemo id="forms-slice-binding" />

:::info Slice length
Each position your form shows saves a value, whether the user changed it or not: switch on only the second service and you'll receive
`[false true false]`. Positions the form doesn't show (a hidden or disabled field, or past the last field) keep the values the record already has.
They only get zero values on a new record, or one whose slice is empty.
:::

A fixed size array will also work:

<<< @/sandbox/forms/naming/naming.go#array{go}

<IridiumDemo id="forms-array-binding" />

:::info HTML standard exception
HTML lets you repeat a form element's name with `[]` appended to indicate an array.

For example, this would normally be valid:

<<< @/sandbox/forms/naming/naming.go#brackets{go}

**Iridium does not support this**. You are required to provide an index inside of your form name.
This is because:
1. Our [reactive](./reactivity.md) forms need unique form component names otherwise Iridium would not understand which component you are referencing.
2. Listing indexes implicitly sets a size limit for slice bindings. If any number of `[]` fields were allowed, a malicious user could send an enormous
amount of content to exhaust your server's resources (Iridium also limits request sizes for this reason).

:::

### Orphaned Names
Form components do **not** need a matching struct field to exist. Orphaned components are very useful for [reactive](./reactivity.md) forms and for use with
your form's hooks.

For example, orphaned components can:
* Provide additional form data that is not directly saved to a model
* Be used to configure other form elements

#### Example:
While the `Over25` switch is never saved to your `Settings` model, it can still be used to prevent ages under 25 from being entered
when it's toggled. See the [rules](./validation.md) & [reactivity](./reactivity.md) sections for more on how this works.

<<< @/sandbox/forms/naming/naming.go#orphaned{go}

<IridiumDemo id="forms-orphaned" />

Your hooks can still read an orphaned value through `ctx.State()` (see [hooks](#form-lifecycle-hooks)). In your [Action](#action), it's there after `ctx.Save()` too.
`Save` resets the field once the `Action` returns, so [AfterAction](#afteraction) no longer sees it.

### Relationships
Names can also represent relationships, which let you source data from embedded structs or database relationships. Here `Person` has a `Car` field:

<<< @/sandbox/forms/relations/relations.go#intro{go}

<IridiumDemo id="relationships-intro" />

*You can learn more about form relationships [here](./relationships.md)*

## Data Sources / Drivers
Forms are usually given a driver, which loads and saves their data for them.
Drivers are bridges between Iridium and a particular data source like a database, in-memory array, file, etc.

See our [drivers](../drivers/data/index.md) section for a better understanding of how to create a driver for your form.

### Registering a driver
You can register a [driver](../drivers/data/index.md) with your form by passing it directly in the `Form()` call. For a GORM-backed
`Order` you'd get the driver with `gormdriver.New[Order](db)`, where `db` is your `*gorm.DB`:

<<< @/sandbox/forms/index.go#register-driver{go}

### Runtime drivers
Drivers can also be resolved at runtime. This is very useful when you start wanting to display relationships between the current and another model,
or when the data source depends on the request.

<<< @/sandbox/forms/index.go#driver-fn{go}

### Driverless forms
**Forms do not require drivers.**
```go
Form() // This form is driverless
```
Driverless forms are useful if, say, you need to update a global configuration variable or need more control than
a standard driver offers.

Driverless forms often require [FillModel](#fillmodel) or [FillState](#fillstate) on the form
in order to fill fields with data. See [hooks](#form-lifecycle-hooks) for more details.

They also need their own [Action](#action): a form's default action saves through its driver, so submitting a driverless form without one fails.

Driverless forms also never load a record for your callbacks: only a driver lets Iridium turn a route value (like an id) into a model.
If you use a driverless form on a page like `/appointments/1/edit`, load the appointment yourself (e.g. with `ctx.Param("id")` inside [FillModel](#fillmodel)).

:::details Driverless Form Example
In this example, we have a basic form that reads and writes to a global singleton `Process` struct called `ProcessStore`.

This allows a user to specify if they want to run a process and how many times they'd like to.

<<< @/sandbox/forms/process/process.go#driverless{go}

<IridiumDemo id="forms-driverless" />

*Submit it, then reload the page: the form fills from `ProcessStore` again.*
:::

---

<br/>

# Common Methods
## Schema
The `Schema` method defines the actual form's schema. It accepts a list of [components](#form-components) to populate the form with:

<<< @/sandbox/forms/index.go#schema{go}

<IridiumDemo id="forms-schema" />

## Schema Columns
A form lays its components out on a grid. By default that grid has **one** column, so every component sits on its own row.
Components can span several columns with `ColumnSpan` & friends, see [fields](./components/fields/index.md#column-span).

### SchemaColumnsFixed
The `SchemaColumnsFixed` method sets the same number of columns at every screen size.

::: code-group
<<< @/sandbox/forms/index.go#columns-fixed{go} [static]
<<< @/sandbox/forms/index.go#columns-fixed-fn{go} [callback]
:::

<IridiumDemo id="forms-columns-fixed" />

### SchemaColumns
The `SchemaColumns` method sets how many columns the form has per breakpoint, using tailwind's responsive [grid-cols classes](https://tailwindcss.com/docs/grid-template-columns).
The keys are `xs`, `sm`, `md`, `lg`, `xl` and `2xl`. Breakpoints you leave out take the value of the next smaller one (`xs` defaults to 1).

::: code-group
<<< @/sandbox/forms/index.go#columns{go} [static]
<<< @/sandbox/forms/index.go#columns-fn{go} [callback]
:::

<IridiumDemo id="forms-columns" />

## Driver
The `Driver` method sets the form's driver:

<<< @/sandbox/forms/index.go#driver-method{go}

:::info Alternative
The driver is generally not set with the `Driver` call, but instead in the `Form` call like so:

<<< @/sandbox/forms/index.go#register-driver{go}
:::

## Disabled
The `Disabled` method will disable the form and all of its components, and hide the submit button:

::: code-group
<<< @/sandbox/forms/index.go#disabled{go} [static]
<<< @/sandbox/forms/index.go#disabled-fn{go} [callback]
:::

<IridiumDemo id="forms-disabled" />

## Card
`Card` places the form inside a bordered card. `CardFn` is the callback variant.

<<< @/sandbox/forms/index.go#card{go}

<IridiumDemo id="forms-card" />

## Submit Button
### SubmitLabel & SubmitTooltip
`SubmitLabel` changes the submit button's text (default "Submit") and `SubmitTooltip` adds a tooltip to it. Both have `Fn` callback variants.

<<< @/sandbox/forms/index.go#submit-label{go}

<IridiumDemo id="forms-submit-label" />

### SubmitButtonFn
`SubmitButtonFn` replaces the submit button with the templ component its callback returns. You own the markup, so make sure it renders a `type="submit"` control.
That goes for Iridium's own button block too: it renders `type="button"` unless you give it a type (`Attributes(templ.Attributes{"type": "submit"})`).

<<< @/sandbox/forms/index.go#submit-button{go}

<IridiumDemo id="forms-submit-button" />

### HideFooter
`HideFooter` removes the form's footer, submit button included. Handy for display-only forms. `HideFooterFn` is the callback variant.
It only hides the button: the server still accepts a submit. For a form that must refuse saves, use [Disabled](#disabled) or `Operation("view")` (see [Other options](#other-options)).

<<< @/sandbox/forms/index.go#hide-footer{go}

## Requires Confirmation
`RequiresConfirmation` asks the user to confirm before the form's [Action](#action) runs. The dialog only opens once validation has passed.
`ConfirmationTitle` and `ConfirmationMessage` change its text, and all three have `Fn` callback variants.

<<< @/sandbox/forms/index.go#confirmation{go}

<IridiumDemo id="forms-confirmation" :min-height="260" />

## After a submit
After a successful submit, Iridium reloads the page's content so it shows the saved data. You can change that:

* `DisableReloadAfterSubmit()` keeps the submitted form in place instead.
* `RerenderAfterSubmit()` sends the form back with the state your hooks left it in, which is useful for summaries or previews that are part of the form.
* `ReloadModalParentAfterSubmit()` reloads the page hosting a modal form, rather than refreshing its table.
* A hook that calls `ctx.RefreshWidget("books")` [refreshes that widget](../widgets/index.md#refreshing-a-widget) instead, and leaves the rest of the page in place.

A reload starts the page's other forms afresh: text your user typed in their inputs stays, but a date, a choice in a select and an added repeater row are gone.

A create form that stays on its page once it has created a record comes back as a fresh create form, ready for the next record.

A redirect from your hooks (e.g. `ctx.Redirect(...)`) always wins.

<<< @/sandbox/forms/index.go#rerender{go}

<IridiumDemo id="forms-rerender" />

## Success Notification
Once [Action](#action) and [AfterAction](#afteraction) have succeeded, the form sends its success notification. There's none by default; set one for a
single form with `SuccessNotification`, or for every form with `DefaultFormSuccessNotification` on your Iridium app. `DisableSuccessNotification()`
turns it off for one form. Notifications you send yourself from hooks are unaffected.

<<< @/sandbox/forms/index.go#success-notification{go}

<IridiumDemo id="forms-success-notification" />

## Other options
* `Operation("create" | "edit" | "view" | ...)` tells the form what it's for, see [Operation](#operation).
* `WarnOnUnsavedChanges()` asks users before they leave a form with unsaved edits, or close its modal. A link, Back and Forward ask in Iridium's own dialog, once, and cancelling keeps the form as it was. Closing or reloading the tab asks in the browser's dialog.
* `ID` and `IDPrefix` give the form an id the server can address, and `WarnOnRecordChange` warns editors when someone else saves the record, see [SSE](./sse.md).

### Operation
`Operation` tags the form with a string, which your callbacks read as `ctx.Operation`. Iridium's generated pages already set it. Use a value of your own if you like; these mean something to Iridium:

| Operation | What it does |
|-----------|--------------|
| `"create"` | The form has no record, whatever its route names. It starts empty, or from [FillModel](#fillmodel), and saving creates |
| `"edit"` | The form loads the record its route names, and saves into it |
| `"view"` | Like `"edit"`, with every field disabled. The server refuses its submits and live updates (a `400`) |
| *not set* | The form loads the record its route names, if there is one, and saves into it. Otherwise it creates |

In a `"create"` form `ctx.GetRecordID()` is empty. `ctx.Param("id")` still reads the route, so a form that adds a comment to a post gets the post's ID there.

On an edit form, a field on the record's key (its `ID`, or a field its `GetID()` reads) is [read-only](./components/fields/index.md#readonly): a save never moves a record to another key. A create form lets the user type it. To rename keys, write an [action](../actions/index.md) that updates the key with your own query.

:::warning Newer than v0.4.0-alpha.2
Up to v0.4.0-alpha.2, a `"create"` form on a route with a record still loads that record and saves over it. See [Unreleased](../getting-started/versions.md#unreleased).
:::

<br/>

___

<br/>

# Form Lifecycle Hooks
Forms have a series of hooks that allow you to further control the form's different lifecycles.

Every hook receives the form's context, a `*ctxform.FormSubmit[T]` (from `github.com/goiridium/iridium/core/context/ctxform`). The most useful parts of it are:

| Method | What it does |
|--------|--------------|
| `ctx.FormModel()` | Builds a fresh `*T` from the form's current values (on top of the loaded record, if there is one) |
| `ctx.Save()` | Saves `FormModel()` through the form's driver: updates when editing a record, creates otherwise. Returns the driver's model. If the record was deleted after the form loaded it, the error wraps `driver.ErrNotFound`, and returning it answers the request with a 404 |
| `ctx.Record()` | The record the form is editing, loaded by the driver or [FillModel](#fillmodel). `nil` on a create form, unless `FillModel` returns one |
| `ctx.State()` | A read-only snapshot of the form's values, by path: `ctx.State().Get("Email")` |
| `ctx.SetStateValue(path, value)` | Sets a field's value, e.g. `ctx.SetStateValue("Quantity", formstate.Present("1"))` |
| `ctx.ClearState(path)` / `ctx.ResetState(paths...)` | Empties a field / forgets fields' values |
| `ctx.Halt(msg)` | Stops the lifecycle and shows `msg` to the user, see [Halt](#halt) |
| `ctx.Operation`, `ctx.GetRecordID()`, `ctx.Param(name)` | The form's operation, the record's id, and route values |

Forms have three core lifecycles:
1. Load - Load the initial form and populate the fields
2. Submit - Submit the form
3. Live - Perform a [live](./reactivity.md#live) request

Different lifecycles run different hooks sequentially:

| Lifecycle | Hooks, in order                                                                                                                                                                                                                                                                      |
|-----------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Load      | [FillModel](#fillmodel) (or the driver loads the record)<br/>[FillState](#fillstate)<br/>[MutateStateBeforeFill](#mutatestatebeforefill)<br/>each field's [MutateStateBeforeFill](./components/fields/index.md#mutatestatebeforefill)<br/>[AfterFill](#afterfill) |
| Submit    | [MutateStateBeforeValidation](#mutatestatebeforevalidation)<br/>each field's [MutateStateBeforeValidation](./components/fields/index.md#mutatestatebeforevalidation)<br/>field [rules](./validation.md)<br/>[BeforeAction](#beforeaction)<br/>[Action](#action)<br/>[AfterAction](#afteraction)<br/>[success notification](#success-notification) |
| Live      | Only runs field level hooks, like [AfterStateUpdated](./reactivity.md#afterstateupdated)                                                                                                                                                                                             |


*If any hook returns an error or fails, it short-circuits the execution and returns an error to the client. If any field fails its rules, the submit stops before `BeforeAction` and the user sees the field errors.*

For what Iridium checks before any of these hooks run, see [How Forms Work](./advanced.md).


## Data Hooks
Used to define where the form's initial data comes from.

### `FillModel`
`FillModel` lets you provide the model the form starts from: one you create, or source from elsewhere. Iridium turns it into the fields' values for you.
It replaces the driver's record lookup, and whatever it returns is also what `ctx.Record()` gives your other callbacks.

It's the preferred way to load data into a driverless form, since it lets Iridium handle the struct -> field value conversion for you.

<<< @/sandbox/forms/index.go#fill-model{go}

<IridiumDemo id="forms-fill-model" />

:::info Zero values
The form shows the model as it is, zeros included: a `Quantity` of `0` renders as `0`. If a field should start empty (showing its `DefaultValue`, say), leave it empty
in the model, e.g. with a nil pointer. Only a form for a new record *without* `FillModel` skips zero values, since its model is the empty struct.

A record your driver loads keeps its empty values too: they don't turn into the field's [DefaultValue](./components/fields/index.md#defaultvalue).

A new record is stored as its form shows it: a switch left off as `false`, a typed `0` as `0`, and a slider nobody moved as the value it starts at. That goes for a database column
with a [default of its own](../drivers/data/gorm.md#column-defaults) too, which only fills in a field left empty.
:::

### `FillState`
`FillState` runs once on the initial render, after the record (if any) has been loaded. Use it to set individual fields' starting values by path with
`ctx.SetStateValue`, `ctx.ClearState` and friends. It's also how you fill [orphaned](#orphaned-names) fields.

<<< @/sandbox/forms/index.go#fill-state{go}

<IridiumDemo id="forms-fill-state" />

## Hydration Hooks
These hooks relate to filling schema components with data.

### `MutateStateBeforeFill`
Modify the loaded values before they are rendered into the fields (e.g., force a value, normalize input, format strings).

<<< @/sandbox/forms/index.go#mutate-before-fill{go}

<IridiumDemo id="forms-mutate-before-fill" />

*Fields have their own [MutateStateBeforeFill](./components/fields/index.md#mutatestatebeforefill), which runs right after this one.*

### `AfterFill`
Runs once every field has its starting value, just before the form is rendered.

<<< @/sandbox/forms/index.go#after-fill{go}

## Validation Hooks
Validation hooks relate to validating each form's fields during submission. Fields contain their own [rules](./validation.md) to check their validity, but these are additional hooks that allow you to change all the fields together prior to validation.

### `MutateStateBeforeValidation`
`MutateStateBeforeValidation` allows you to change the form's values before your fields' rules run.

<<< @/sandbox/forms/index.go#mutate-before-validation{go}

<IridiumDemo id="forms-mutate-before-validation" />

*Type `Ada@Example.com` and submit: the address is in lower case before `EndsWith("@example.com")` checks it.*

Text inputs already drop the [spaces around what's typed](./components/fields/text.md#spaces), so you don't need this hook for that.

## Action Hooks
These hooks **only run on a final submission** (e.g., clicking **Submit**) and **after** your fields' validation rules & your form's validation hooks have passed.

### `BeforeAction`
`BeforeAction` is a hook that runs just before the [Action](#action) callback is called. Returning an error aborts the submit.

<<< @/sandbox/forms/index.go#before-action{go}

<IridiumDemo id="forms-before-action" />

`BeforeAction` is a great place to do any final clean-up before calling [Action](#action). Values you set here are validated again before `Action` sees them.

### `Action`
The primary operation to perform once the form is submitted. Usually, you'd call your driver to persist the model here, but you can do anything. If you're using a driverless form,
here is where you might pass your model to a processing function, or store it in memory.

<<< @/sandbox/forms/index.go#action{go}

<IridiumDemo id="forms-action" />

If you don't set an `Action`, the form saves through its driver, which is the same as writing:

<<< @/sandbox/forms/index.go#action-save{go}

:::info Drivers
Often you'll call `ctx.Save()` here to create/update your model. The driver you instantiated your form with is passed all the way through to the `ctx` for that purpose
(as `ctx.Driver`, if you want to call it yourself).

If you built your create/edit pages off our templates, they already save through your driver.
:::

### `AfterAction`
Runs after [Action](#action), if [Action](#action) did not return an error. Returning an error here doesn't undo `Action`'s work.

This is a good place to write a log statement, send a [notification](../notifications/index.md), or issue a redirect using the `ctx`:

::: code-group
<<< @/sandbox/forms/index.go#after-action{go} [notification]
<<< @/sandbox/forms/index.go#after-action-redirect{go} [redirect]
:::

<IridiumDemo id="forms-after-action" />

:::warning Model mutations in Action
Be mindful of model state changes that occur during Action, especially when using a database driver.

`ctx.FormModel()` builds the model from the form's values. It is not the version after the database operation. For example, GORM may set IDs, timestamps
and defaults while saving.

If your logic depends on the model's final persisted state, use the model `ctx.Save()` returns: it's the one the driver handed back.
After a successful `Save`, `ctx.Record()` returns it too, including in `AfterAction`.

<<< @/sandbox/forms/index.go#action-saved-model{go}
:::

### What a submit checks
Every submit checks the form again as it runs: the page's access, the form's `Disabled`, each field's visibility and rules, and a select's options. So if a user's
permissions change while they have a form open, the submit follows the new ones.

A couple of things still come from the moment the form was shown:
* A read-only `Dehydrated` field saves the value it had when the form was rendered. If a value must be current when it's saved (a price, a status), work it out in `Action`.
* Submitting a create form twice creates two records, just like filling it in twice would. If that matters, check for an existing record in `Action`.

### `Halt`
Any hook (and any field callback) can stop the lifecycle with `ctx.Halt(msg)`. Iridium shows `msg` to the user as a danger notification, so write it for them,
not for your logs. A halted submit's notification is titled "Action failed" with `msg` beneath it; a halt anywhere else (a live update, a fill, an upload) uses `msg` as the title. Return its result to stop right away:

<<< @/sandbox/forms/index.go#halt{go}

<IridiumDemo id="forms-halt" />

*Submit the form: the save is refused, the form comes back with the user's input in place, and the message shows as a notification.*

A `Halt` from [BeforeAction](#beforeaction), [Action](#action) or [AfterAction](#afteraction) answers like a failed validation (a `422`):
nothing after it runs, no [success notification](#success-notification) is sent and the page stays where it is. The response also carries
an `X-Iridium-Halt: true` header, so a test (or a client that isn't htmx) can tell a halt from a validation failure.

A `Halt` from a [live](./reactivity.md#live) hook (such as [AfterStateUpdated](./reactivity.md#afterstateupdated)) works the same way: the form
is re-rendered with the user's change in place, and your message is the only notification. The response is a `200` with the same `X-Iridium-Halt: true` header.

<<< @/sandbox/forms/index.go#halt-live{go}

<IridiumDemo id="forms-halt-live" />

*Type an email and pause: the lookup fails, and what you typed stays put.*

Use `Halt` for problems the user can't fix by editing the form (a failed network call, a broken invariant). For a problem with one field's value, fail that
field's [rules](./validation.md) instead, so the user sees it next to the field.
