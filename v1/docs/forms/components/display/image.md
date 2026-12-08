# Image
The image display field shows each value as an image. Several values show as a row of images.

## Getting Started
The value is the image's address. `Alt` gives the images their alternative text:

<<< @/sandbox/displayfields/image.go#image-basic{go}

<IridiumDemo id="display-image-basic" :min-height="220" />

::: warning
In [CSP mode](../../../security.md#csp-mode), images load under the panel's content security policy, which allows your app's own origin and `data:` URLs only. Serve other images through your app.
:::

## URL
When you store something other than the address, such as a file's path or a record's name, `URLFn` turns each value into its image's address. An empty address shows no image for that value:

<<< @/sandbox/displayfields/image.go#image-url{go}

<IridiumDemo id="display-image-url" :min-height="200" />

Without `Alt`, an image's alternative text is its value's text (see [`FormatFn`](./index.md#format)). `AltFn` sets it per value.

## Size
`Size` sets the images' height: `"sm"` (32px), `"md"` (48px, the default), `"lg"` (96px) or `"xl"` (160px). Images keep their aspect ratio:

<<< @/sandbox/displayfields/image.go#image-size{go}

<IridiumDemo id="display-image-size" :min-height="320" />

## Circular
`Circular()` crops the images to circles, as for avatars:

<<< @/sandbox/displayfields/image.go#image-circular{go}

<IridiumDemo id="display-image-circular" :min-height="240" />

For the methods every display field shares, see [Display Fields](./index.md#common-methods).
