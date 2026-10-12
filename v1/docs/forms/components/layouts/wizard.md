# Wizard
A wizard breaks a long form into steps that users walk through one at a time with Back and Next buttons, then submit on the last step.

<<< @/sandbox/layouts/wizard.go#basic{go}

<IridiumDemo id="wizard-basic" :min-height="380" />

:::info
A wizard is purely visual: every step's fields are part of the same form, and submitting posts all of them in one go.
Like [tabs](./tabs.md), every step is rendered up front and Alpine.js switches between them client side, so moving between steps
never talks to the server.
:::

:::warning No alias yet
The alias generator doesn't emit `FormWizard`/`WizardStep` yet (they're commented out as "coming after V1"). Until it does, add these two helpers
next to your generated aliases, swapping `Profile` for your model:

<<< @/sandbox/layouts/wizard.go#aliases{go}

The rest of this page uses them.
:::

### Common Methods
For a list of common layout component methods, see [here](./index.md). Note that [columns](#grid-columns) work differently inside a wizard.

## Steps
You create the steps of your wizard using the `WizardStep` component inside your `FormWizard` schema method.

The name of your step, like `step-1` or `step-2` as shown below, can be any **unique** string within that `FormWizard`.

<<< @/sandbox/layouts/wizard.go#schema{go}

Steps are shown in the order you pass them to `Schema`, and the wizard always starts on the first visible step. There's no option to start
on a later step.

:::warning
A `FormWizard` schema only accepts `WizardStep`s. Passing anything else (say a `FormInput` directly) panics when your form is built, so wrap your fields in a `WizardStep` first.
:::

## Step - Label
You're able to specify the label shown under the step's marker using the `Label` method. Without one, the step's name is shown.

<<< @/sandbox/layouts/wizard.go#label{go}

## Step - Description & Icon
You can add a short description under the label with `Description`, and replace the step's number in its marker with an icon using `Icon`:

<<< @/sandbox/layouts/wizard.go#icons{go}

<IridiumDemo id="wizard-icons" :min-height="310" />

The icons live in `github.com/goiridium/iridium-icons/icon/icons`. For a list of available icons, please see our [icons section](../../../customization/icons.md).

Both have a callback variant:

::: code-group
<<< @/sandbox/layouts/wizard.go#description-fn{go} [description]
<<< @/sandbox/layouts/wizard.go#icon-fn{go} [icon]
:::

## Navigation
Users move through the wizard with the Back and Next buttons at the bottom. Back is hidden on the first step, and on the last step Next
is replaced by the wizard's Submit button.

By default the step markers at the top only show progress (current, completed, upcoming): clicking them does nothing, not even for steps
the user has already visited.

### Skippable
`Skippable` makes every step marker clickable, so users can jump straight to any step, forwards or backwards:

::: code-group
<<< @/sandbox/layouts/wizard.go#skippable{go} [static]
<<< @/sandbox/layouts/wizard.go#skippable-fn{go} [callback]
:::

<IridiumDemo id="wizard-skippable" :min-height="300" />

:::info
The markers are mouse only for now: they can be focused with Tab, but Enter and Space don't activate them.
:::

### Button Labels
You can change the text of the Back, Next and Submit buttons, say for translations or friendlier wording. They default to "Back", "Next" and "Submit".

::: code-group
<<< @/sandbox/layouts/wizard.go#button-labels{go} [static]
<<< @/sandbox/layouts/wizard.go#button-labels-fn{go} [callback]
:::

<IridiumDemo id="wizard-button-labels" :min-height="300" />

The wizard's Submit button doesn't pick up the form's own [submit label](../../index.md#submitlabel-submittooltip), so set `SubmitLabel` on the wizard when you want something other than "Submit".

## Submitting
The wizard brings its own Submit button, shown on the last step. It's meant to replace the form's footer, but currently the form's own
footer (and its Submit button) still shows under the wizard. Until that's fixed, hide it with the form's [HideFooter](../../index.md#hidefooter),
as every example on this page does:

<<< @/sandbox/layouts/wizard.go#hide-footer{go}

:::warning
* Pressing Enter in a text field submits the whole form from **any** step, not just the last one, just as it would in any other form.
* The wizard's Submit button is always rendered, even when the form or wizard is [disabled](./index.md#disabled) or the form is a view page.
:::

## Validation
There's no validation per step: Next always moves on, even when the current step has errors. The whole form is validated when it's submitted,
the same way every other Iridium form is.

When a field fails validation (the browser's own checks like `required`, or Iridium's after the form is posted), the wizard jumps back to the
earliest step with an error so the user can see it. Fill in nothing, click Next to the last step and submit:

<<< @/sandbox/layouts/wizard.go#validation{go}

<IridiumDemo id="wizard-validation" :min-height="380" />

## Step - Hidden
`Hidden` removes a step entirely: there's no marker and no content, and the remaining steps are renumbered.

::: code-group
<<< @/sandbox/layouts/wizard.go#hidden{go} [static]
<<< @/sandbox/layouts/wizard.go#hidden-fn{go} [callback]
:::

Here the address step only appears once "Ship to me" is on (the switch is [live](../fields/index.md#live), so the form re-renders when it changes).
The user stays on the step they're on when a step before it appears or disappears.

<IridiumDemo id="wizard-hidden-fn" :min-height="380" />

:::tip
A step's callbacks start from inside the wizard, so a sibling step is reached by its name (`account/ShowAddress`), not `../account/ShowAddress`.
See [pathing](../../reactivity.md#pathing).
:::

## Step - Disabled
A disabled step is still part of the wizard and can be visited, but every field on it is disabled, so it can't be edited and isn't submitted with the form.
The step's marker looks the same as any other.

::: code-group
<<< @/sandbox/layouts/wizard.go#disabled{go} [static]
<<< @/sandbox/layouts/wizard.go#disabled-fn{go} [callback]
:::

<IridiumDemo id="wizard-disabled" :min-height="300" />

## Grid Columns
Unlike other layouts, a wizard and its steps don't lay their content out on a grid: fields are simply stacked. `SchemaColumns` and `SchemaColumnsFixed`
on a `FormWizard` or `WizardStep` have no effect, and neither does a `ColumnSpan` on a field placed directly in a step.

To use columns inside a step, wrap its fields in a [FormGrid](./grid.md):

<<< @/sandbox/layouts/wizard.go#columns{go}

<IridiumDemo id="wizard-columns" :min-height="370" />

The wizard itself is placed in its surrounding schema like any other layout, so `ColumnSpan`, `ColumnsFixed` and `ColumnSpanFull` on the
`FormWizard` work as usual.

## Reactivity Notes

### Reactivity Nesting
To reach into or out of your wizard steps, you first enter the `FormWizard` component, then your specified `WizardStep`.

**[More on reactivity](../../reactivity.md#pathing)**

<<< @/sandbox/layouts/wizard.go#reactivity{go}

<IridiumDemo id="wizard-reactivity" :min-height="460" />

A live update re-renders the form but keeps the user on the step they were on.

## Attributes
`Attributes` on a `FormWizard` are placed on the wizard's outer container. On a `WizardStep` they're currently ignored, see the
[warning in common methods](./index.md#attributes).
