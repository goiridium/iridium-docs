# Card
Cards are a layout option that encloses your form components inside a bordered area.

You can create a card as so:

<<< @/sandbox/layouts/card.go#basic{go}

<IridiumDemo id="card-basic" />

### Common Methods
For a list of common layout component methods, see [here](./index.md).


## Label
You can specify the label displayed in the card's header as so. Without one, the card's name is shown.

::: code-group
<<< @/sandbox/layouts/card.go#label{go} [static]
<<< @/sandbox/layouts/card.go#label-fn{go} [callback]
:::

<IridiumDemo id="card-label" />

## Description
You can specify the description for the card as so:

::: code-group
<<< @/sandbox/layouts/card.go#description{go} [static]
<<< @/sandbox/layouts/card.go#description-fn{go} [callback]
:::

<IridiumDemo id="card-description" />

## Inline
The `Inline` option will re-orient your card to a horizontal look where the card header is inline with the content.
On small screens, the card will revert to a top-down orientation automatically

::: code-group
<<< @/sandbox/layouts/card.go#inline{go} [static]
<<< @/sandbox/layouts/card.go#inline-fn{go} [callback]
:::

<IridiumDemo id="card-inline" />

## Aside
The `Aside` option will re-orient your card to a horizontal look where the card header is inline with the content. 

`Aside` does not include the card's header inside the card itself, instead placing it outside the card.

::: code-group
<<< @/sandbox/layouts/card.go#aside{go} [static]
<<< @/sandbox/layouts/card.go#aside-fn{go} [callback]
:::

<IridiumDemo id="card-aside" />

## Header Position
*These methods only apply when the card is set to [aside](#aside), or [inline](#inline)*

### Header Left
The header sits on the left by default. You can set it explicitly with:

<<< @/sandbox/layouts/card.go#left-header{go}

### Header Right
To position the card's header to the right, you can do so with:

<<< @/sandbox/layouts/card.go#right-header{go}

<IridiumDemo id="card-right-header" />

### Header Position
To set the card's header position from a value, or dynamically, you can use the following. It accepts either `left` or `right`.

<<< @/sandbox/layouts/card.go#header-position{go}


## No Header
You can remove the card's header entirely as so:

::: code-group
<<< @/sandbox/layouts/card.go#no-header{go} [static]
<<< @/sandbox/layouts/card.go#no-header-fn{go} [callback]
:::

<IridiumDemo id="card-no-header" />

## Collapsible
You can allow your card to be collapsible as so. Click the chevron in the header (or shift-click the header) to collapse it.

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
When [Collapsible](#collapsible) is enabled, you can choose whether your card starts collapsed as so.
Try submitting the example below without a city: the card opens to show you the error.

::: code-group
<<< @/sandbox/layouts/card.go#start-collapsed{go} [static]
<<< @/sandbox/layouts/card.go#start-collapsed-fn{go} [callback]
:::

<IridiumDemo id="card-start-collapsed" />

## Collapse Duration
When [Collapsible](#collapsible) is enabled, you can choose how long the collapsing animation takes, as a `time.Duration` (half a second by default), as so:

::: code-group
<<< @/sandbox/layouts/card.go#collapse-duration{go} [static]
<<< @/sandbox/layouts/card.go#collapse-duration-fn{go} [callback]
:::

<IridiumDemo id="card-collapse-duration" />

This is powered by alpine's [collapse plugin](https://alpinejs.dev/plugins/collapse)

## Minimum Collapse Height
When [Collapsible](#collapsible) is enabled, you can choose the minimum height of your section in pixels as so:

::: code-group
<<< @/sandbox/layouts/card.go#collapse-min{go} [static]
<<< @/sandbox/layouts/card.go#collapse-min-fn{go} [callback]
:::

<IridiumDemo id="card-collapse-min" />

Zero pixels is the default (in other words, it completely hides your section as its default behaviour).

This is powered by alpine's [collapse plugin](https://alpinejs.dev/plugins/collapse)
