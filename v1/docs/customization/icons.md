# Icons
Iridium's icons come from [Lucide](https://lucide.dev), through our separate [iridium-icons](https://github.com/goiridium/iridium-icons) package. Every Lucide icon is a ready to use Go value in `github.com/goiridium/iridium-icons/icon/icons`.

#### Icon list
Search [lucide.dev/icons](https://lucide.dev/icons) for the icon of your choice. Its Go name is the icon's name in PascalCase: `circle-user` is `icons.CircleUser`, `book-open` is `icons.BookOpen`.

<IridiumDemo id="icons-gallery" :min-height="430" />

## Using icons
Anywhere Iridium takes an icon (a field's `PrefixIcon`, an action's `Icon`, a resource's `NavIcon`, a notification, ...) it takes an `*icon.Icon`, so pass one in directly:

<<< @/sandbox/customization/icons.go#use{go}

## Customizing icons
Icons have a series of methods to customize them. Each returns a **copy**, so the shared `icons.X` value is never changed.

### Size
`Size` sets the icon's width & height. Icons are `sm` (16px) by default. The sizes below are at the browser's usual text size: an icon grows with it, as text does.

<<< @/sandbox/customization/icons.go#size{go}

| Size | `xxs` | `xs` | `sm` | `md` | `lg` | `xl` | `xxl` |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pixels | 6 | 12 | 16 | 24 | 32 | 48 | 64 |

The constants (`icon.SizeXS`, ...) live in `github.com/goiridium/iridium-icons/icon`. `Size` takes a plain string, so convert them with `string(...)`. An unknown size gives 24px.

### Stroke
`Stroke` sets the icon's stroke colour. It defaults to `currentColor`, so an icon normally takes the colour of the text around it.

<<< @/sandbox/customization/icons.go#stroke{go}

### StrokeWidth
`StrokeWidth` sets the width of the icon's lines (default `"2"`).

<<< @/sandbox/customization/icons.go#stroke-width{go}

### Class
`Class` adds to the icon's `class` [attribute](../advanced/attributes.md).

<<< @/sandbox/customization/icons.go#class{go}

:::warning Only classes in a stylesheet do anything
Iridium's stylesheet only contains the classes its own views use. Theme colours like `text-primary`, `text-destructive` and `text-muted-foreground` are there; arbitrary Tailwind classes (`text-red-500`, `size-6`, ...) are not, unless you [compile your own Tailwind CSS](./assets.md#compiling-your-own-tailwind-css). Use `Stroke` & `Size` when you just need a colour or size.
:::

### Attributes
`Attributes` sets the icon's [attributes](../advanced/attributes.md). It **replaces** any it had, including a `class` from `Class`, so call `Class` after it.

<<< @/sandbox/customization/icons.go#attributes{go}

### Naming an icon
An icon that stands alone needs a name for a screen reader. Give it an `aria-label`:

<<< @/sandbox/customization/icons.go#name{go}

In an [icon column](../tables/columns/icon.md) the cell's tooltip is the name.

### Component
`Component` returns the icon as a templ component, for your own templ files:

<<< @/sandbox/customization/icons.templ#component{templ}

## Your own icons
`icon.New` turns any SVG markup into an icon with all of the methods above. Pass the content of the `<svg>` element (its paths, circles, ...): Iridium adds the `<svg>` itself, with a `0 0 24 24` view box, no fill and a `currentColor` stroke, like Lucide's.

<<< @/sandbox/customization/icons.go#custom{go}

## Global customization
Each `icons.X` is a single shared value. The `Global` methods change it in place, so **every** use of that icon changes, including the ones inside Iridium (for example `icons.Trash2` on delete buttons).

<<< @/sandbox/customization/icons.go#global{go}

`GlobalSize` takes an `icon.Size`; `GlobalClass` & `GlobalAttributes` add to what the icon has. Call these once during start up, before your app serves requests: they aren't safe to call while pages render.

## Binary size
The `icons` package holds every Lucide icon (around 1,700, a few hundred KB of SVG data). Each is a package-level variable, so all of them are linked into your binary, and Iridium imports the package itself: using fewer icons doesn't make your binary smaller.
