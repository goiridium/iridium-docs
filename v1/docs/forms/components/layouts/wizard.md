# Wizard
A wizard breaks a long form into steps that users walk through one at a time with Back and Next buttons, then submit on the last step.

<<< @/sandbox/layouts/wizard.go#basic{go}

<IridiumDemo id="wizard-basic" :min-height="380" />

:::info
A wizard is purely visual: every step's fields are part of the same form, and submitting posts all of them in one go.
Like [tabs](./tabs.md), every step is rendered up front and Alpine.js switches between them client side, so moving between steps
never talks to the server.
:::

### Common Methods
For a list of common layout component methods, see [here](./index.md). Columns are set on each step, see [grid columns](#grid-columns).

## Steps
You create the steps of your wizard using the `WizardStep` component inside your `FormWizard` schema method.

The name of your step, like `step-1` or `step-2` as shown below, can be any **unique** string within that `FormWizard`.

<<< @/sandbox/layouts/wizard.go#schema{go}

Steps are shown in the order you pass them to `Schema`, and the wizard always starts on the first step that isn't hidden or [disabled](#step-disabled). There's no option to start
on a later step.

:::warning
A `FormWizard` schema only accepts `WizardStep`s. Passing anything else (say a `FormInput` directly) panics when your form is built, so wrap your fields in a `WizardStep` first.
:::

## Step - Label
You're able to specify the label shown under the step's marker using the `Label` method. Without one, the step shows its name [in words](../fields/index.md#label).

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
is replaced by the wizard's [Submit button](#submitting).

The step markers at the top show progress (current, completed, upcoming). By default they only reopen steps the user has already reached,
so users can go back to fix something but can't leap ahead. Markers work with the mouse and the keyboard (Enter or Space).

Pressing Enter in a field before the last step moves on to the next step, instead of submitting a half-filled form.

### Skippable
`Skippable` makes every step marker open its step, so users can jump straight to any step, forwards or backwards:

::: code-group
<<< @/sandbox/layouts/wizard.go#skippable{go} [static]
<<< @/sandbox/layouts/wizard.go#skippable-fn{go} [callback]
:::

<IridiumDemo id="wizard-skippable" :min-height="300" />

### Button Labels
You can change the text of the Back, Next and Submit buttons, say for translations or friendlier wording. They default to "Back", "Next" and "Submit".

::: code-group
<<< @/sandbox/layouts/wizard.go#button-labels{go} [static]
<<< @/sandbox/layouts/wizard.go#button-labels-fn{go} [callback]
:::

<IridiumDemo id="wizard-button-labels" :min-height="300" />

Without a `SubmitLabel` of its own, the wizard's Submit button takes the form's [submit label](../../index.md#submitlabel-submittooltip):

<<< @/sandbox/layouts/wizard.go#form-submit-label{go}

<IridiumDemo id="wizard-form-submit-label" :min-height="300" />

## Submitting
When a wizard is the only one directly in your form's schema, it has the form's Submit button, on its last step, and the form leaves out its own footer. There's only ever one Submit.

A wizard inside another layout, such as a [tab](./tabs.md), a [card](./card.md) or a [repeater's](./repeater.md) rows, has only Back and Next, and so have two wizards in one form. The form keeps its footer, whose Submit your users can reach from every step. Its label is the [form's](../../index.md#submitlabel-submittooltip): `SubmitLabel` on such a wizard has no button to name.

In another wizard's step, a wizard has only Back and Next too: the outer one has the Submit.

The Submit button isn't rendered where the form wouldn't show one (a [disabled](../../index.md#disabled) form, or a record's view page), or when the
wizard itself is [disabled](./index.md#disabled). Users can still walk through every step to read it.

A create form that stays on its page after a save comes back as a [fresh create form](../../index.md#after-a-submit), and its wizard
starts again on the first step, ready for the next record.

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
A disabled step keeps its marker, greyed out, but Back, Next and the markers pass over it: users can't open it. Every field on it is disabled, so
it isn't submitted with the form.

::: code-group
<<< @/sandbox/layouts/wizard.go#disabled{go} [static]
<<< @/sandbox/layouts/wizard.go#disabled-fn{go} [callback]
:::

<IridiumDemo id="wizard-disabled" :min-height="300" />

## Grid Columns
Each step lays its fields out in a grid, as a [tab](./tabs.md) does: give the step `SchemaColumns` (or `SchemaColumnsFixed`), and its fields a `ColumnSpan`.
A wizard's own `SchemaColumns` don't reach its steps, so set them on each step:

<<< @/sandbox/layouts/wizard.go#columns{go}

<IridiumDemo id="wizard-columns" :min-height="370" />

The wizard itself is placed in its surrounding schema like any other layout, so `ColumnSpan`, `ColumnSpanFixed` and `ColumnSpanFull` on the
`FormWizard` work as usual.

## Reactivity Notes

### Reactivity Nesting
To reach into or out of your wizard steps, you first enter the `FormWizard` component, then your specified `WizardStep`.

**[More on reactivity](../../reactivity.md#pathing)**

<<< @/sandbox/layouts/wizard.go#reactivity{go}

<IridiumDemo id="wizard-reactivity" :min-height="460" />

A live update re-renders the form but keeps the user on the step they were on.

## Attributes
`Attributes` on a `FormWizard` are placed on the wizard's outer container, and on a `WizardStep` on that step's content:

<<< @/sandbox/layouts/wizard.go#attributes{go}

<IridiumDemo id="wizard-attributes" :min-height="300" />

See [attributes](./index.md#attributes) for how a `class` is merged.
