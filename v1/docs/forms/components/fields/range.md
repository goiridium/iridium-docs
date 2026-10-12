# Range
The range is a slider: users pick a number from a range by sliding the handle to their desired choice.

The range component works with one type of number in `V1`: `float64`. Its typed callbacks (like [AfterStateUpdated](./index.md#afterstateupdated)) receive a `float64`.

Ranges can be created on your form as follows:

<<< @/sandbox/fields/range.go#basic{go}

<IridiumDemo id="range-basic" />

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Max
The `max` number determines the highest selectable number in the range:

::: code-group
<<< @/sandbox/fields/range.go#max{go} [static]
<<< @/sandbox/fields/range.go#max-fn{go} [callback]
:::

<IridiumDemo id="range-max" />

**If no value is provided, the default is 100**

## Min
The `min` number determines the lowest selectable number in the range:

::: code-group
<<< @/sandbox/fields/range.go#min{go} [static]
<<< @/sandbox/fields/range.go#min-fn{go} [callback]
:::

<IridiumDemo id="range-min" />

**If no value is provided, the default is 0**

## Step
The `step` number determines the step of the slider. For example, a step of `5` means the user can increment or decrement their choice within the chosen range by 5 at a time.

::: code-group
<<< @/sandbox/fields/range.go#step{go} [static]
<<< @/sandbox/fields/range.go#step-fn{go} [callback]
:::

<IridiumDemo id="range-step" />

**If no value is provided, the default is 1**

Steps don't have to be whole numbers:

<<< @/sandbox/fields/range.go#decimal{go}

<IridiumDemo id="range-decimal" />

*Min, Max and Step all have [implicit rules](../../validation.md#which-methods-have-implicit-rules): the server rejects a value outside the range, or one that isn't a whole number of steps from `Min`.*
