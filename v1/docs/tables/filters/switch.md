# Switch Filter
A switch filter allows you to filter your table based on a single boolean state.

:::info
Switch filters are only run when toggled on. In an *off* state, they are not included in
the request and their queries are not run.
:::

### Common Methods
For a list of common filter methods, see [here](./index.md).

:::tip
The examples on this page use `AboveTable()` so the filter sits in plain sight. See [Position](./index.md#position).
:::

## Getting Started
You can create a new switch filter like so:

<<< @/sandbox/filters/switch.go#intro{go}

<IridiumDemo id="filter-switch-intro" :min-height="300" />

Toggled on, the filter sends `true`, which the default match compares to the `bool` field of the same name. So the switch above keeps
the active tickets, and turning it off shows every ticket again (not just the inactive ones).

## Custom Query
To filter on anything other than a `bool` field being `true`, give the switch a query of its own on your driver:

<<< @/sandbox/filters/switch.go#custom{go}

<IridiumDemo id="filter-switch-custom" :min-height="300" />

## Checkbox
You can convert your switch filter to a checkbox like so (or decide per request with `CheckboxFn`):

<<< @/sandbox/filters/switch.go#checkbox{go}

<IridiumDemo id="filter-switch-checkbox" :min-height="300" />

## Default Value
To start with the switch toggled on, give it a default value of `"true"`:

<<< @/sandbox/filters/switch.go#default{go}

<IridiumDemo id="filter-switch-default" :min-height="300" />
