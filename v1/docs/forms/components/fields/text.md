# Text 
A text input is the simpilest form component as it maps directly to a `<input/>` HTML element.

#### Example
<<< @/sandbox/fields/text.go#basic{go}

<IridiumDemo id="text-basic" />

### Common Methods
For a list of common field component methods, see [here](./index.md).

## Type
You can set the [type](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input#type) for your `<input/>` field using as so:

<<< @/sandbox/fields/text.go#types{go}

<IridiumDemo id="text-types" />

You're also able to set the type via a callback to any string of your choosing.

<<< @/sandbox/fields/text.go#type-fn{go}

<IridiumDemo id="text-type-fn" />

*[Type number has implicit rule](../../validation.md)*

### Numeric Steps
When a form input is placed into the `numeric` type. You are able to customize the [numeric step](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/step):

::: code-group
<<< @/sandbox/fields/text.go#step{go} [static]
<<< @/sandbox/fields/text.go#step-fn{go} [callback]
:::

<IridiumDemo id="text-step" />

### Numeric Max Value
When a form input is placed into the `numeric` type, you are able to set a maximum value for the input:

::: code-group
<<< @/sandbox/fields/text.go#max-value{go} [static]
<<< @/sandbox/fields/text.go#max-value-fn{go} [callback]
:::

<IridiumDemo id="text-max-value" />

*[Has implicit rule](../../validation.md)*

### Numeric Min Value
When a form input is placed into the `numeric` type, you are able to set a minimum value for the input:

::: code-group
<<< @/sandbox/fields/text.go#min-value{go} [static]
<<< @/sandbox/fields/text.go#min-value-fn{go} [callback]
:::

<IridiumDemo id="text-min-value" />

*[Has implicit rule](../../validation.md)*

## Mode
You can set the [mode](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input#inputmode) of your text input as follows:

<<< @/sandbox/fields/text.go#modes{go}

You're also able to set the mode via a callback to any string of your choosing.

<<< @/sandbox/fields/text.go#mode-fn{go}


## Icons
Text Inputs can have prefix or postfix icons included inside the text input container.

For a list of avaliable icons, please see our [icons section](../../../customization/icons.md).
### Prefix Icons
<<< @/sandbox/fields/text.go#prefix-icon{go}

### Postfix Icons
<<< @/sandbox/fields/text.go#postfix-icon{go}

<IridiumDemo id="text-icons" />


## Autocomplete
Autocompletion defaults to false. You can enable [autocompletion](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/autocomplete) of your input element using:

::: code-group
<<< @/sandbox/fields/text.go#autocomplete{go} [static]
<<< @/sandbox/fields/text.go#autocomplete-fn{go} [callback]
:::

## Max Length
You can set the maximum length of your input using:

::: code-group
<<< @/sandbox/fields/text.go#max-length{go} [static]
<<< @/sandbox/fields/text.go#max-length-fn{go} [callback]
:::

<IridiumDemo id="text-max-length" />

*[Has implicit rule](../../validation.md)*

## Min Length
You can set the minimum length of your input using:

::: code-group
<<< @/sandbox/fields/text.go#min-length{go} [static]
<<< @/sandbox/fields/text.go#min-length-fn{go} [callback]
:::

<IridiumDemo id="text-min-length" />

*[Has implicit rule](../../validation.md)*

## Length
You can specify the exact length of your input using:

::: code-group
<<< @/sandbox/fields/text.go#length{go} [static]
<<< @/sandbox/fields/text.go#length-fn{go} [callback]
:::

<IridiumDemo id="text-length" />

*[Has implicit rule](../../validation.md)*

## Placeholder
You can set the placeholder text for your input using:

::: code-group
<<< @/sandbox/fields/text.go#placeholder{go} [static]
<<< @/sandbox/fields/text.go#placeholder-fn{go} [callback]
:::

<IridiumDemo id="text-placeholder" />
