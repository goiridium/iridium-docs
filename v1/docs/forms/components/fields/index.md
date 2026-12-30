# Fields
Fields are the form components your users type, pick or upload values with.

Iridium includes the following for you:
* [Text](./text.md)
* [Select](./select.md) 
* [Date Time](./time.md)
* [Radio](./radio.md)
* [Range](./range.md)
* [Switch](./switch.md)
* [Colour Picker](./color.md)
* [Text Area](./text_area.md)
* [File Upload](./file_upload.md)
* [Key Value](./key_value.md)
* [Custom](./custom.md)

To show a value rather than edit it, see [Display Fields](../display/index.md).

# Common Methods
Every field shares the methods below, except the [Custom](./custom.md#common-methods) and [Key Value](./key_value.md#common-methods) fields, which have a subset.
Almost every method has a callback variant ending in `Fn`, which receives the field's context (`*ctxform.Field[T]`) and is resolved on every request.

A callback can run more than once in a request. When a user changes a field, for example, Iridium checks the change against the form as it was and as it is now, then shows the result, and runs that field's callbacks each time. So keep them quick, and don't let them change anything.

## Label
Set the label of your component.

By default, the label is your field's name in words: `FormInput("FirstName")` is labelled *First name*, `CategoryID` *Category ID* and `Address.City` *City*. A name that isn't a Go name, like `Paid?` or `Full name`, is shown as you wrote it.

`Label("")` shows no label, and no asterisk on a [required](#required) field. A screen reader still needs a name for the input, so it reads the field's name in words. To give it another, set `Attributes(templ.Attributes{"aria-label": "Search the archive"})`.

::: code-group
<<< @/sandbox/fields/common.go#label{go} [static]
<<< @/sandbox/fields/common.go#label-fn{go} [callback]
:::

<IridiumDemo id="fields-label" />

## Tooltip
`Tooltip` adds a small info icon next to your label, which shows your text on hover (or keyboard focus). It stays open while the pointer is on it, so your user can move onto it and read it at any zoom. Put longer help here.

::: code-group
<<< @/sandbox/fields/common.go#tooltip{go} [static]
<<< @/sandbox/fields/common.go#tooltip-fn{go} [callback]
:::

## Description
`Description` shows a line of helper text beside your label.

::: code-group
<<< @/sandbox/fields/common.go#description{go} [static]
<<< @/sandbox/fields/common.go#description-fn{go} [callback]
:::

<IridiumDemo id="fields-tooltip-description" />

## Inline
`Inline` allows you to place the [Label](#label) of your form component in-line with the component itself, rather than above it.

::: code-group
<<< @/sandbox/fields/common.go#inline{go} [static]
<<< @/sandbox/fields/common.go#inline-fn{go} [callback]
:::

<IridiumDemo id="fields-inline" />

## DefaultValue
Set the default value of your component. It's used when there's no stored value yet: on a create page, in a row your user adds to a [repeater](../layouts/repeater.md), or for a field your [FillModel](../../index.md#fillmodel) leaves empty.

When you edit a stored record, a value that is stored empty stays empty, so saving another field never fills it in. (Up to v0.4.0-alpha.2, an empty text or select showed its default there.)

::: code-group
<<< @/sandbox/fields/common.go#default-value{go} [static]
<<< @/sandbox/fields/common.go#default-value-fn{go} [callback]
:::

`DefaultValue` is typed: it takes the field's own type. `DefaultValueAs` (and `DefaultValueFnAs`) take another. Components with multiple values, like the [Select](./select.md) in `Multiple` mode, take a `[]string` there:

<<< @/sandbox/fields/common.go#default-value-multiple{go}

<IridiumDemo id="fields-default-value" :min-height="240" />

## Disabled
`Disabled` disables your input and prevents users from entering values.

::: code-group
<<< @/sandbox/fields/common.go#disabled{go} [static]
<<< @/sandbox/fields/common.go#disabled-fn{go} [callback]
:::

`Disabled` is also enforced on the server: a disabled field skips validation, and whatever value is submitted for it is never written to your model.
Every field of a form opened with the `view` operation is disabled.

## ReadOnly
`ReadOnly` applies the [readonly](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/readonly) attribute to your component.
Like a disabled field, a readonly field skips validation and isn't written to your model, unless it's also [Dehydrated](#dehydrated).

Its box is filled, so it doesn't look like one to type in. Its text isn't faded, so it's easy to read and copy. A [disabled](#disabled) field is faded as a whole.

::: code-group
<<< @/sandbox/fields/common.go#read-only{go} [static]
<<< @/sandbox/fields/common.go#read-only-fn{go} [callback]
:::

## Dehydrated
`Dehydrated` lets a readonly field write its value back into your model. Use it for values users shouldn't edit, but that you set yourself (with a [DefaultValue](#defaultvalue), or [reactively](../../reactivity.md#set)).

::: code-group
<<< @/sandbox/fields/common.go#dehydrated{go} [static]
<<< @/sandbox/fields/common.go#dehydrated-fn{go} [callback]
:::

Submit the form below: Go only receives the `Email` (readonly *and* dehydrated) and whatever you type into `Website`.

<IridiumDemo id="fields-disabled" />

## Hidden
`Hidden` will hide your component from the form.

*Hidden does NOT apply a `hidden` attribute to your component, it prevents it from rendering entirely.* Like a disabled field, a hidden field is never written to your model.

::: code-group
<<< @/sandbox/fields/common.go#hidden{go} [static]
<<< @/sandbox/fields/common.go#hidden-fn{go} [callback]
:::

## Visible 
`Visible` will show your component on the form. By default, all components are visible. It is the inverse of [Hidden](#hidden).

<<< @/sandbox/fields/common.go#visible{go}

`VisibleFn` is where this gets useful: combined with a [Live](#live) field, you can show and hide fields as your user fills in the form.

<<< @/sandbox/fields/common.go#visible-fn{go}

<IridiumDemo id="fields-hidden" />

## Column Span
Each form component is placed inside a Tailwind grid. You're able to define how many columns your component takes up with the `ColumnSpan`, `ColumnSpanFn`, `ColumnSpanFixed`, `ColumnSpanFixedFn`, `ColumnSpanFull` & `ColumnSpanFullFn` methods.

Forms have a single column by default, so spans only matter once your form (or [layout](../layouts/index.md)) has more columns. See the [form](../../index.md) documentation to change its column count.

<<< @/sandbox/fields/common.go#column-span-form{go}

<IridiumDemo id="fields-column-span" />

### ColumnSpanFixed
`ColumnSpanFixed` spans the same number of columns at every screen size.

::: code-group
<<< @/sandbox/fields/common.go#column-span-fixed{go} [static]
<<< @/sandbox/fields/common.go#column-span-fixed-fn{go} [callback]
:::

### ColumnSpan
You can customize the sizing of your elements by providing a map of columns to your component. This lets Tailwind resize your component based on your user's viewport. Spans of up to 12 columns are supported.

:::info
The column span applies Tailwind's `col-span-X` class to a div containing your element, so it only takes effect inside a grid. Iridium caps each span at the column count of the surrounding form or layout. [Tailwind reference](https://tailwindcss.com/docs/grid-column)
:::

::: code-group
<<< @/sandbox/fields/common.go#column-span{go} [static]
<<< @/sandbox/fields/common.go#column-span-fn{go} [callback]
:::

This applies the matching Tailwind classes, like `col-span-2 sm:col-span-3`, to your component's grid div.

### ColumnSpanFull
`ColumnSpanFull` makes your component take an entire grid row.

<<< @/sandbox/fields/common.go#column-span-full{go}

`ColumnSpanFull` replaces any column span set before it, and a column span method called after it replaces it in turn. To decide per request, use `ColumnSpanFullFn`: the field spans the full row when your callback returns `true`.

## Live
`Live` will apply [live](../../reactivity.md#live) attributes to your field. Whenever a user changes it, the server re-runs the form: your field is validated and its [AfterStateUpdated](#afterstateupdated) method runs.

::: code-group
<<< @/sandbox/fields/common.go#live{go} [static]
<<< @/sandbox/fields/common.go#live-fn{go} [callback]
:::

<IridiumDemo id="fields-live" />

Type a name above and the username follows.

## AfterStateUpdated
`AfterStateUpdated` is a callback that will be triggered whenever a field marked [Live](#live) is interacted with, or when another field [Sets](../../reactivity.md#set) its value during a [reactivity chain](../../reactivity.md#chains).

It's typed: the state it receives (and returns) has the field's type, e.g. a `string` for a text input or a `bool` for a switch. Whatever you return becomes the field's new value.

<<< @/sandbox/fields/common.go#after-state-updated{go}

`AfterStateUpdatedAs` reads the state as the type its callback names instead. With a `[]string` you get the raw values the form holds, without any type conversion. See [Field Types](../../field_types.md#raw-values) for more.
The other typed builders (`MutateStateBeforeFill`, `MutateStateBeforeValidation`, `FormatStateUsing`) have the same `As` twin.

<<< @/sandbox/fields/common.go#after-state-updated-arr{go}

## Debounce
`Debounce` takes a `time.Duration`: how long a [Live](#live) field waits after the user stops typing before it updates. It defaults to the global [InputDebounceMs](../../../getting-started/global_config.md#input-debounce) setting (500ms out of the box). Fields that change in a single action, like switches and selects, are not debounced. (A select that searches on the server has a wait of its own, [RemoteSearchDebounce](./select.md#search-results-using).)

<<< @/sandbox/fields/common.go#debounce{go}

*Debounce does nothing if not used alongside [Live](#live)*


## Required
An alias for the `Required` rule as part of our [validation](../../validation.md#required) section.

It adds the `Required` rule to your component, which requires a non-empty value to pass validation. This will also mark your field with a red asterisk.

::: code-group
<<< @/sandbox/fields/common.go#required{go} [static]
<<< @/sandbox/fields/common.go#required-fn{go} [callback]
:::

`RequiredFn` drives both the asterisk and the rule, per request.

### HideRequired
`HideRequired` hides the asterisk, but leaves the field required.

<<< @/sandbox/fields/common.go#hide-required{go}

<IridiumDemo id="fields-required" />

## Rules
`Rules` allows you to provide a list of validation [rules](../../validation.md) your form must pass in order to be submitted.
Most rules are also methods on the fields themselves (`FormInput("Username").Ascii()`); `Rules` takes them from the `rules` package.

::: code-group
<<< @/sandbox/fields/common.go#rules{go} [static]
<<< @/sandbox/fields/common.go#rules-fn{go} [callback]
:::

<IridiumDemo id="fields-rules" />

*`rules.Required()` given to `Rules` validates the same as [Required](#required), but the asterisk only appears once the field has been validated (after a failed submit, for example). Use `Required()` to show it from the start.*

Fields also have `NoImplicitRules` to [turn off implicit rules](../../validation.md#disable-implicit-rules), and `ValidateFn` for [custom rules](../../validation.md#custom-rules).

## Attributes
*Please see our [attributes](../../../advanced/attributes.md) section for additional details.*

Apply any number of attributes to your `<input/>` tag using the `Attributes` or `AttributesFn` method on your component. A `class` you pass joins
the input's own classes instead of replacing them.

### Example
This input logs the word `hello` whenever it's clicked, using [Alpine.js](https://alpinejs.dev/).

::: code-group
<<< @/sandbox/fields/common.go#attributes{go} [static]
<<< @/sandbox/fields/common.go#attributes-fn{go} [callback]
:::

### Element ids
A field's input has the field's name as its `id`, so your CSS, scripts and browser tests can find it: `#FirstName`. The ids of its other parts start with it (`FirstName-label`, `FirstName-error`).

In an action's [modal form](../../../actions/index.md#modal-forms), the ids start with the action's name, and in a [form widget](../../../widgets/index.md#form-widgets) with the widget's, so two forms on a page never share one: `#edit-FirstName` in the modal of an `edit` action, `#notes-FirstName` in the widget `notes`.
The input's `name` is the same everywhere: `[name="FirstName"]`.

## MutateStateBeforeFill
`MutateStateBeforeFill` allows you to change the state of the component when the form is first filled, e.g. from your model.

<<< @/sandbox/fields/common.go#mutate-state-before-fill{go}

*This applies during the [form's lifecycle](../../index.md#form-lifecycle-hooks)*

## MutateStateBeforeValidation
`MutateStateBeforeValidation` allows you to change the state of the component just before it is validated against its [rules](#rules). The changed value is what gets validated, and what's saved.

<<< @/sandbox/fields/common.go#mutate-state-before-validate{go}

<IridiumDemo id="fields-mutate-state" />

Submit `JoeSmith`: the rule passes, and Go receives `joesmith`.

*This applies during the [form's lifecycle](../../index.md#form-lifecycle-hooks)*

## FormatStateUsing
`FormatStateUsing` formats the value your field displays each time it renders. It's for presentation only: it doesn't change your form's submitted data.

<<< @/sandbox/fields/common.go#format-state-using{go}

## Relationship
`Relationship` binds a field to a related model. See [relationships](../../relationships.md).

## Broadcast
`Broadcast` makes a field announce its new value in the browser whenever it changes (a text input announces it when it loses focus). It dispatches an
`iridium:field-broadcast` event on `window`, whose `detail` holds the field's `name` and its `values`; listen for it in your own scripts to react to the user's edits.

Its main use is filtering a nearby [table widget](../../../widgets/table.md). If your form has a `Status` select marked `Broadcast`, and a table widget on the same page has a filter
named `Status`, the table applies the select's value to that filter as the user edits the form.

<<< @/sandbox/fields/common.go#broadcast{go}

A radio group announces its checked option, a checkbox list every box that's checked, and a date field its dates once they're all chosen (a range when its second date is).

* **Only changes are announced,** not the value the field starts with: until the user changes it, the table shows its own filters. If both should start on `open`, give the filter that [default](../../../tables/filters/index.md#default-value) too.
* **A [disabled](../../../tables/filters/index.md#disabled) filter keeps its value,** whatever a field announces.
