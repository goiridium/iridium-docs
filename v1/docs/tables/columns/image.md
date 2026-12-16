# Image Columns
Image columns allow you to render an image of your choice within the table. By default, the image column uses the value stored in the underlying struct field as the image's URL.

You can create an image column like so:

<<< @/sandbox/columns/image.go#intro{go}

<IridiumDemo id="image-column-intro" />

Images are shown as small (2rem) squares, cropped to fill them (`object-fit: cover`) rather than stretched.

### Common Methods
For a list of common column component methods, see [here](./index.md).

## Path
The `Path` method allows you to set the path to fetch the image from, instead of using the field's value. This value is directly injected into an `<img/>` tag's [src](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/img#src) attribute, so a local path, a remote URL or a `data:` URI all work.

::: code-group
<<< @/sandbox/columns/image.go#path{go} [static]
<<< @/sandbox/columns/image.go#path-remote{go} [callback]
:::

`PathFn` builds each row's path from its model. That makes the column's name free, since it no longer needs a field:

<<< @/sandbox/columns/image.go#path-fn{go}

<IridiumDemo id="image-column-path" />

If the path is empty, the column falls back to the field's value. If that's empty too, so is the cell.

## Alt Text
You can set the image's [alt](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/img#alt) text, which screen readers announce and browsers show when the image can't load, using the `AltPath` method (or `AltPathFn` per row):

<<< @/sandbox/columns/image.go#alt{go}

## Rounded
You can specify if the image should be *rounded* into a circle (default is square) with the `Rounded` method:

::: code-group
<<< @/sandbox/columns/image.go#rounded{go} [static]
<<< @/sandbox/columns/image.go#rounded-fn{go} [callback]
:::

<IridiumDemo id="image-column-rounded" />

## Size
To change the image's size (or anything else about the `<img>` tag), use [ComponentAttributes](./index.md#component-attributes):

<<< @/sandbox/columns/image.go#size{go}

The image keeps the size you give it, even in a narrow column. A `class` you pass is added to the image's own.

<IridiumDemo id="image-column-size" />

:::tip More Control
If you need more control over how your image is rendered, please see our [attributes](../../advanced/attributes.md) section, or reach for a [custom column](./custom.md).
:::
