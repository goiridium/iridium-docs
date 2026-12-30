# Custom Field
You can render your own templ component as a field of your form. It doesn't have to be a traditional form element with an `<input/>`: it can be anything you need within your form. It can also work like the other fields and post a value to your model.

Create a custom field like so:
```go
FormCustom("MyCustomField")
```
:::tip Creating your component
It's worth reading [templ's documentation](https://templ.guide/core-concepts/components) for how to create a custom component.

For illustration, the first examples below inline their components as templ component functions. For larger components, we [recommend](../../../getting-started/best_practices.md) a dedicated `.templ` file in its own area of your project, like the [plan picker](#posting-a-value) below.
:::

Iridium renders exactly your component: there's no label, description or validation message wrapped around it like our other fields have, and no live wiring. That's by design: your component draws whatever it needs itself.

:::warning Input names
A form only accepts the inputs it rendered, and it knows your component's inputs by their `name`:
* **Name an input after its field.** `ctx.FieldPath()` in your [ComponentFn](#component-callback) is that name: `Note` for `FormCustom("Note")`, and `Phones[0].Kind` for a `FormCustom("Kind")` in the first row of a `Phones` [repeater](../layouts/repeater.md). Leave the row out, and every request of the form is refused.
* **Any other name makes the whole submit fail.** A second named input in your component, or one rendered outside a field, is refused, and your action never runs. See [troubleshooting](../../../troubleshooting.md#this-form-can-no-longer-be-continued-reload-it-to-continue), which shows how to find the input. To post a second value, add a second `FormCustom` with that name.
* **Leave helper inputs without a `name`.** Browsers don't submit an input without one, so a search box or toggle that only drives your component is never checked.
* **One value per field.** A custom field accepts a single value, so several inputs (a group of checkboxes, say) all posting under the field's name are refused.

The name doesn't need a matching field on your model. Without one, it's an [orphaned name](../../index.md#orphaned-names): it isn't saved, and your hooks read it with `ctx.State().Get("Note")`.
:::

### Common Methods
For a list of common field component methods, see [here](./index.md).

A custom field has most of them, but no `DefaultValue`, `MutateStateBeforeValidation`, `LiveOnBlur` or `Relationship`. Its `AfterStateUpdated`, `MutateStateBeforeFill`
and `FormatStateUsing` callbacks take the raw `[]string` state, and there are no `As` variants.


## Component
`Component` takes a single templ component to render as a field on your form.

<<< @/sandbox/morefields/custom.go#component{go}

<IridiumDemo id="custom-component" />

The `ctx` here is Go's standard `context.Context`, not one of Iridium's contexts.

:::info Display-only fields
A custom field that doesn't post a value of its own (no `<input/>` named after the field) keeps the value its model field already holds: a submission with nothing under the field's name leaves it alone. Marking a display-only field `ReadOnly()`, as above, says so plainly.
:::

## Component Callback
`ComponentFn` picks the templ component to render on each request. Your callback receives the current field context and returns the component.

<<< @/sandbox/morefields/custom.go#component-fn{go}

<IridiumDemo id="custom-component-fn" />

Try typing a name: the `Name` field is [live](../../reactivity.md), so the greeting re-renders as you go.

Your callback can read its own field too: `ctx.GetRaw("Plan")` from inside `Plan`'s own `ComponentFn` gives the field's current value, as in the next example.

## Posting a Value
A form sends every `<input/>` nested inside it with each request back to the server.

So for your custom field to behave like a real one, with its value landing on your model and running through your [validation](../../validation.md) and [reactivity](../../reactivity.md) hooks, place an `<input/>` named after your field somewhere in your component. Here's a plan picker, written as a `.templ` file:

<<< @/sandbox/morefields/custom.templ#plan-picker{templ}

And the field that renders it, passing in its name and its current value, so a re-render keeps the user's choice:

<<< @/sandbox/morefields/custom.go#templ-field{go}

<IridiumDemo id="custom-templ-field" />

Pick a plan and submit: your model's `Plan` field receives it like any other field's value.

:::tip Alpine components and live updates
A [live](../../reactivity.md#live) update morphs the new markup onto the page, so an element that's in both renders keeps its focus, typed text
and Alpine state. If your component uses Alpine, render the same `x-data` on an element every time: an element that gains or loses `x-data`
between renders is replaced instead, and loses focus and typed text. When a component is only sometimes needed, keep an empty `x-data` on the
other render.
:::

:::info When nothing is posted
A control that can be left empty (radios with nothing picked, an unchecked checkbox) sends nothing under its name, and then the stored value is kept, like a [display-only](#component) field's. Call `ClearWhenOmitted()` to empty the value instead. For a checkbox you can also render a hidden `<input type="hidden" name="..." value="false"/>` before it, so an unchecked box saves `false`.
:::

## Lifecycle Wiring
:::warning
This area is still rough and may not cover your needs. If you hit problems, let us know in a [GitHub issue](https://github.com/goiridium/iridium/issues) or [GitHub Discussions](https://github.com/goiridium/iridium/discussions).
Want to help improve it? See [contributing](../../../contributing.md).
:::
:::info Optional
You only need this section if you want your custom field to behave like a fully fledged Iridium field.
:::

`Required()`, `Rules(...)` and `ValidateFn(...)` work on custom fields, but since Iridium doesn't wrap your component, showing a failing rule's message is up to your component. Methods like `Live()` don't wire anything up for you either: our built-in fields add the htmx attributes that trigger the live endpoints themselves, and a custom field's component adds its own.

You can make your custom component behave like a live field. This is getting into *plugin* territory, and there's no guide for this level of integration yet. To wire it yourself, start from these, along with your browser's inspector:
* The source of a built-in field, like the [text area](https://github.com/goiridium/iridium/blob/main/view/blocks/fields/text_area.templ).
* The htmx attributes Iridium adds to trigger the live endpoints, in [live.go](https://github.com/goiridium/iridium/blob/main/core/field/attributes/live.go).

## Security
Be careful when writing your own components. If your component injects user content directly into its markup, you can accidentally open
yourself up to XSS attacks. Be mindful of where your markup comes from, and of any Alpine or htmx attributes you add.

templ escapes content you pass through its expressions by default. Content you write out yourself, like with `io.WriteString` or `templ.Raw`, is **not** escaped, which is why our [greeting](#component-callback) runs the user's name through `templ.EscapeString` first.
