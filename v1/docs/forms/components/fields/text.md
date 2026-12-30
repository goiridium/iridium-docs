# Text
A text input is the simplest form component: it maps directly to an `<input/>` HTML element.

#### Example
<<< @/sandbox/fields/text.go#basic{go}

<IridiumDemo id="text-basic" />

### Common Methods
For a list of common field component methods, see [here](./index.md).

## Type
You can set the [type](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input#type) of your `<input/>`:

<<< @/sandbox/fields/text.go#types{go}

<IridiumDemo id="text-types" />

*`Email`, `URL` and `Number` [have implicit rules](../../validation.md#which-methods-have-implicit-rules): the server checks the value really is an email, an absolute `http(s)` URL, or a number.*

You're also able to set the type to any string of your choosing, statically or via a callback:

::: code-group
<<< @/sandbox/fields/text.go#type{go} [static]
<<< @/sandbox/fields/text.go#type-fn{go} [callback]
:::

<IridiumDemo id="text-type-fn" />

## Numbers
`Number` gives you a `number` input. For whole numbers use `Integer` (which also sets a step of 1), and for decimals use `Float`:

<<< @/sandbox/fields/text.go#numeric-types{go}

<IridiumDemo id="text-numeric-types" />

Each of these tells Iridium the input holds a number, so the `As` builders (like [AfterStateUpdatedAs](./index.md#afterstateupdated)) may read its state as one even when its struct field is a `string`. The type itself comes from your callback, not from these methods: `AfterStateUpdatedAs(func(state int, ...) (int, error))` reads an `int`, and the plain builders still take a `string`. See [Field Types](../../field_types.md).

On an integer struct field (`int`, `uint`, ...), a `Number` input steps by 1 and the server refuses a fraction (*Must be an integer*). A whole number is read however it's typed: `1e3` is 1000, and `12.0` is 12. On a float field, a `Number` input keeps its decimals.

A number pasted with a true minus sign or a dash (`−5`, `–5`), or in an accountant's brackets (`(5)`), is -5. Chrome and Safari drop any other character a number box can't hold, so `1,234` is 1234.

To tell an empty input apart from a real `0`, read its state as a pointer: an `As` callback that takes a `*int` or `*float32` gets `nil` for an empty input, on any number input. `NullableInteger` and `NullableFloat` mark an input that may be empty, and check its value as `Integer` and `Float` do:

<<< @/sandbox/fields/text.go#nullable-numbers{go}

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

### Numeric Steps
When a form input is a number, you are able to customize the [numeric step](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/step). It defaults to `0.01` (`1` for `Integer`, and for a number input on an integer struct field).

::: code-group
<<< @/sandbox/fields/text.go#step{go} [static]
<<< @/sandbox/fields/text.go#step-fn{go} [callback]
:::

<IridiumDemo id="text-step" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): the server only accepts whole steps, counted from the [minimum value](#numeric-min-value) when there is one.*

:::tip
Give a stepped number a `MinValue` too. Without one, the browser counts steps from the input's current value, while the server counts them from 0.
So a stored `2.5` with a step of `1` lets the browser offer `3.5`, which the server then refuses.
:::

### Numeric Max Value
When a form input is a number, you are able to set a maximum value for the input:

::: code-group
<<< @/sandbox/fields/text.go#max-value{go} [static]
<<< @/sandbox/fields/text.go#max-value-fn{go} [callback]
:::

<IridiumDemo id="text-max-value" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

### Numeric Min Value
When a form input is a number, you are able to set a minimum value for the input:

::: code-group
<<< @/sandbox/fields/text.go#min-value{go} [static]
<<< @/sandbox/fields/text.go#min-value-fn{go} [callback]
:::

<IridiumDemo id="text-min-value" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## Mode
You can set the [mode](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input#inputmode) of your text input as follows. The mode hints which on-screen keyboard a phone or tablet should show.

<<< @/sandbox/fields/text.go#modes{go}

You're also able to set the mode to any string of your choosing, statically or via a callback.

::: code-group
<<< @/sandbox/fields/text.go#mode{go} [static]
<<< @/sandbox/fields/text.go#mode-fn{go} [callback]
:::


## Icons
Text inputs can have prefix or postfix icons included inside the text input container. Both also have a callback variant (`PrefixIconFn`, `PostfixIconFn`).
On a [Password or VisualPassword](#visual-password) input, the eye button takes the postfix icon's place.

For a list of available icons, see the [icons section](../../../customization/icons.md).

### Prefix Icons
<<< @/sandbox/fields/text.go#prefix-icon{go}

### Postfix Icons
<<< @/sandbox/fields/text.go#postfix-icon{go}

<IridiumDemo id="text-icons" />

## Clearable
`Clearable` adds an `X` button to the end of your input that empties it in one click. It only shows while the input has a value.

::: code-group
<<< @/sandbox/fields/text.go#clearable{go} [static]
<<< @/sandbox/fields/text.go#clearable-fn{go} [callback]
:::

<IridiumDemo id="text-clearable" />

## Visual Password
`Password` gives you a real `password` input, with an eye button to reveal what was typed. If you want the same masking for something
that isn't a password (a recovery code, an API key you're displaying), `VisualPassword` masks the text and adds the eye button
without changing the type, so browsers and password managers won't treat it as a login field.

A password stays in the browser across [live updates](../../reactivity.md): it's never rendered back or kept in the form's draft on the server, and is only available during the request that submits it. An empty password the user hasn't touched shows no validation error when another field updates live; once they've touched it, or when they submit the form, its rules run as usual.

::: code-group
<<< @/sandbox/fields/text.go#visual-password{go} [static]
<<< @/sandbox/fields/text.go#visual-password-fn{go} [callback]
:::

<IridiumDemo id="text-visual-password" />

## Pattern
`Pattern` sets the HTML [pattern](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/pattern) attribute, and checks the same regular expression on the server. Like the browser,
the server matches it against the whole value, so `[0-9]+` means digits only.

::: code-group
<<< @/sandbox/fields/text.go#pattern{go} [static]
<<< @/sandbox/fields/text.go#pattern-fn{go} [callback]
:::

<IridiumDemo id="text-pattern" />

:::tip
Write an expression both Go and JavaScript understand. Browsers compile patterns with the `v` flag, so escape a literal hyphen inside a character class: `[A-Za-z\-]+`, not `[A-Za-z-]+`.
:::

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## Autocomplete
`Autocomplete` tells browsers and password managers what your input holds, so they can fill it in. It takes the tokens of the [autocomplete](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/autocomplete) attribute:

::: code-group
<<< @/sandbox/fields/text.go#autocomplete{go} [static]
<<< @/sandbox/fields/text.go#autocomplete-fn{go} [callback]
:::

* `Autocomplete()` without tokens is `on`: the browser fills the input in as it sees fit.
* An input that doesn't call it is `off`, as with `Autocomplete("off")`.
* `AutocompleteFn` returns the whole attribute: `"on"`, `"off"`, or tokens with a space between them.
* On a sign-in form, use `username` and `current-password`. Where a user picks a new password, use `new-password`.
* An `autocomplete` of your own in [Attributes](./index.md#attributes) takes its place.

## Spaces
A text input saves what's typed without the spaces around it: from a pasted `" Ada "`, your model gets `"Ada"`. Its rules see that text too, so [Required](./index.md#required) refuses a box with only spaces in it, and [Min Length](#min-length) counts what's saved. Spaces inside the text stay.

If the spaces matter (in a separator or a prefix, say), keep them with `KeepSpaces`:

::: code-group
<<< @/sandbox/fields/text.go#keep-spaces{go} [static]
<<< @/sandbox/fields/text.go#keep-spaces-fn{go} [callback]
:::

`Password` and `VisualPassword` inputs always keep them, and so do [text areas](./text_area.md). A stored value your user doesn't touch is saved as it was.

## Max Length
Text inputs have no maximum length by default. You can set one using:

::: code-group
<<< @/sandbox/fields/text.go#max-length{go} [static]
<<< @/sandbox/fields/text.go#max-length-fn{go} [callback]
:::

<IridiumDemo id="text-max-length" />

Iridium doesn't know the size of your database's columns. For one that has a size, such as a `varchar(100)`, set `MaxLength(100)` on its field: a longer text then gets a message on the field, where your database would refuse it and fail the whole save.

A form takes at most 64 KB of one value, so a `MaxLength` over that stops your app as it starts. See [the text area's](./text_area.md#max-length).

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## Min Length
You can set the minimum length of your input using:

::: code-group
<<< @/sandbox/fields/text.go#min-length{go} [static]
<<< @/sandbox/fields/text.go#min-length-fn{go} [callback]
:::

<IridiumDemo id="text-min-length" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## Length
You can specify the exact length of your input using:

::: code-group
<<< @/sandbox/fields/text.go#length{go} [static]
<<< @/sandbox/fields/text.go#length-fn{go} [callback]
:::

<IridiumDemo id="text-length" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules)*

## Placeholder
You can set the placeholder text for your input using:

::: code-group
<<< @/sandbox/fields/text.go#placeholder{go} [static]
<<< @/sandbox/fields/text.go#placeholder-fn{go} [callback]
:::

<IridiumDemo id="text-placeholder" />
