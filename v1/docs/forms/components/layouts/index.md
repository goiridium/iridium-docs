# Layouts
Layouts allow you to group form elements into a defined area in your form. This can be for organization/display purposes or for representing
model relationships cleanly.

Iridium has 6 built-in form layouts:

* [Grid](./grid.md)
* [Card](./card.md)
* [FieldSet](./fieldset.md)
* [Tabs](./tabs.md)
* [Wizard](./wizard.md)
* [Repeater](./repeater.md)

Additionally, layouts can be nested within each other for multiple layers of grouping.

:::info Layouts don't change your data
Layouts are purely visual. A field inside a layout still reads and writes the model field of the same name, so `FormInput("Email")`
maps to your model's `Email` whether it sits on the root form or three layouts deep. The exception is a [repeater](./repeater.md), whose fields
belong to each element of a slice. A layout's name is only used to
[reach fields through it](../../reactivity.md#pathing), e.g. `./details/Email`.
:::

----
# Common methods
All layouts share the same common methods. The examples below use a `FormCard`, but they work the same on every layout.

## Schema
The schema method allows you to pass in [components](../../index.md#form-components) (which are fields or layouts) to be rendered inside your chosen layout. You can nest components as deeply as you like.

<<< @/sandbox/layouts/layouts.go#schema{go}

<IridiumDemo id="layouts-schema" />

## SchemaColumnsFixed
You can set a fixed number of columns for your layout's internal grid like so:

::: code-group
<<< @/sandbox/layouts/layouts.go#schema-columns-fixed{go} [static]
<<< @/sandbox/layouts/layouts.go#schema-columns-fixed-fn{go} [callback]
:::

<IridiumDemo id="layouts-schema-columns-fixed" />

## SchemaColumns
You can allow your layout's columns to change with the viewport like so:

::: code-group
<<< @/sandbox/layouts/layouts.go#schema-columns{go} [static]
<<< @/sandbox/layouts/layouts.go#schema-columns-fn{go} [callback]
:::

<IridiumDemo id="layouts-schema-columns" />

These breakpoints are based on [tailwind's grid breakpoints](https://tailwindcss.com/docs/grid-template-columns): `xs`, `sm`, `md`, `lg`, `xl` & `2xl`, with 1 to 12 columns.
See [grid](./grid.md#responsive-columns) for how the map is filled in.

On `FormTabs` and `FormWizard`, schema columns lay out the fields inside each tab or step. A `FormTab` or `WizardStep` with `SchemaColumns` of its own uses those instead.

## ColumnSpanFixed
You can set a fixed number of columns that your layout will span within the schema it sits in like so:

::: code-group
<<< @/sandbox/layouts/layouts.go#columns-fixed{go} [static]
<<< @/sandbox/layouts/layouts.go#columns-fixed-fn{go} [callback]
:::

<IridiumDemo id="layouts-columns-fixed" />

*`ColumnSpanFixed` and `ColumnSpanFixedFn` are the same methods fields have.*

## ColumnSpan
You can allow your layout to change the number of columns it spans with the viewport like so:

::: code-group
<<< @/sandbox/layouts/layouts.go#column-span{go} [static]
<<< @/sandbox/layouts/layouts.go#column-span-fn{go} [callback]
:::

<IridiumDemo id="layouts-column-span" />

These breakpoints are based on [tailwind's grid column span breakpoints](https://tailwindcss.com/docs/grid-column).
A span is never wider than the schema it's in: it's [clamped](./grid.md#spans-are-clamped) to the surrounding columns.

## ColumnSpanFull
You can set your layout to take up an entire row of its surrounding schema like so:

<<< @/sandbox/layouts/layouts.go#column-span-full{go}

<IridiumDemo id="layouts-column-span-full" />

`ColumnSpanFullFn` decides it per request: the layout spans the full row when your callback returns `true`.

## Hidden
`Hidden` will hide your layout, and everything inside it, from the form.

*`Hidden` doesn't add a `hidden` attribute to your component: the component isn't rendered at all.*

::: code-group
<<< @/sandbox/layouts/layouts.go#hidden{go} [static]
<<< @/sandbox/layouts/layouts.go#hidden-fn{go} [callback]
:::

Here the address card only shows once the switch is on (the switch is [live](../fields/index.md#live), so the form re-renders when it changes):

<IridiumDemo id="layouts-hidden" />

## Visible
`Visible` will show your layout on the form. By default, all components are visible. It is the inverse of [Hidden](#hidden).

::: code-group
<<< @/sandbox/layouts/layouts.go#visible{go} [static]
<<< @/sandbox/layouts/layouts.go#visible-fn{go} [callback]
:::

<IridiumDemo id="layouts-visible" />

## Disabled
`Disabled` disables your layout and every component nested inside it. Those components can't be interacted with, and aren't submitted with the form.

::: code-group
<<< @/sandbox/layouts/layouts.go#disabled{go} [static]
<<< @/sandbox/layouts/layouts.go#disabled-fn{go} [callback]
:::

<IridiumDemo id="layouts-disabled" />

## Attributes
You can apply any number of arbitrary attributes to your layout's main container like so (a `FormTab`'s go on its tab button, a `WizardStep`'s on its content):

::: code-group
<<< @/sandbox/layouts/layouts.go#attributes{go} [static]
<<< @/sandbox/layouts/layouts.go#attributes-fn{go} [callback]
:::

<IridiumDemo id="layouts-attributes" />

A `class` you pass joins the layout's own classes instead of replacing them. A card, tabs, wizard or repeater drops an `x-data` you pass, since
Iridium's own Alpine component lives there (with [`EnableInternalAsserts`](../../../getting-started/global_config.md#enable-internal-asserts) on, the default in development, it panics instead), so put your Alpine component on an element inside or around the layout.

Learn more about [attributes](../../../advanced/attributes.md).
