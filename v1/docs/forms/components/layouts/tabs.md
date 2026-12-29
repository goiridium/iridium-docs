# Tabs
Tabs allow you to specify multiple pages which users can switch between to view different content.

<<< @/sandbox/layouts/tabs.go#basic{go}

<IridiumDemo id="tabs-basic" :min-height="260" />

:::info
Tabs submit the fields on every tab when your form is posted.

Every tab's content is rendered up front, and Alpine.js switches between tabs client side.

Tabs don't remember the active tab across reloads: a reload opens the [default tab](#default-tab) again.
:::

### Common Methods
For a list of common layout component methods, see [here](./index.md).

## Tabs
You're able to create any number of different tabs using the `FormTab` component inside your `FormTabs` schema method.

The name of your tab component, like `tab-1` or `tab-2` as shown below, can be any **unique** string within that `FormTabs`.

<<< @/sandbox/layouts/tabs.go#schema{go}

:::warning
A `FormTabs` schema only accepts `FormTab`s. Passing anything else (say a `FormInput` directly) panics when your form is built, so wrap your fields in a `FormTab` first.
:::

If you need dynamic control over which tabs show, use [Hidden](#tab-hidden) or [Disabled](#tab-disabled) on the tabs themselves.

## Label
`FormTabs` accepts a `Label`/`LabelFn`, shown as a title above the tab strip. Unlike other layouts it defaults to no label rather than its name.

<<< @/sandbox/layouts/tabs.go#label{go}

<IridiumDemo id="tabs-label" :min-height="220" />

## Aside
You can position your tabs to the left of their content like so:

::: code-group
<<< @/sandbox/layouts/tabs.go#aside{go} [static]
<<< @/sandbox/layouts/tabs.go#aside-fn{go} [callback]
:::

<IridiumDemo id="tabs-aside" />

On a phone there's no room beside the content, so the tabs sit above it.

## Tab - Title
You're able to specify the title of your tab using the `Title` method. Without one, the tab shows its name [in words](../fields/index.md#label).

<<< @/sandbox/layouts/tabs.go#title{go}

## Tab - Schema
You can specify the form components inside each of your tabs by using the `Schema` method, just like any other layout.
See the [Tabs](#tabs) section above.

## Tab - Icons
You can specify a prefix and/or postfix icon for your tab using the `PrefixIcon` & `PostfixIcon` methods like so:

<<< @/sandbox/layouts/tabs.go#icons{go}

<IridiumDemo id="tabs-icons" />

The icons live in `github.com/goiridium/iridium-icons/icon/icons`. For a list of available icons, please see our [icons section](../../../customization/icons.md).

Both have a callback variant:

::: code-group
<<< @/sandbox/layouts/tabs.go#prefix-icon-fn{go} [prefix]
<<< @/sandbox/layouts/tabs.go#postfix-icon-fn{go} [postfix]
:::

## Tab - Badges
You can add a text badge before or after your tab's title using the `PrefixText` & `PostfixText` methods like so:

<<< @/sandbox/layouts/tabs.go#badges{go}

<IridiumDemo id="tabs-badges" />

Both have a callback variant, handy for counts:

::: code-group
<<< @/sandbox/layouts/tabs.go#prefix-text-fn{go} [prefix]
<<< @/sandbox/layouts/tabs.go#postfix-text-fn{go} [postfix]
:::

## Tab - Disabled
You can decide if a tab needs to be disabled using the `Disabled` method like so:

::: code-group
<<< @/sandbox/layouts/tabs.go#disabled{go} [static]
<<< @/sandbox/layouts/tabs.go#disabled-fn{go} [callback]
:::

<IridiumDemo id="tabs-disabled" />

:::info 
A disabled tab's content isn't hidden with `hidden`: it isn't rendered at all. Its fields aren't submitted, so they keep the values the record already has.

Disabling the `FormTabs` itself, or a layout or form around it, disables the fields in every tab, but each tab can still be opened and shows its fields. That's what a record's view page does, since it disables its whole form.
:::

## Tab - Hidden
`Hidden` removes the tab entirely: there's no tab button and no content.

::: code-group
<<< @/sandbox/layouts/tabs.go#hidden{go} [static]
<<< @/sandbox/layouts/tabs.go#hidden-fn{go} [callback]
:::

<IridiumDemo id="tabs-hidden" />

## Keyboard
<kbd>Tab</kbd> stops once at a row of tabs, on the open one. From there <kbd>←</kbd> and <kbd>→</kbd> open the tab before and after (<kbd>↑</kbd> and <kbd>↓</kbd> in an [aside](#aside) container), and <kbd>Home</kbd> and <kbd>End</kbd> the first and last. A disabled tab is passed over.

## Tab - Shortcut
You can give a tab a keyboard shortcut with `Shortcut`. Its hint is shown on the tab button, and pressing it switches to that tab.
Click into the example below (outside a text field), then press `1` or `2`:

::: code-group
<<< @/sandbox/layouts/tabs.go#shortcut{go} [static]
<<< @/sandbox/layouts/tabs.go#shortcut-fn{go} [callback]
:::

<IridiumDemo id="tabs-shortcut" />

Shortcuts are written like `"Ctrl+K"` or `"Cmd+Shift+P"` (`Cmd`/`Mod` mean Cmd on macOS and Ctrl elsewhere). A shortcut without Ctrl, Cmd or Alt is ignored
while the user is typing in a field. See an [action's shortcut](../../../actions/index.md#shortcut) for the names of the keys.

## Tab Order
Tabs are shown in the order you pass them to `Schema`, and the first one is open by default.

## Default Tab
You can specify the tab to open first using the `DefaultTab` method, by the tab's name.

**If it can't find your tab by its name, or that tab is hidden or disabled, the first available tab is chosen.**

::: code-group
<<< @/sandbox/layouts/tabs.go#default-tab{go} [static]
<<< @/sandbox/layouts/tabs.go#default-tab-fn{go} [callback]
:::

<IridiumDemo id="tabs-default-tab" />

## Grid Columns
Tabs work just like other layouts. Each `FormTab` has its own grid, so every tab can have its own columns. [See more here](./index.md).

<<< @/sandbox/layouts/tabs.go#columns{go}

<IridiumDemo id="tabs-columns" />

## Validation
When a field on a tab that isn't open fails validation, Iridium switches to that tab so the user can see the error.
Submit the example below from the "Profile" tab:

<<< @/sandbox/layouts/tabs.go#validation{go}

<IridiumDemo id="tabs-validation" />

## Reactivity Notes

### Reactivity Nesting
To reach into or out of your tab components, you first enter the `FormTabs` component, then your specified `FormTab`.

**[More on reactivity](../../reactivity.md#pathing)**

<<< @/sandbox/layouts/tabs.go#reactivity{go}

<IridiumDemo id="tabs-reactivity" />
