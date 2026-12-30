# Overriding Views
A view is the last step of a component's journey: a function that takes the component's *concrete* variant (everything resolved for the current request) and returns the `templ.Component` that gets rendered. <Tooltip text="What's a variant?" tip="You define static values or callbacks on a `resolvable` component, like a text input, which is resolved for the current request to a `concrete` component. Finally that `concrete` component is passed to a view to render your text input based on its final configuration."/>
Overriding a view means registering your own function in its place.

:::info Rendering Pipeline Notes
You don't have to understand how we resolve components to start overriding views. If you need more information on how this works, read the [introduction](./index.md), and its section on [the registry](./index.md#the-registry).
:::

## Overriding a View
First identify ***what*** you'll be overriding: its view name and its concrete type. See the [list of views](#view-list).

## Default Registration
To better understand how overrides work, take a look at Iridium's default registration for text inputs. Iridium runs it for you at startup:

<<< @/sandbox/advanced/pipeline.go#default-view{go}

`views.FormInput` is the view's name, a constant from `github.com/goiridium/iridium/bootstrap/views`. It knows what its view renders, a `*fields.InputConcrete`. `fieldViews` is Iridium's templ package for fields (`github.com/goiridium/iridium/view/core/field/components`): most view structs just embed their concrete and have a `Component` method that returns the actual `templ.Component`.

:::details Explanation
When you define a `FormInput` on a form, you're interacting with its `resolvable` variant when you call methods like `Label` or `LabelFn`. It's called a `resolvable` because those callbacks you write need to be ***resolved*** at runtime based on the current request.

When Iridium renders your form, it first builds a context struct for the current request, and passes it to your `resolvable` component to produce a `concrete` variant. The concrete variant holds the final options for your input for this request.

Iridium then takes that `concrete` variant, and looks up the view registered for its type (`*fields.InputConcrete`) under its name (`views.FormInput`), the function above.

**Each time a concrete input renders, Iridium runs that function to get the `templ.Component` that is rendered.**

:::info
Since you only replace the final `concrete` to `view` step, Iridium still builds the context and the concrete for you. Your view can use as much or as little of that concrete as it needs. Iridium only expects a `templ.Component` back, whatever it renders.
:::

## View Override Example
Let's say you want some of your inputs to show a character counter.

### Creating a custom templ component
Create a new `.templ` file for your component. This one takes Iridium's own input view and adds a counter under it:

<<< @/sandbox/advanced/views.templ#counted-input{templ}

:::tip
After you create or change a templ component, run `templ generate` to compile it.

<Tooltip text="That command doesn't work..." tip="No worries. It's probably not installed. Check out the templ documentation to get set up. <a target='_' href='https://templ.guide/quick-start/installation'>Link</a>"/>
:::

### Registering your new component
Somewhere in your <Tooltip text="initialization logic" tip="Your main function, or wherever you start Iridium. See 'Where to register' in the introduction."/>, override the view for the concrete input under the same name, so your function runs instead of ours:

<<< @/sandbox/advanced/views.go#override-input{go}

`bootstrap.ViewFor` returns the view your override replaces, Iridium's here, so yours can render it. The override applies to every text input in your app, so it only adds the counter to inputs that ask for it with a `data-counter` [attribute](../attributes.md), and renders Iridium's view for all the others:

<<< @/sandbox/advanced/views.go#counted-field{go}

<IridiumDemo id="overriding-input-view" />

*The Name input below it is untouched.*

### The type has to match
A view is looked up by its name **and** the concrete's exact type, so your function must take the same type as Iridium's (`*fields.InputConcrete` here, a pointer). The compiler checks it: `views.FormInput` is a `views.Name[*fields.InputConcrete]`, so a function for another type doesn't compile, and the error names the type to use.

[Columns and tab filters](#table-column-views) take your model in their type, so their names are plain strings, which the compiler can't check. There, `OverrideView` panics if the type isn't a pointer or an interface, but a function for a different pointer type is stored under a different key and silently never used.

To pass a name you keep in a `string` variable, give it its type: `views.Name[*fields.InputConcrete](name)`.

### Finishing Up
That's all it takes to override Iridium's input.

## Table & column views
A table, its rows and a table widget have one view for every model. Columns and tab filters take your model in their type (`*columns.TextColumnInstance[Account]`), so you can override them for one model only. Copy the type with care: the compiler [doesn't check it](#the-type-has-to-match).

<<< @/sandbox/advanced/resolvers.go#column-view{go}

<<< @/sandbox/advanced/views.templ#text-cell{templ}

An override wins whenever you make it, before or after Iridium registers its own views (see [where to register](./index.md#where-to-register)).

:::warning Keep what the scripts rely on
Tables, forms and selects are driven by Iridium's JavaScript, which finds its elements by their attributes (`data-col-key` on a cell, `name` on an input, ...). When you replace a view, keep those, ideally by rendering the attributes the concrete gives you, like the `<td>` above. Rendering Iridium's own view inside yours (like the counter) is the safest.
:::

A few views have something of their own to keep:

* **`FormSelect`, `SelectBlock`**: in the select's Alpine component, `fieldDisabled` says whether the field is disabled. Inside an option, `disabled` says whether that option is.
* **`FormSelectNative`, `SelectNativeBlock`**: render an option for a stored value that's [no longer offered](../../forms/components/fields/select.md#when-an-option-is-gone) (`HasOption` tells you). Without it, saving the form clears the field.
* **`MenuAction`**: give the item `role="menuitem"`, as the menu around it is a `role="menu"`.
* **`BadgeColumn`**: when `BadgesArr` isn't empty, the cell holds a [list](../../tables/columns/index.md#lists), with a badge for each of its items. Draw them all: each has a `DisplayValue(ctx)`, `GetBadgeClasses()` and `GetCustomStyle()` of its own.
* **`TableFooter`**: `LeftText` is already written for the reader's language ("1,234"). The number is `Paginator.TotalRecords`.
* **`Notification`**: the toast shows your view's HTML as it is, so [escape what your users typed, and give htmx elements their nonce](../../notifications/index.md#customizing-the-toast).
* **`PanelPage`**: render the widgets it gives you as they are, rather than asserting their types. Each is wrapped, so that [one that fails](../../widgets/index.md#when-a-widget-fails) doesn't take the page down.

## A single form page
A `PanelFormPage` can render its form in a view of its own with `ViewFn`, without touching any other page. Your function gets the resolved form, `*form.FormConcrete` (`github.com/goiridium/iridium/core/form`), and returns the page's content:

<<< @/sandbox/advanced/views.templ#page-view{templ}

<<< @/sandbox/advanced/views.go#page-view-usage{go}

<IridiumDemo id="overriding-page-view" />

`ViewFn` only lays out the page: the form inside it still re-renders itself (live updates, validation errors) with the default form view.

### FAQ
* Can I use a Go template instead?
    * At the bootstrapping level everything is understood via `templ.Component`. So no, but:
    * Templ works with Go templates: [see the templ guide](https://templ.guide/syntax-and-usage/using-with-go-templates)
* Does this have to override everything? Can I choose?
    * Yes, in your function you can use if statements and still call out to our original components, like the counter above. <Tooltip tip="Your function only gets the concrete, not the request. The templ component you return does get the request's context when it renders, though."/>

## View List
The view names are constants in `github.com/goiridium/iridium/bootstrap/views`. Each renders the concrete type listed next to it, which is the type your function takes.

### Fields
From `github.com/goiridium/iridium/core/field/fields`:

| Const | Concrete type | Renders |
|---|---|---|
| `FormInput` | `*fields.InputConcrete` | `FormInput` |
| `FormSelect` | `*fields.SelectConcrete` | `FormSelect` |
| `FormSelectNative` | `*fields.SelectNativeConcrete` | `FormSelect(...).Native()` |
| `FormSwitch` | `*fields.SwitchConcrete` | `FormSwitch` |
| `FormRadio` | `*fields.RadioConcrete` | `FormRadio` |
| `FormRange` | `*fields.RangeConcrete` | `FormRange` |
| `FormColor` | `*fields.ColorConcrete` | `FormColorPicker` |
| `FormTimePicker` | `*fields.TimeConcrete` | `FormTime` |
| `FormTextArea` | `*fields.TextAreaConcrete` | `FormTextArea` |
| `FormFileUpload` | `*fields.FileUploadConcrete` | `FormFileUpload` |

### Field blocks
Most field views render a *block*, the actual control with its label and messages. Blocks are shared with [table filters](../../tables/filters/index.md), so overriding one changes both. Each takes an interface from `github.com/goiridium/iridium/core/blocks/bfield`:

| Const | Type |
|---|---|
| `InputBlock` | `bfield.ITextInputBlock` |
| `SelectBlock` | `bfield.ISelectBlock` |
| `SelectNativeBlock` | `bfield.ISelectNativeBlock` |
| `SwitchBlock` | `bfield.ISwitchBlock` |
| `RadioBlock` | `bfield.IRadioBlock` |
| `RangeBlock` | `bfield.IRangeBlock` |
| `ColorBlock` | `bfield.IColorBlock` |
| `TimePickerBlock` | `bfield.ITimeBlock` |
| `TextAreaBlock` | `bfield.ITextAreaBlock` |
| `SelectSearch` | `collections.IOrderedMap[string, string]` (a searchable select's results) |

### Layouts
| Const | Concrete type |
|---|---|
| `Grid` | `*layout.GridConcrete` |
| `Card` | `*layout.CardConcrete` |
| `FieldSet` | `*layout.FieldSetConcrete` |
| `Repeater` | `*repeater.RepeaterConcrete` |
| `RepeaterCard` | `*repeater.RepeaterCardConcrete` |
| `KeyValue` | `*repeater.KeyValueConcrete` |
| `TabContainer` | `*tabs.TabContainerConcrete` |
| `Tab` | `*tabs.TabConcrete` |
| `Wizard` | `*wizard.WizardConcrete` |
| `WizardStep` | `*wizard.WizardStepConcrete` |

The packages are `core/field/layout` and its `repeater`, `tabs` and `wizard` subpackages.

### Forms
| Const | Concrete type |
|---|---|
| `FormViewBase` | `*form.FormConcrete`: every form |
| `FormViewModal` | `*form.FormConcrete`: a form in an action's modal |

### Buttons & menus
| Const | Concrete type |
|---|---|
| `Button` | `*blocks.ButtonConcrete` (`core/blocks`): every action's button |
| `TabButtons` | `*blocks.TabButtonsConcrete` |
| `Menu` | `*menu.MenuConcrete` (`core/layout/menu`): the user menu |
| `MenuAction` | `*actions.MenuActionConcrete` (`core/action/actions`) |
| `TableGroupedActions` | `*tableactions.RowGroupedActionsConcrete` (`core/table/tableactions`) |

### Tables
The table, row and footer views are shared by every model; the column and tab filter views are per model `T`, and render a view shared by every model, which you can override too:

| Const | Concrete type |
|---|---|
| `TableViewBase` | `*table.TableInstance`: the whole table |
| `TableViewData` | `*table.TableInstance`: its content, re-rendered on search, sort, filter, ... |
| `TableViewRow` | `*table.TableInstance`: just the rows, for refreshes that leave the rest alone |
| `TableRow` | `*table.TableRowInstance` |
| `TablePagination` | `*table.PaginationConcrete` |
| `TableFooter` | `*table.TableFooterConcrete` |
| `TextColumn`, `IconColumn`, `BadgeColumn`, `ImageColumn`, `SelectColumn`, `CustomColumn` | `*columns.TextColumnInstance[T]`, ..., shared: `*columns.TextCell`, ... (`core/table/column/columns`) |
| `TableTabsFilter` | `*filters.TabFilterConcrete[T]`, shared: `filters.ITabFilterView` (`core/table/filters`) |

The other filters render through the [field blocks](#field-blocks).

### Widgets
| Const | Concrete type |
|---|---|
| `StatWidget` | `*stats.StatsWidgetConcrete` (`core/widget/stats`) |
| `ChartWidget` | `*chart.ChartWidgetConcrete` (`core/widget/chart`) |
| `TableWidget` | `*tablewidget.TableWidgetInstance` (`core/widget/tablewidget`) |
| `FormWidget` | `*formwidget.FormWidgetInstance` (`core/widget/formwidget`) |

### Navigation
From `github.com/goiridium/iridium/core/layout/navigation`:

| Const | Concrete type |
|---|---|
| `NavBar` | `*navigation.NavBar` |
| `NavLinkGroup` | `*navigation.NavLinkGroup` |
| `NavLink` | `*navigation.NavLink` |
| `NavTopMenu` | `*navigation.NavTopMenu`: the branding at the top of the navigation |

### Pages & others
| Const | Concrete type |
|---|---|
| `PanelPage` | `*pages.PanelPageInstance` (`core/page/pages`): a page inside a panel |
| `BasePage` | `*page.BasePageInstance` (`core/page`): the document around a standalone form or table page |
| `ErrorView` | `*page.ErrorPageData` (`view/root/page`): every default [error page](./static_views.md#error-pages) |
| `Notification` | `*notification.Notification` (`core/notification`): a toast |

These, with the [display fields'](../../forms/components/display/index.md#overriding-a-view) views (`DisplayText`, ...), are all the views Iridium renders with. Action buttons, for example, render through `Button`.
