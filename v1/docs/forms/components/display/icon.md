# Icon
The icon display field shows each value as an icon. Each icon carries its value's text for screen readers, and as its tooltip.

## Getting Started
A true/false value needs no options: true shows a green check, and false a red cross (read out as *true* and *false*, in the reader's language):

<<< @/sandbox/displayfields/icon.go#icon-bool{go}

<IridiumDemo id="display-icon-bool" :min-height="200" />

## Icon
`Icon` shows every value as one icon, and `IconFn` picks one per value. A value `IconFn` returns `nil` for shows its text instead:

<<< @/sandbox/displayfields/icon.go#icon-icon{go}

<IridiumDemo id="display-icon-icon" :min-height="200" />

See [Icons](../../../customization/icons.md) for the icons you can use.

## Tone
`Tone` draws every icon in one colour: `display.ToneSuccess`, `ToneWarning`, `ToneDanger`, `ToneInfo`, `TonePrimary` or `ToneMuted`. `ToneFn` picks one per value:

<<< @/sandbox/displayfields/icon.go#icon-tone{go}

<IridiumDemo id="display-icon-tone" :min-height="200" />

## Size
`Size` sets the icons' size: `"xs"`, `"sm"`, `"md"` (the default), `"lg"` or `"xl"`:

<<< @/sandbox/displayfields/icon.go#icon-size{go}

<IridiumDemo id="display-icon-size" :min-height="200" />

## A Rating
With [`StateArrFn`](./index.md#state), one value becomes several icons. Here a rating of 4 shows four filled stars out of five, and `FormatFn` names each star for screen readers:

<<< @/sandbox/displayfields/icon.go#icon-rating{go}

<IridiumDemo id="display-icon-rating" :min-height="160" />

For the methods every display field shares, see [Display Fields](./index.md#common-methods).
