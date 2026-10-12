# FieldSet
A fieldset is a layout type that directly maps to HTML's \<fieldset\> type [see more](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/fieldset).

It behaves identically to other layouts like a [grid](./grid.md), but all content is wrapped inside a bordered area with a label present in the top left.

You can create a fieldset as so:

<<< @/sandbox/layouts/fieldset.go#basic{go}

<IridiumDemo id="fieldset-basic" />

### Common Methods
For a list of common layout component methods, see [here](./index.md).

## Label
You can specify the label present in your fieldset (its `<legend>`) as so. Without one, the fieldset's name is shown.

::: code-group
<<< @/sandbox/layouts/fieldset.go#label{go} [static]
<<< @/sandbox/layouts/fieldset.go#label-fn{go} [callback]
:::

<IridiumDemo id="fieldset-label" />

## Hide Border
You can hide the border of your field set as so (though perhaps just use a [grid](./grid.md)?):

::: code-group
<<< @/sandbox/layouts/fieldset.go#hide-border{go} [static]
<<< @/sandbox/layouts/fieldset.go#hide-border-fn{go} [callback]
:::

<IridiumDemo id="fieldset-hide-border" />
