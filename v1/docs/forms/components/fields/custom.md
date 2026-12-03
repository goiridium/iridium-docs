# Custom Field
You can provide your own custom templ component as a field apart of your form. This does not have to be a traditional form element with an `<input/>`, it can be anything you need within your form. If you want to create a custom element that works similarly to other form elements, posting a value to your model, that is possible as well.

You can create a custom field as so:
```go
FormCustom("MyCustomField")
```
:::tip Creating your component
It's best to freshen up on [templ's documentation](https://templ.guide/core-concepts/components) for how to create a custom component.

Here, for the purposes of illustration, we're using templ component functions to inline our first custom components. We [recommend](../../../getting-started/best_practices.md) for larger components, placing them in their own area in your project with a dedicated `.templ` file, like our [plan picker](#posting-a-value) below.
:::

Iridium renders exactly your component: there's no label, description or validation message wrapped around it like our other fields have, and no live wiring. That's by design: your component draws whatever it needs itself.

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Component
The component method allows you to provide a single templ component to be rendered as a field on your form.

<<< @/sandbox/morefields/custom.go#component{go}

<IridiumDemo id="custom-component" />

The `ctx` here is Go's standard `context.Context`. Iridium has its own `context` package too, so if you need both in one file, alias one of them to avoid a collision.

:::info Display-only fields
A custom field that doesn't post a value of its own (no `<input/>` named after the field) keeps the value its model field already holds: a submission with nothing under the field's name leaves it alone. Marking a display-only field `ReadOnly()`, as above, says so plainly.
:::

## Component Callback
The `ComponentFn` method allows you to customize what templ component gets rendered based on the current request. You'll be provided the current field context, and can return the appropriate component based on your callback method.

<<< @/sandbox/morefields/custom.go#component-fn{go}

<IridiumDemo id="custom-component-fn" />

Try typing a name: the `Name` field is [live](../../reactivity.md), so the greeting re-renders as you go.

Your callback can read its own field too: `ctx.GetRaw("Plan")` from inside `Plan`'s own `ComponentFn` gives the field's current value, as in the next example.

## Posting a Value
By default, form posts will collect all the `<input/>` tags nested inside themselves and send them whenever a user performs a request back to the server.

So for your custom field to behave like a real one, with its value landing on your model and running through your [validation](../../validation.md) and [reactivity](../../reactivity.md) hooks, place an `<input/>` named after your field somewhere in your component. Here's a plan picker, written as a `.templ` file:

<<< @/sandbox/morefields/custom.templ#plan-picker{templ}

And the field that renders it, passing in its current value so a re-render keeps the user's choice:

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
:::warning Notice
This lifecycle area is underdeveloped and may not work properly for your needs. Please let us know if you encounter issues via a [GitHub issue](https://github.com/goiridium/iridium/issues) or [GitHub Discussions](https://github.com/goiridium/iridium/discussions).

Wanna better develop this area? Check [here](../../../contributing.md)
:::
:::info Optional Section
This is optional, and only required if you want your custom form field to behave like a fully fledged Iridium field.
:::

`Required()`, `Rules(...)` and `ValidateFn(...)` work on custom fields, but since Iridium doesn't wrap your component, showing a failing rule's message is up to your component. Methods like `Live()` don't wire anything up for you either: our built-in fields add the HTMX attributes that trigger the live endpoints themselves, and a custom field's component adds its own.

You can make your custom component behave like a live component if desired. This is getting into *plugin* territory. Iridium does not have a guide for this level of integration yet, but it's not too hard to figure out how to wire this yourself for its alpha version.

Please refer to these locations and use inspect element:
* Take a look at the src code for common components like our TextArea for how we built our components. [Link](https://github.com/goiridium/iridium/blob/main/view/blocks/fields/text_area.templ)
* We're applying HTMX attributes in certain cases, to trigger the live endpoints on certain changes.
    * You can either use inspect element or check out this src [file](https://github.com/goiridium/iridium/blob/main/core/field/attributes/live.go). 

## Security
Please be cautious when writing your own custom components. If you source your html/templ component from a location where it directly injects user content into your template, you can accidentally open
yourself up to `XSS` attacks. Be mindful of the source of your templates' structure & any alpine or htmx hooks you inject. 

`Templ` by default escapes user content injected into templates, but this is something you should be vigilant about! Content you write out yourself, like with `io.WriteString` or `templ.Raw`, is **not** escaped, which is why our [greeting](#component-callback) runs the user's name through `templ.EscapeString` first.
