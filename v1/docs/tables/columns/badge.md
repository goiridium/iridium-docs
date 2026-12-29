# Badge Columns
A badge column renders a badge in each cell of your table.

You can create a badge column like so:

<<< @/sandbox/columns/badge.go#intro{go}

<IridiumDemo id="badge-intro" />

Cells with an empty value, or one of nothing but spaces and invisible characters, show no badge at all.

A field that holds a list shows a badge for each item, on one line that is cut when it's too long for its cell. The callbacks about a badge (`VariantFn`, `CustomColorFn`, `PrefixIconFn`, `PostfixIconFn`) are asked about each: `ctx.Value` is that badge's item.

### Common Methods
For a list of common column component methods, see [here](./index.md).

## Options
A badge on a field that stores a key (`on_hold`) shows the key. `Options` shows its label instead, as on a [text column](./text.md#options), while `VariantFn`, `CustomColorFn` and the icon callbacks still get the key:

<<< @/sandbox/columns/badge.go#options{go}

## Prefix Icon
The `PrefixIcon` method allows you to specify an icon to precede the text of your badge:

::: code-group
<<< @/sandbox/columns/badge.go#prefix-icon{go} [static]
<<< @/sandbox/columns/badge.go#prefix-icon-fn{go} [callback]
:::

<IridiumDemo id="badge-prefix-icon" />

The icons come from `github.com/goiridium/iridium-icons/icon/icons`; see our [icons](../../customization/icons.md) section for more.

## Postfix Icon
The `PostfixIcon` method allows you to specify an icon to follow the text of your badge. Returning `nil` from the callback leaves the icon off:

::: code-group
<<< @/sandbox/columns/badge.go#postfix-icon{go} [static]
<<< @/sandbox/columns/badge.go#postfix-icon-fn{go} [callback]
:::

<IridiumDemo id="badge-postfix-icon" />

## Variant
The `Variant` method allows you to specify the style/colour of the badge. Without one, badges use `BadgePrimary`.

There are 8 supported variants, found in `github.com/goiridium/iridium/core/table/column/columns/config`:
* BadgePrimary
* BadgeSecondary
* BadgeDestructive
* BadgeOutline
* BadgeSuccess, BadgeWarning & BadgeInfo, in your theme's `--success`, `--warning` & `--info` colours
* BadgeDefault, which looks the same as BadgePrimary

<IridiumDemo id="badge-variants" />

::: code-group
<<< @/sandbox/columns/badge.go#variant{go} [static]
<<< @/sandbox/columns/badge.go#variant-fn{go} [callback]
:::

<IridiumDemo id="badge-variant" />

## Custom Colour
The `CustomColor` method allows you to define a custom colour. Give it a bare colour (like `#2563eb`) to paint the whole badge, or a list of CSS declarations for full control:

::: code-group
<<< @/sandbox/columns/badge.go#custom-color{go} [static]
<<< @/sandbox/columns/badge.go#custom-color-fn{go} [callback]
:::

<IridiumDemo id="badge-custom-color" />

When you set an opaque hex background without a text `color`, Iridium picks black or white text, whichever reads better on it.

:::tip More control
`CustomColor` sets the badge's `style` attribute. For anything else (classes, data attributes, Alpine directives), use [ComponentAttributes](./index.md#component-attributes), which applies its attributes to the badge too.
:::
