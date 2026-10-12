# Grid
Grids are the simplest form of the layout components. They will group particular items together on your form, but have no renderable content of their own.

You can create a grid as so:

<<< @/sandbox/layouts/grid.go#basic{go}

<IridiumDemo id="grid-basic" />

Notice there's nothing to see: the grid only exists to arrange what's inside it.

### Common Methods
For a list of common layout component methods, see [here](./index.md).

## Configuring your Grid
A grid has no special methods of its own, only the [shared layout methods](./index.md). What it's good for is columns: every layout
(and the form itself) lays its schema out on a [tailwind CSS grid](https://tailwindcss.com/docs/grid-template-columns), and a `FormGrid` lets
you carve out a section of your form with a different number of columns than the rest of it.

Two sides of that work together:
* **The layout** decides how many columns its schema is split into, with [SchemaColumnsFixed](./index.md#schemacolumnsfixed) or [SchemaColumns](./index.md#schemacolumns).
* **Each child** (a field or another layout) decides how many of those columns it spans, with `ColumnSpanFixed`/`ColumnsFixed`, `ColumnSpan` and `ColumnSpanFull`.

<<< @/sandbox/layouts/grid.go#columns{go}

<IridiumDemo id="grid-columns" />

:::info Field vs. layout method names
Fields set a fixed span with `ColumnSpanFixed`, layouts with `ColumnsFixed`. Both take the number of columns. See [fields](../fields/index.md#column-span) and [layouts](./index.md#fixed-columns).
:::

## Defaults
* A layout's schema is **1 column** until you say otherwise (and so is the form's).
* A child spans **1 column** until you say otherwise.

## Responsive Columns
Both the layout's columns and the children's spans can change with the viewport. Pass a map of breakpoint to columns:

<<< @/sandbox/layouts/grid.go#responsive{go}

<IridiumDemo id="grid-responsive" />

The breakpoints are tailwind's:

| Key  | Applies from |
|------|--------------|
| `xs` | 0px (the base, no prefix) |
| `sm` | 640px |
| `md` | 768px |
| `lg` | 1024px |
| `xl` | 1280px |

A few things to know about the map:
* **Values carry upwards.** A breakpoint you leave out uses the value of the closest smaller one, so `{"xs": 1, "lg": 4}` is 1 column up to `lg` and 4 from there. If you leave out `xs`, the base is 1.
* **Columns go from 1 to 12.** Iridium ships the CSS for `grid-cols-1` to `grid-cols-12` and `col-span-1` to `col-span-12` at each breakpoint above, nothing larger.
* **Skip `2xl`.** It's accepted, but no CSS is shipped for it, so a `2xl` value that differs from `xl` has no effect.

## Spans are clamped
A child can never be wider than the layout it's in. A span larger than the layout's columns is cut down to fit (and anything below 1 becomes 1), at every breakpoint:

<<< @/sandbox/layouts/grid.go#clamped{go}

<IridiumDemo id="grid-clamped" />

This is also what makes `ColumnSpanFull` work: it spans however many columns the surrounding layout has at each breakpoint.

## Nesting
A grid is a child like any other, so it can take up part of its parent and split that part into its own columns:

<<< @/sandbox/layouts/grid.go#nested{go}

<IridiumDemo id="grid-nested" />
