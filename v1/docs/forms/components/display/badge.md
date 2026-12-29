# Badge
The badge display field shows each value as a badge, styled like a [badge column](../../../tables/columns/badge.md)'s. Its style can follow the value, so a status reads at a glance.

## Getting Started
Name the field after the value to show. A slice shows a badge per item:

<<< @/sandbox/displayfields/badge.go#badge-basic{go}

<IridiumDemo id="display-badge-basic" :min-height="200" />

## Variant
`Variant` sets every badge's built-in style: `display.BadgePrimary` (the default), `BadgeSecondary`, `BadgeDestructive`, `BadgeOutline`, `BadgeSuccess`, `BadgeWarning` or `BadgeInfo`:

<<< @/sandbox/displayfields/badge.go#badge-variant{go}

<IridiumDemo id="display-badge-variant" :min-height="240" />

`VariantFn` picks each badge's style from its value:

<<< @/sandbox/displayfields/badge.go#badge-variant-fn{go}

<IridiumDemo id="display-badge-variant-fn" :min-height="160" />

## Colour
`Color` paints every badge a colour (`"#16a34a"`), or gives it CSS declarations (`"background: #16a34a; color: white"`). A hex background without a text colour gets black or white text, whichever reads better. `ColorFn` picks each badge's colour from its value, and an empty colour keeps the badge's variant:

<<< @/sandbox/displayfields/badge.go#badge-color{go}

<IridiumDemo id="display-badge-color" :min-height="200" />

## Icon
`Icon` puts an icon before every badge's text, and `IconFn` picks one per value (`nil` shows none):

<<< @/sandbox/displayfields/badge.go#badge-icon{go}

<IridiumDemo id="display-badge-icon" :min-height="200" />

## Copyable
`Copyable()` copies a badge's text when it's clicked:

<<< @/sandbox/displayfields/badge.go#badge-copyable{go}

<IridiumDemo id="display-badge-copyable" :min-height="160" />

To show a status code as a name while picking the variant from the code, give the badge its [`Options`](./index.md#options). For the methods every display field shares, see [Display Fields](./index.md#common-methods).
