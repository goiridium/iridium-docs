# Tab Filter
A tab filter shows a row of tabs. Clicking a tab filters your table by that tab's key, and clicking it again clears the filter.

### Common Methods
For a list of common filter methods, see [here](./index.md). Tab filters support `Label`, `Hidden`/`HiddenFn`,
`HideFromActiveFilters` and the [positions](./index.md#position), but not `Disabled`, `Attributes` or the default value
methods: they have [DefaultTab](#default-tab) instead.

:::info
A tab filter renders just its tabs: its `Label`, `Description` and `Tooltip` aren't shown.
:::

## Getting Started
You can create a tab filter as so. Tabs usually sit above the table:

<<< @/sandbox/filters/tabs.go#intro{go}

<IridiumDemo id="filter-tabs-intro" :min-height="300" />

The key of each tab is the value the filter sends to your driver, which by default matches the field of the same name
(see [How a filter matches](./index.md#how-a-filter-matches)). The value is the tab's label, which the *Active filters* bar shows too.
Tabs with an empty key are skipped.

## Default Tab
`DefaultTab` selects a tab when the table is first shown:

<<< @/sandbox/filters/tabs.go#default-tab{go}

<IridiumDemo id="filter-tabs-default" :min-height="300" />

## Required
`Required` makes sure a tab is always selected: removing the filter (its chip, *Clear all*, clicking the selected tab) brings back
the default tab instead. Pair it with `DefaultTab`:

<<< @/sandbox/filters/tabs.go#required{go}

<IridiumDemo id="filter-tabs-required" :min-height="300" />

## Sticky
`Sticky` is `Required` plus [HideFromActiveFilters](./index.md#hide-from-active-filters): the tabs are the only control for the filter.
Together with an *All* tab, that gives you the classic tab strip:

<<< @/sandbox/filters/tabs.go#sticky{go}

<IridiumDemo id="filter-tabs-sticky" :min-height="300" />

The `all` key isn't a status, so the driver gets a query of its own that lets every ticket through for it.

## Multiple
`Multiple` lets your users select any number of tabs, including none (`MultipleFn` decides per request).
The filter then sends every selected key, and the default match keeps a record holding any one of them:

<<< @/sandbox/filters/tabs.go#multiple{go}

<IridiumDemo id="filter-tabs-multiple" :min-height="300" />

## Tabs Fn
To build the tabs on each request, use `TabsFn`. Here the labels count the tickets in each status:

<<< @/sandbox/filters/tabs.go#tabs-fn{go}

<IridiumDemo id="filter-tabs-fn" :min-height="300" />

If you already have an [ordered map](./select.md#options), hand it over with `TabsOrderedMap`:

<<< @/sandbox/filters/tabs.go#tabs-ordered-map{go}

## Shortcuts
`TabsShortcuts` gives tabs a keyboard shortcut, by key (`TabsShortcutsFn` decides per request). Shortcuts are written like
`"Ctrl+K"` or `"Cmd+Shift+P"`, where `Cmd` (or `Mod`) is the platform's main modifier:

<<< @/sandbox/filters/tabs.go#shortcuts{go}

<IridiumDemo id="filter-tabs-shortcuts" :min-height="300" />

## Tabs Attributes
`TabsAttributes` puts [attributes](../../advanced/attributes.md) on single tab buttons, by key (`TabsAttributesFn` decides per request):

<<< @/sandbox/filters/tabs.go#attributes{go}

<IridiumDemo id="filter-tabs-attributes" :min-height="300" />
