# Columns
Columns define what data your table shows, and how.

Iridium currently supports the following columns:
* [Text](./text.md)
* [Icon](./icon.md)
* [Badge](./badge.md)
* [Image](./image.md)
* [Custom](./custom.md)
* [Select](#select-column) (an inline editable select, see below)

You add them to your table with the `Columns` method:

<<< @/sandbox/columns/index.go#overview{go}

<IridiumDemo id="columns-overview" />

The name you give a column is the name of the struct field it displays. Iridium turns that field's value into a string for the cell (a `time.Time` becomes something like `2026-01-05T09:00:00.000`), which you can reshape with [State](#state).
A column doesn't have to match a field though: give it any name and fill it in with `StateFn`, or with the column's own callbacks (`IconFn`, `PathFn`, `ComponentFn`...).

A field that holds a list, such as a `[]string`, a `datatypes.JSONSlice[string]` or a `pq.StringArray`, shows every item in a [text](./text.md) or [badge](./badge.md) column, and its first item in an image or select column. See [lists](#lists).

:::warning Column names are unique
Column names must be unique within a table. Two columns of the same name in one `Columns` call stop your app in development (and are logged in production).
A later `Columns` call replaces the column of the same name instead.
:::

Columns have a list of shared methods. Certain methods apply to the `column` itself (its header, sorting, visibility), while others configure each individual `cell` within that `column`. Column level callbacks receive a `*ctxdriver.Column` (the current request). Cell level callbacks receive a `*ctxdriver.TableCell[T]` with the row's `Model` and the cell's `Value`, as text (and, for a [list](#lists), its items in `Values`).

## Label
The `Label` method allows you to define a custom label for this column. By default, the label is the column's name in words: `CreatedAt` reads *Created at*, and `Customer.Name` reads *Name*.

::: code-group
<<< @/sandbox/columns/index.go#label{go} [static]
<<< @/sandbox/columns/index.go#label-fn{go} [callback]
:::

<IridiumDemo id="columns-label" />

## Tooltips
`Tooltip` adds a hint to the column's header, shown when it's hovered or focused. `CellTooltip` does the same for every cell in the column, and `CellTooltipFn` lets each cell say something different.

::: code-group
<<< @/sandbox/columns/index.go#tooltip{go} [header]
<<< @/sandbox/columns/index.go#cell-tooltip{go} [cells]
:::

<IridiumDemo id="columns-tooltips" />

`Tooltip` has a callback version too: `TooltipFn`.

## Sortable
The `Sortable` method indicates that this column can be sorted by your user. Columns aren't sortable by default.

:::info
Iridium's built-in [drivers](../../drivers/data/index.md) sort your rows for you.
:::

::: code-group
<<< @/sandbox/columns/index.go#sortable{go} [static]
<<< @/sandbox/columns/index.go#sortable-fn{go} [callback]
:::

<IridiumDemo id="columns-sortable" />

The header of a sortable column is a button, so your users can sort from the keyboard too, with Tab, then Enter or Space.

### Custom sorting
The default sort compares the field's values. When that's not what you want, register your own sort for the column's name on your [driver](../../drivers/data/index.md) with `WithSort`.
Here we sort statuses in their workflow order (draft, active, archived) instead of alphabetically:

<<< @/sandbox/columns/index.go#custom-sort{go}

<IridiumDemo id="columns-custom-sort" />

With the slice driver your function reports whether `a` comes before `b`, and handles the direction itself. With the GORM driver, `WithSort(name, func(query *gorm.DB, sort driver.Sort) *gorm.DB)` returns the query with your ordering applied.

## Searchable
The `Searchable` method indicates that this column should be searchable by your user.
If any column has the `Searchable` method applied, a search box will appear on your table. `Searchable` can be applied
to as many columns as needed, and all will be searched at the same time.

A search is matched without the spaces around it, so a pasted `" Ada "` finds *Ada*.

:::info
Iridium's built-in [drivers](../../drivers/data/index.md) search your rows for you.
:::

::: code-group
<<< @/sandbox/columns/index.go#searchable{go} [static]
<<< @/sandbox/columns/index.go#searchable-fn{go} [callback]
:::

<IridiumDemo id="columns-searchable" />

### Custom searching
Like sorting, you can replace the default search (a case-insensitive "contains") for a column by registering `WithSearch` on your driver. Here, searching `1001`, `sku1001` or `#1001` all find `SKU-1001`:

<<< @/sandbox/columns/index.go#custom-search{go}

<IridiumDemo id="columns-custom-search" />

With the GORM driver, `WithSearch(name, func(query *gorm.DB, search driver.Search) *gorm.DB)` adds your own `Where` clause.

## State
The `State` method allows hooking into the cell value before it is rendered, allowing you to modify the value before it is displayed on a per-cell/per-record basis.

::: code-group
<<< @/sandbox/columns/index.go#state{go} [static]
<<< @/sandbox/columns/index.go#state-fn{go} [callback]
:::

<IridiumDemo id="columns-state" />

`StateFn` is also the place for formatting: see [formatting text](./text.md#formatting-values) for dates, prices and booleans.

`StateFn` hands you the value as a string. `StateFnAs` reads it as the type your callback names instead (`func(value time.Time, ctx *ctxdriver.TableCell[T]) (string, error)`); a value that doesn't read as that type is shown as it is.

### Lists
For a field that holds a list, `StateFn` gets the items as one text ("lighting, sale, furniture"), and one by one in `ctx.Values`. `StateFnAs` reads them as a slice:

```go
TextColumn("Tags").StateFnAs(func(tags []string, ctx *ctxdriver.TableCell[models.Product]) (string, error) {
	return fmt.Sprintf("%d tags", len(tags)), nil
})
```

What the callback returns is one text again: a badge column with a `StateFn` shows one badge.

## Toggleable
`Toggleable` lets your users show and hide the column themselves, from the columns button above the table. `HiddenByDefault` does the same, but starts with the column hidden.

<<< @/sandbox/columns/index.go#toggleable{go}

What a user shows or hides is kept in the URL, so it stays that way after a reload and in a link they share.

<IridiumDemo id="columns-toggleable" :min-height="300" />

A hidden column isn't rendered or fetched, but your users can show it again from the columns menu (or the URL), so hiding isn't access control. To keep a column from ever reaching the browser, use [Exclude](#exclude-include).

## Resizable
`Resizable` lets your users drag the column's right edge to change its width. Widths are saved in the URL, so they survive a reload. Double click the edge to reset it.

A table's columns share its width by their content, so a wide table has no empty strip on one side. A column your user resizes keeps exactly the width they gave it, and the columns they haven't touched take up the difference: they grow when a column is narrowed and give room up when one is widened. The table only scrolls sideways once those columns are down to their content. If every column has been resized, the space left over sits after the last one.

<<< @/sandbox/columns/index.go#resizable{go}

## Max Text Width
`MaxTextWidth` caps the column's width (in pixels) and truncates whatever doesn't fit. Long descriptions are the usual suspect:

<<< @/sandbox/columns/index.go#max-text-width{go}

<IridiumDemo id="columns-resizable" />

## Click To Copy
`ClickToCopy` copies the cell's text to your user's clipboard when they click it. Handy for IDs, SKUs and emails. They get what the cell shows: a date as `Date` writes it, an amount as `Money` does, an option's label, a list's items joined with commas. A text that `Limit` cut is copied whole, and a `Placeholder` isn't copied.

<<< @/sandbox/columns/index.go#click-to-copy{go}

<IridiumDemo id="columns-click-to-copy" />

The click doesn't reach the row, so it won't also trigger a [row click](../index.md#row-clicks). Pass `false` (`ClickToCopy(false)`) to turn it back off.

To copy the stored value, leave the format off the column. To show one text and copy another, name the one to copy in the cell's `data-copy-value`:

```go
TextColumn("Total").Money("USD").ClickToCopy().
	CellAttributesFn(func(ctx *ctxdriver.TableCell[models.Order]) (templ.Attributes, error) {
		return templ.Attributes{"data-copy-value": ctx.Value}, nil // 1250, where the cell shows $1,250.00
	})
```

## Exclude / Include
`Exclude` hides the column on the server: it isn't rendered, sorted, searched or sent to the browser at all. `ExcludeFn` decides per request, which makes it a good fit for permissions.

::: code-group
<<< @/sandbox/columns/index.go#exclude{go} [static]
<<< @/sandbox/columns/index.go#exclude-fn{go} [callback]
:::

`Include` and `IncludeFn` are the inverse: `Include` brings back a column a shared definition excluded, and `IncludeFn` shows the column only when your callback returns `true`.

<<< @/sandbox/columns/index.go#include-fn{go}

## Cell Attributes
The `CellAttributes` method allows you to provide a list of attributes on each cell's `<td>` tag. This means you can change how cells look, behave, etc., using any [attribute](../../advanced/attributes.md). `CellAttributesFn` lets you decide per cell:

<<< @/sandbox/columns/index.go#cell-attributes{go}

## Component Attributes
`ComponentAttributes` targets the column's component inside the cell instead: the text's `<span>`, the badge, the icon's `<svg>`, the `<img>`, or the custom column's wrapper.
A `class` you give is added to the component's own classes rather than replacing them.

<<< @/sandbox/columns/index.go#component-attributes{go}

<IridiumDemo id="columns-attributes" />

Both have callback versions: `CellAttributesFn` and `ComponentAttributesFn`.

:::info Which columns have what
Every column has the methods above, with a few exceptions: `ClickToCopy` and `MaxTextWidth` aren't available on [custom columns](./custom.md), and `Numeric` is only on [text columns](./text.md#numeric).
:::

## Relationship
A column named with a dot (`Customer.Name`) shows a field of a related record, and the [GORM driver](../../drivers/data/gorm.md#relationships) loads that relationship (`Customer`) with the rows. A longer name loads each relationship it passes through: `Customer.Company.Name` loads each customer's `Company` too.
A dot also reaches into a struct embedded in your model (`Address.City`), which is part of the row and needs no loading.

A column that reads a relationship some other way, like a [custom column](./custom.md) building its cell from the whole `Customer`, names it with `Relationship("Customer")` so it's loaded too.

## Select Column
`SelectColumn` renders a [select](../../forms/components/fields/select.md) in each cell, so your users can change a value right from the table. When they pick an option, Iridium validates it with the same rules as a form select, checks they're allowed to edit the row, and hands the value to your `UpdateUsing` callback to save it.

<<< @/sandbox/columns/index.go#select{go}

<IridiumDemo id="columns-select" :min-height="300" />

Try changing a status: it's saved through the table's driver, so it's still there after you page away and back.

`Pair` comes from your [generated aliases](../../getting-started/code_gen.md#pair), as shorthand for `collections.Pair[string, string]` (from `github.com/goiridium/iridium/core/collections`). Without the aliases, you'd write `[]collections.Pair[string, string]{...}`.

A few things to know:
* `UpdateUsing` is required: without it the selects render disabled. It receives the chosen value and a context holding the row's `Model`, your `Driver`, and the request.
* `AuthorizeUsing` decides whether a row's select is editable, and whether its update is accepted. Set it: by default every row's select is disabled, unless your app registers an `update` gate or policy for the model.
* Options, `Placeholder`, `Nullable`, `Disabled`, `ReadOnly` and the [validation rules](../../forms/validation.md) work like they do on a form select. Use `SelectSearchable` to search inside the dropdown (`Searchable` is still the table-wide search), and `FieldHidden` to hide the select but keep the column.
* `MutateStateBeforeValidation` and `AfterStateUpdated` run on the value just like in a form.
* The select shows no label of its own. Screen readers name it by the column's header, so give the column a [label](#label) that says what it holds.
* If a callback returns an error, your user gets an error toast, the select goes back to the stored value, and the error goes to your log and [error reporter](../../getting-started/global_config.md#error-reporter).

If you already have the select in a form, hand it over with `Field` instead of configuring it twice. The column takes a copy, so the two don't affect each other:

<<< @/sandbox/columns/index.go#select-field{go}
