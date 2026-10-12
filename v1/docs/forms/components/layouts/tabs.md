# Tabs
Tabs allow you to specify multiple pages which users can switch between to view different content.

<<< @/sandbox/layouts/tabs.go#basic{go}

<IridiumDemo id="tabs-basic" :min-height="260" />

:::info
Tabs will submit all content on all pages when posting your form to the backend. 

Iridium currently preloads all content on each tab, and uses Alpine.js to switch tabs client side. HTMX/Server-side powered tabs will come after `V1`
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
`FormTabs` accepts a `Label`/`LabelFn`, and unlike other layouts it defaults to no label rather than its name.

:::warning
The label isn't displayed by the current tab view, so setting it has no visible effect for now.
:::

## Aside
You can position your tabs to the left of your tab's content as so:

::: code-group
<<< @/sandbox/layouts/tabs.go#aside{go} [static]
<<< @/sandbox/layouts/tabs.go#aside-fn{go} [callback]
:::

<IridiumDemo id="tabs-aside" />

## Tab - Title
You're able to specify the title of your tab using the `Title` method. Without one, the tab's name is shown.

<<< @/sandbox/layouts/tabs.go#title{go}

## Tab - Schema
You can specify the form components inside each your tabs by using the `Schema` method, just like any other layout.
See the [Tabs](#tabs) section above.

## Tab - Icons
You can specify a prefix and/or postfix icon for your tab using the `PrefixIcon` & `PostfixIcon` methods as so:

<<< @/sandbox/layouts/tabs.go#icons{go}

<IridiumDemo id="tabs-icons" />

The icons live in `github.com/goiridium/iridium-icons/icon/icons`. For a list of available icons, please see our [icons section](../../../customization/icons.md).

Both have a callback variant:

::: code-group
<<< @/sandbox/layouts/tabs.go#prefix-icon-fn{go} [prefix]
<<< @/sandbox/layouts/tabs.go#postfix-icon-fn{go} [postfix]
:::

## Tab - Badges
You can add a text badge before or after your tab's title using the `PrefixText` & `PostfixText` methods as so:

<<< @/sandbox/layouts/tabs.go#badges{go}

<IridiumDemo id="tabs-badges" />

Both have a callback variant, handy for counts:

::: code-group
<<< @/sandbox/layouts/tabs.go#prefix-text-fn{go} [prefix]
<<< @/sandbox/layouts/tabs.go#postfix-text-fn{go} [postfix]
:::

## Tab - Disabled
You can decide if a tab needs to be disabled using the `Disabled` method as so:

::: code-group
<<< @/sandbox/layouts/tabs.go#disabled{go} [static]
<<< @/sandbox/layouts/tabs.go#disabled-fn{go} [callback]
:::

<IridiumDemo id="tabs-disabled" />

:::info 
Disabled does not apply `hidden` to your tab's content, it will remove it completely from your HTML. Please be mindful of this when submitting forms.
:::

## Tab - Hidden
`Hidden` removes the tab entirely: there's no tab button and no content.

::: code-group
<<< @/sandbox/layouts/tabs.go#hidden{go} [static]
<<< @/sandbox/layouts/tabs.go#hidden-fn{go} [callback]
:::

<IridiumDemo id="tabs-hidden" />

## Tab - Shortcut
You can give a tab a keyboard shortcut with `Shortcut`. Its hint is shown on the tab button, and pressing it switches to that tab.
Click into the example below (outside a text field), then press `1` or `2`:

::: code-group
<<< @/sandbox/layouts/tabs.go#shortcut{go} [static]
<<< @/sandbox/layouts/tabs.go#shortcut-fn{go} [callback]
:::

<IridiumDemo id="tabs-shortcut" />

Shortcuts are written like `"Ctrl+K"` or `"Cmd+Shift+P"` (`Cmd`/`Mod` mean Cmd on macOS and Ctrl elsewhere). A shortcut without Ctrl, Cmd or Alt is ignored
while the user is typing in a field.

## Tab Order
Tabs are shown in the order you pass them to `Schema`, and the first one is open by default.

## Default Tab
You can specify the tab to open first using the `DefaultTab` method, by the tab's name.

**If it can't find your tab by its name, or that tab is hidden or disabled, the first available tab is chosen**

:::tip
Names are matched after they're turned into HTML ids, where anything other than letters, numbers, `-` and `_` becomes `_`. Stick to those characters in tab names you pass to `DefaultTab`.
:::

::: code-group
<<< @/sandbox/layouts/tabs.go#default-tab{go} [static]
<<< @/sandbox/layouts/tabs.go#default-tab-fn{go} [callback]
:::

<IridiumDemo id="tabs-default-tab" />

## Grid Columns
Your Form Tabs operate just like normal layouts. Each `FormTab` has its own grid, so every tab can have its own columns. [See more here](index.md)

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
