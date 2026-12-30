# Range
The range is a slider: users pick a number from a range by sliding the handle to their desired choice.

The range component works with one type of number: `float64`. Its typed callbacks (like [AfterStateUpdated](./index.md#afterstateupdated)) receive a `float64`.

Add a range to your form like so:

<<< @/sandbox/fields/range.go#basic{go}

<IridiumDemo id="range-basic" />

A slider always shows a number. On a new record it starts at its [Min](#min), or at its [DefaultValue](./index.md#defaultvalue), and that's what is stored if nobody moves it. A stored record's `NULL` shows at `Min` too, and stays `NULL` until someone moves the slider.

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Max
`Max` sets the highest selectable number in the range:

::: code-group
<<< @/sandbox/fields/range.go#max{go} [static]
<<< @/sandbox/fields/range.go#max-fn{go} [callback]
:::

<IridiumDemo id="range-max" />

**Defaults to 100.**

## Min
`Min` sets the lowest selectable number in the range:

::: code-group
<<< @/sandbox/fields/range.go#min{go} [static]
<<< @/sandbox/fields/range.go#min-fn{go} [callback]
:::

<IridiumDemo id="range-min" />

**Defaults to 0.**

## Step
`Step` sets how far the slider moves at a time. For example, a step of `5` moves the user's choice up or down by 5.

::: code-group
<<< @/sandbox/fields/range.go#step{go} [static]
<<< @/sandbox/fields/range.go#step-fn{go} [callback]
:::

<IridiumDemo id="range-step" />

**Defaults to 1.**

Steps don't have to be whole numbers:

<<< @/sandbox/fields/range.go#decimal{go}

<IridiumDemo id="range-decimal" />

*Min, Max and Step all have [implicit rules](../../validation.md#which-methods-have-implicit-rules): the server rejects a value outside the range, or one that isn't a whole number of steps from `Min`.*
