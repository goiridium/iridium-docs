# Colour Picker
The colour picker lets users choose a colour with the browser's native [`<input type="color">`](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/color). The chosen value is shown in hex next to it.

It works with a `string` struct field, and its typed callbacks (like [AfterStateUpdated](./index.md#afterstateupdated)) receive a `string`.

Create a colour picker like so:

<<< @/sandbox/fields/color.go#basic{go}

<IridiumDemo id="color-basic" />

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Value Format
The browser always sends a colour as `#` followed by six lower case hex digits, like `#2563eb`. That's what ends up in your model.

A colour field can be empty: with no value it shows a struck-through swatch and posts nothing, so your model field stays `""`. Once a colour is picked, a clear button empties it again (a live field sends that straight away). The clear button is left off a field that's [Required](./index.md#required), Disabled or ReadOnly.

*The colour picker [has an implicit rule](../../validation.md#which-methods-have-implicit-rules), [HexColor](../../validation.md#hex-colour): the server rejects anything that isn't `#` and six hex digits (`red`, `#f80`, `ff8800` and `#ff880080` all fail). An empty value passes, so add [Required](./index.md#required) if a request must carry one.*

## Default Value
Without a default, a new form's colour field starts empty. Give it a [DefaultValue](./index.md#defaultvalue) to start on a colour:

::: code-group
<<< @/sandbox/fields/color.go#default-value{go} [static]
<<< @/sandbox/fields/color.go#default-value-fn{go} [callback]
:::

<IridiumDemo id="color-default-value" />

The picker shows a value the way the browser keeps it: `#FF8800` and `#f80` both show (and submit) as `#ff8800`. Anything that isn't a hex colour, like `red`, leaves the field empty, so stick to `#rrggbb` or `#rgb`.

## Restricting the Palette
The picker has no swatches or presets: users can pick any colour. To only accept some, use the `In` rule with lower case values, since that's what the browser sends:

::: code-group
<<< @/sandbox/fields/color.go#in{go} [static]
<<< @/sandbox/fields/color.go#in-fn{go} [callback]
:::

<IridiumDemo id="color-in" />

Pick anything other than the four colours and submit: the server rejects it. If users should only ever choose from a short list, a [Radio](./radio.md) or [Select](./select.md) keyed by hex values is friendlier.

`In`, `NotIn`, `Regex`, `NotRegex` and the starts/ends with rules are the string rules a colour picker offers. The ones that can't tell two colours apart, like `Alpha`, `Uppercase` or `ExactLength`, aren't available on it.

## Live
A [Live](./index.md#live) colour picker sends its request when the user commits a colour (the input's `change` event, usually when the picker closes), not while they drag around the palette, so [Debounce](./index.md#debounce) has no effect on it.

Here `Color` [Sets](../../reactivity.md#set) `Accent` to its opposite colour:

<<< @/sandbox/fields/color.go#live{go}

<IridiumDemo id="color-live" />


## Alpha & Colour Spaces
Some browsers support the [`alpha` and `colorspace`](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/color) attributes, which let users pick a transparent colour or one outside sRGB. Iridium doesn't have methods for them, but you can add them with [Attributes](./index.md#attributes).
The browser then sends a CSS colour (like `color(display-p3 1 0.5 0 / 0.8)`) instead of `#rrggbb`, which the implicit `HexColor` rule rejects, so turn implicit rules off:

<<< @/sandbox/fields/color.go#alpha{go}

Browsers without support ignore both attributes and keep sending `#rrggbb`.

## Read Only
A [ReadOnly](./index.md#readonly) picker shows its colour but doesn't open, by mouse or keyboard:

<<< @/sandbox/fields/color.go#read-only{go}

<IridiumDemo id="color-read-only" />

Like any read-only field, its value isn't written to your model unless it's also [Dehydrated](./index.md#dehydrated).

## Showing Colours in Tables
To show a saved colour in a table, give it to a [badge column's `CustomColorFn`](../../../tables/columns/badge.md#custom-colour), or colour whole rows with [RowBackgroundColorFn](../../../tables/index.md#row-styling).
