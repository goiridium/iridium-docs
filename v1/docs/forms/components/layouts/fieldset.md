# FieldSet
A fieldset is a layout type that directly maps to HTML's \<fieldset\> element ([see more](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/fieldset)).

It behaves identically to other layouts like a [grid](./grid.md), but all content is wrapped inside a bordered area with a label present in the top left.

You can create a fieldset like so:

<<< @/sandbox/layouts/fieldset.go#basic{go}

<IridiumDemo id="fieldset-basic" />

### Common Methods
For a list of common layout component methods, see [here](./index.md).

## Label
You can specify the label present in your fieldset (its `<legend>`) like so. Without one, the fieldset shows its name [in words](../fields/index.md#label), unless you [hide its border](#hide-border).

::: code-group
<<< @/sandbox/layouts/fieldset.go#label{go} [static]
<<< @/sandbox/layouts/fieldset.go#label-fn{go} [callback]
:::

<IridiumDemo id="fieldset-label" />

## Hide Border
You can hide the border of your fieldset like so (though a [grid](./grid.md) may be simpler):

::: code-group
<<< @/sandbox/layouts/fieldset.go#hide-border{go} [static]
<<< @/sandbox/layouts/fieldset.go#hide-border-fn{go} [callback]
:::

<IridiumDemo id="fieldset-hide-border" />

A fieldset without its border has no padding, so its fields line up with the ones around it. It has a legend only when you give it a [label](#label).
