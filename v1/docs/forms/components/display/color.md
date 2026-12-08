# Colour
The colour display field shows a swatch beside each colour's text, as a [colour picker](../fields/color.md) stores it (`"#c2410c"`).

## Getting Started
Name the field after the colour. A slice shows a swatch per colour:

<<< @/sandbox/displayfields/color.go#color-basic{go}

<IridiumDemo id="display-color-basic" :min-height="200" />

A value that can't be read as one colour shows its text with an empty swatch, so a stored value can't add styles to the page.

## Hide Text
`HideText()` shows only the swatches. Each still names its colour for screen readers, and in its tooltip:

<<< @/sandbox/displayfields/color.go#color-hide-text{go}

<IridiumDemo id="display-color-hide-text" :min-height="160" />

## Copyable
`Copyable()` copies a colour when it's clicked:

<<< @/sandbox/displayfields/color.go#color-copyable{go}

<IridiumDemo id="display-color-copyable" :min-height="160" />

For the methods every display field shares, see [Display Fields](./index.md#common-methods).
