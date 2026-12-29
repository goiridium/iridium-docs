# Icon Columns
Icon columns render a [Lucide](https://lucide.dev) icon in each row of your table.

You can create an icon column like so:

<<< @/sandbox/columns/icon.go#icon{go}

An icon column doesn't display its field's value, so its name doesn't have to match a field. Without an icon, its cells stay empty.

### Common Methods
For a list of common column component methods, see [here](./index.md).

## Icon
The `Icon` method allows you to specify what icon to render inside each row, like the package icon above. `IconFn` picks one per row, for example from the row's status:

<<< @/sandbox/columns/icon.go#icon-fn{go}

<IridiumDemo id="icon-column-intro" />

The icons come from `github.com/goiridium/iridium-icons/icon/icons`. Return `nil` from `IconFn` to leave a cell empty.

:::tip
Icons don't explain themselves. Pair your icon column with a [CellTooltipFn](./index.md#tooltips) (hover the status icons above) so your users can tell what they mean. A screen reader reads the tooltip as the icon's name.
:::

## Customizing your icon
To vary your icon's colour, size or stroke, change the icon you return. Methods like `Stroke`, `StrokeWidth`, `Size` and `Class` return a styled copy, so the shared icon stays untouched:

<<< @/sandbox/columns/icon.go#styled{go}

[ComponentAttributes](./index.md#component-attributes) also apply to the icon's `<svg>`, which is handy for styling every icon in the column at once. They're added over the icon's own attributes, and a `class` is added to the icon's own class:

<<< @/sandbox/columns/icon.go#component-attributes{go}

<IridiumDemo id="icon-column-styling" />

You can learn more about this in our [icons](../../customization/icons.md) section.
