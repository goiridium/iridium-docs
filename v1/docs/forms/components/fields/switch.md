# Switch
A switch is an on/off toggle that represents a boolean value, so it belongs on a `bool` struct field.

You can create a basic switch as so:

<<< @/sandbox/fields/switch.go#basic{go}

<IridiumDemo id="switch-basic" />

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Checkbox
The `Checkbox` method renders your switch as a checkbox instead. It's purely visual: the value is still a `bool`.

::: code-group
<<< @/sandbox/fields/switch.go#checkbox{go} [static]
<<< @/sandbox/fields/switch.go#checkbox-fn{go} [callback]
:::

<IridiumDemo id="switch-checkbox" />

## Accepted & Declined
To make a user turn a switch on, like accepting your terms, use the `Accepted` rule. It fails validation unless the switch is on.
`Declined` is its opposite: the switch must be left off.

<<< @/sandbox/fields/switch.go#accepted{go}

<IridiumDemo id="switch-accepted" />

*Switches also check their value is a boolean with an implicit [Boolean](../../validation.md#boolean) rule.*
