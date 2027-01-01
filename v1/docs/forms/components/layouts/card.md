# Card
Cards are a layout option that encloses your form components inside a bordered area.

You can create a card like so:

<<< @/sandbox/layouts/card.go#basic{go}

<IridiumDemo id="card-basic" />

### Common Methods
For a list of common layout component methods, see [here](./index.md).


## Label
You can specify the label displayed in the card's header like so. Without one, the card shows its name [in words](../fields/index.md#label): `shipping_address` reads *Shipping address*.

::: code-group
<<< @/sandbox/layouts/card.go#label{go} [static]
<<< @/sandbox/layouts/card.go#label-fn{go} [callback]
:::

<IridiumDemo id="card-label" />

## Description
You can specify the description for the card like so:

::: code-group
<<< @/sandbox/layouts/card.go#description{go} [static]
<<< @/sandbox/layouts/card.go#description-fn{go} [callback]
:::

<IridiumDemo id="card-description" />

## Inline
The `Inline` option will re-orient your card to a horizontal look where the card header is inline with the content.
On small screens, the card reverts to a top-down orientation automatically.

::: code-group
<<< @/sandbox/layouts/card.go#inline{go} [static]
<<< @/sandbox/layouts/card.go#inline-fn{go} [callback]
:::

<IridiumDemo id="card-inline" />

## Aside
The `Aside` option also gives your card a horizontal look with the header beside the content, but
places the header outside the card instead of inside it.

::: code-group
<<< @/sandbox/layouts/card.go#aside{go} [static]
<<< @/sandbox/layouts/card.go#aside-fn{go} [callback]
:::

<IridiumDemo id="card-aside" />

## Header Position
*These methods are for cards set to [aside](#aside) or [inline](#inline).*

### Header Left
The header sits on the left by default. You can set it explicitly with:

<<< @/sandbox/layouts/card.go#left-header{go}

### Header Right
To position the card's header on the right, use:

<<< @/sandbox/layouts/card.go#right-header{go}

<IridiumDemo id="card-right-header" />

### Header Position
To set the card's header position from a value, or dynamically, you can use the following. It accepts either `left` or `right`.

<<< @/sandbox/layouts/card.go#header-position{go}


## No Header
You can remove the card's header entirely like so:

::: code-group
<<< @/sandbox/layouts/card.go#no-header{go} [static]
<<< @/sandbox/layouts/card.go#no-header-fn{go} [callback]
:::

<IridiumDemo id="card-no-header" />

## Collapsible
You can make your card collapsible like so. Click the chevron in the header (or shift-click the header) to collapse it.

::: code-group
<<< @/sandbox/layouts/card.go#collapsible{go} [static]
<<< @/sandbox/layouts/card.go#collapsible-fn{go} [callback]
:::

<IridiumDemo id="card-collapsible" />

:::info
* Collapsing only applies to stacked cards: a card set to [Inline](#inline) or [Aside](#aside) is never collapsible.
* A collapsed card still submits everything inside it, and it opens itself when a field inside it fails validation.
:::

## Start Collapsed
When [Collapsible](#collapsible) is enabled, you can choose whether your card starts collapsed like so.
Try submitting the example below without a city: the card opens to show you the error.

::: code-group
<<< @/sandbox/layouts/card.go#start-collapsed{go} [static]
<<< @/sandbox/layouts/card.go#start-collapsed-fn{go} [callback]
:::

<IridiumDemo id="card-start-collapsed" />

## Collapse Duration
When [Collapsible](#collapsible) is enabled, you can choose how long the collapsing animation takes, as a `time.Duration` (half a second by default), like so:

::: code-group
<<< @/sandbox/layouts/card.go#collapse-duration{go} [static]
<<< @/sandbox/layouts/card.go#collapse-duration-fn{go} [callback]
:::

<IridiumDemo id="card-collapse-duration" />

This is powered by Alpine.js's [collapse plugin](https://alpinejs.dev/plugins/collapse).

## Minimum Collapse Height
When [Collapsible](#collapsible) is enabled, you can choose the minimum height of the collapsed card in pixels like so:

::: code-group
<<< @/sandbox/layouts/card.go#collapse-min{go} [static]
<<< @/sandbox/layouts/card.go#collapse-min-fn{go} [callback]
:::

<IridiumDemo id="card-collapse-min" />

The default is zero pixels, so a collapsed card's content is hidden completely.

This is powered by Alpine.js's [collapse plugin](https://alpinejs.dev/plugins/collapse).
