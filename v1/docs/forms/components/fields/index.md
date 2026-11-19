# Fields
Fields are the specific components that allow you define & set values for different elements.

Iridium includes the following for you:
* [Text](./text.md)
* [Select](./select.md) 
* [Date Time](./time.md)
* [Radio](./radio.md)
* [Range](./range.md)
* [Switch](./switch.md)
* [Color Picker](./color.md)
* [Text Area](./text_area.md)
* [File Upload](./file_upload.md)
* [Key Value](./key_value.md)
* [Custom](./custom.md)

To show a value rather than edit it, see [Display Fields](../display/index.md).

# Common Functions
Components share a set of similar functions that can be applied to any one. Almost every method has a callback variant ending in `Fn`,
which receives the field's context (`FieldContext`) and is resolved on every request.

## Label
Set the label of your component.

By default, the label is your field's name exactly as you wrote it: `FormInput("Username")` is labelled `Username`.

::: code-group
<<< @/sandbox/fields/common.go#label{go} [static]
<<< @/sandbox/fields/common.go#label-fn{go} [callback]
:::

<IridiumDemo id="fields-label" />

## Tooltip
`Tooltip` adds a small info icon next to your label, which shows your text on hover (or keyboard focus).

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
`Inline` allows you to place the [Label](#label) of your form component in-line with the component itself, rather than ontop.

::: code-group
<<< @/sandbox/fields/common.go#inline{go} [static]
<<< @/sandbox/fields/common.go#inline-fn{go} [callback]
:::

<IridiumDemo id="fields-inline" />

## DefaultValue
Set the default value of your component. It's used when the form has no value for the field yet, like on a create page.

::: code-group
<<< @/sandbox/fields/common.go#default-value{go} [static]
<<< @/sandbox/fields/common.go#default-value-fn{go} [callback]
:::

`DefaultValue` is typed: it takes the field's own type. `DefaultValueAs` (and `DefaultValueFnAs`) take another. Components with multiple values, like the [Select](./select.md) in `Multiple` mode, take a `[]string` there:

<<< @/sandbox/fields/common.go#default-value-multiple{go}

<IridiumDemo id="fields-default-value" :min-height="240" />

## Disabled
The disable method will disable your input & prevent users from entering values.

::: code-group
<<< @/sandbox/fields/common.go#disabled{go} [static]
<<< @/sandbox/fields/common.go#disabled-fn{go} [callback]
:::

`Disabled` is also enforced on the server: a disabled field skips validation, and whatever value is submitted for it is never written to your model.
Every field of a form opened with the `view` operation is disabled.

## ReadOnly
`ReadOnly` applies the [readonly](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/readonly) attribute to your component.
Like a disabled field, a readonly field skips validation and isn't written to your model, unless it's also [Dehydrated](#dehydrated).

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
Each form component is placed inside a tailwind grid. You're able to define how many columns your component takes up with the `ColumnSpan`, `ColumnSpanFn`, `ColumnSpanFixed`, `ColumnSpanFixedFn`, `ColumnSpanFull` & `ColumnSpanFullFn` methods.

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
You can customize the sizing of your elements by providing a map of columns to your component. This allows tailwind to natively resize your component based on your user's view port. Our tailwind config supports up to columns sizes of 12.

:::info
The column span applies tailwinds' `col-span-X` attribute to a containing div for your element. Each `col-span-X` divs need a containing div with a `grid-cols-X` method in order to render properly. [Tailwind reference](https://tailwindcss.com/docs/grid-column)
:::

::: code-group
<<< @/sandbox/fields/common.go#column-span{go} [static]
<<< @/sandbox/fields/common.go#column-span-fn{go} [callback]
:::

This will apply the relevant tailwind column sizes as so `col-span-2 sm:col-span-3` and so forth to your components grid div.

### ColumnSpanFull
You can easily expand your components to take an entire grid row using `ColumnSpanFull`.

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
`Debounce` takes a `time.Duration`: the debounce for triggering [Live](#live) integration on certain fields. It defaults to the global [InputDebounceMs](../../../getting-started/global_config.md#input-debounce) setting (500ms out of the box). Fields that can be changed instantly like toggles, selects, etc. do not have debounced applied.

<<< @/sandbox/fields/common.go#debounce{go}

*Debounce does nothing if not used alongside [Live](#live)*


## Required
An alias for the `Required` rule as part of our [validation](../../validation.md#required) section.

Will add the `Required` rule to your component, which requires a non-empty value to pass validation. This will also mark your field with a red asterisk.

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

*`rules.Required()` given to `Rules` validates the same as [Required](#required), but doesn't show the asterisk.*

Fields also have `NoImplicitRules` to [turn off implicit rules](../../validation.md#disable-implicit-rules), and `ValidateFn` for [custom rules](../../validation.md#custom-rules).

## Attributes
*Please see our [attributes](../../../advanced/attributes.md) section for additional details.*

Apply any number of attributes to your `<input/>` tag using the `Attributes` or `AttributesFn` method on your component. A `class` you pass joins
the input's own classes instead of replacing them.

### Example
Here I am making the input log the word `hello` whenever it is clicked using [Alpine.js](https://alpinejs.dev/).

::: code-group
<<< @/sandbox/fields/common.go#attributes{go} [static]
<<< @/sandbox/fields/common.go#attributes-fn{go} [callback]
:::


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
`Broadcast` allows for more advanced client side reactivity across components. When a field is marked as `Broadcast` it will issue a client side event when its value is updated. You could listen for this
event elsewhere in your page to know when a client updates a certain field and capture its new value.

`Broadcast` is particularly useful when using nearby table widgets. If for example, you have a form with a select box with the name `Status`, and you have a table widget on that same page with a select
filter called `Status`, if you mark your form's select box with `Broadcast` it will issue an event that is then captured by your table. This allows you to filter nearby tables based on what the user
is doing on their form. Put another way, if you wanted your form's select box to apply a filter to a nearby table to visualize different data as a user is editing their form, `Broadcast` enables that functionality.

<<< @/sandbox/fields/common.go#broadcast{go}
