# Table Filters
Table filters let your users narrow down the records in your table.

Iridium supports 5 types of filters:
1. [Text](./text.md)
2. [Select](./select.md)
3. [Switch](./switch.md)
4. [Time](./time.md)
5. [Tabs](./tabs.md)

## Getting Started
Filters are added to your table with its `Filters` method:

<<< @/sandbox/filters/index.go#getting-started{go}

<IridiumDemo id="filters-getting-started" :min-height="360" />

Click the filter button to open the filter popover. Every filter you set shows up as a chip in the *Active filters* bar,
where you can remove it again, or clear them all at once.

## How a filter matches
When a user sets a filter, its name and the value(s) they picked are handed to your table's [driver](../../drivers/data/index.md)
as a `driver.Filter`.

Out of the box, both built-in drivers match the **field of the same name**, exactly, compared in the field's type:
- text must be equal (`"Ada"` doesn't match `"Ada Lovelace"`). The slice driver's match is case-sensitive; with GORM, your database compares the text, so its collation decides (MySQL's default ignores case)
- numbers are compared by value, booleans in their `strconv.ParseBool` forms (the `"true"` a switch filter sends)
- a filter with several values (a multi-select, multiple tabs) matches a record holding any one of them

That's why `SelectFilter("Status")` and `SwitchFilter("Active")` above needed no extra code.

The default match refuses a filter whose name isn't a field of your model (or, with GORM, is a field through a relation), and a filter on a time field
(a [time filter](./time.md) sends the picker's text, which can't be compared to a `time.Time`). A table given its driver with `Driver` (rather than
`DriverFn`) checks each of its filters when your app starts: one its driver can't apply stops the app in development, and is logged in production.
Otherwise the table's request fails once the filter is used, and your user sees an error (in development, the error notification says why; see [DriverFn](../data_source.md#driverfn)).

### Custom queries
For anything else (a partial or case-insensitive match, a date range, a filter that doesn't map to one field), register
a query for the filter's name on your driver with `WithFilter`. It replaces the default match for that name.

For the [slice driver](../../drivers/data/slice.md), your callback is handed each record and returns whether to keep it
(`getDriver()` in these examples returns `slicedriver.New(&rows, &rowsMu)`):

<<< @/sandbox/filters/index.go#custom-query{go}

<IridiumDemo id="filters-custom-query" :min-height="300" />

:::info Filter Names
With a custom query, the name of your filter can be anything. It does not need to match a field.
:::

`driver.Filter` gives you the filter's `Name` and its `Values`. `Get()` returns the first value, `GetAll()` all of them.

For the [GORM driver](../../drivers/data/gorm.md), your callback is handed the query to extend:

```go
tickets := gormdriver.New[Ticket](db).
    WithFilter("Name", func(query *gorm.DB, f driver.Filter) *gorm.DB {
        return query.Where("LOWER(name) LIKE LOWER(?)", "%"+f.Get()+"%")
    })
```

A query only runs when its filter has a value: a filter the user hasn't set (or has cleared) is skipped.

### Advanced - Custom
Please see our [custom driver](../../drivers/data/custom.md) section for writing a driver of your own.

## Position
Filters can be placed in 3 locations on your table. They can also appear in several places at the same time.

1. Above your table: `AboveTable()`
2. Pinned in your table's header, next to the filter button and search bar: `Pinned()`
3. Inside your table's filter popover: `InFilterModal()`

A filter you don't give a position goes in the filter popover.

Filters above the table sit in equal columns, as many as fit beside each other, whatever they hold. [Tabs](./tabs.md) get a row of their own.

<<< @/sandbox/filters/index.go#positions{go}

<IridiumDemo id="filters-positions" :min-height="360" />

The filter button shows how many of the popover's filters are set, and the popover's *Reset* button clears just those.

## Active Filters
Every filter that has a value shows up as a chip in the *Active filters* bar, labelled with the filter's [label](#label) and the picked value
(for select and tab filters, the option's label; for a switch, your user's word for *true*). Clicking a chip removes that filter, and *Clear all* removes them all along with the search.

You can move the bar to the table's footer, or hide it, with the table's [ActiveFilterPosition](../index.md#active-filters-position) method.

### Hide From Active Filters
`HideFromActiveFilters` keeps a filter out of the bar and out of *Clear all*: its value stays put until the user changes the filter itself.
Handy for a filter with a control of its own, such as [tabs](./tabs.md).

<<< @/sandbox/filters/index.go#hide-from-active{go}

<IridiumDemo id="filters-hide-from-active" :min-height="360" />

## Label
The `Label` method sets the label shown with your filter. By default, it's the filter's name in words: `CountryCode` reads *Country code*.

Use `Description` to show a short line of help next to the label, and `Tooltip` for an info icon with a tooltip.

<<< @/sandbox/filters/index.go#label{go}

<IridiumDemo id="filters-label" :min-height="300" />

The chip in the *Active filters* bar shows the label too.

## Inline
The `Inline` method places your [Label](#label) inline with the filter itself:

<<< @/sandbox/filters/index.go#inline{go}

<IridiumDemo id="filters-inline" :min-height="300" />

## Disabled
The `Disabled` method shows the filter, but keeps your users from changing it.

The table ignores any value a request (or a link, or a stored table state) gives a disabled filter and applies its
[default value](#default-value) instead, or no value at all. So a disabled filter with a default keeps your users to one scope:

<<< @/sandbox/filters/index.go#disabled{go}

<IridiumDemo id="filters-disabled" :min-height="300" />

## Hidden
The `Hidden` method hides the filter's control.

A hidden filter still takes the value a request gives it: a link into the table (`?filter[Status]=active`), or a form field
elsewhere on the page that broadcasts its value.

<<< @/sandbox/filters/index.go#hidden{go}

:::warning Filters are not access control
A select or tab filter ignores a value it doesn't offer (a disabled option included), as if it weren't set. But a request can always leave
out a filter that isn't disabled, and a filter without options takes any value. If your users may only see some records, scope them in the driver (`DriverFn`, or the driver's `WithGlobalQuery`), not with a hidden filter.

A disabled filter only locks the table's own listing to its default. Table actions and inline column edits read the filters as the browser sent them, so they don't keep a user to one scope either.
:::

## Attributes
The `Attributes` method allows you to supply some [attributes](../../advanced/attributes.md) to be rendered on your filter's input:

<<< @/sandbox/filters/index.go#attributes{go}

:::warning
Iridium wires each filter up with Alpine attributes of its own (`@input` on text filters, `@change` on select and switch filters).
Supplying one of those replaces Iridium's, and your filter stops updating the table.
:::

## Default Value
`DefaultValue` sets the value a filter starts with when the table is first shown, and `DefaultValueFn` works it out on each request
(today's date for a [time filter](./time.md), say, which stays current in a long-running server):

::: code-group
<<< @/sandbox/filters/index.go#default-value{go} [static]
<<< @/sandbox/filters/index.go#default-value-fn{go} [callback]
:::

<IridiumDemo id="filters-default-value" :min-height="300" />

The default only applies when the page's URL doesn't already set the filter. Once a user clears it, it stays cleared
until the page is loaded again.

## Default Value Arr
`DefaultValueArr` (or `DefaultValueArrFn`, per request) sets several default values, for filters that take several (a select filter with `Multiple()`):

<<< @/sandbox/filters/index.go#default-value-arr{go}

<IridiumDemo id="filters-default-value-arr" :min-height="360" />

## Callbacks
Most filter methods have an `Fn` twin (`LabelFn`, `DisabledFn`, `HiddenFn`, `OptionsFn`, ...) taking a callback that is run on each
request with a `*ctxdriver.Column`. That context carries the request's `context.Context` and the table's current state
(`ctx.TableRequest`). See the select filter's [OptionsFn](./select.md#options) for an example.

## Filters in the URL
The table keeps its filters in the page's URL, so a reload, a bookmark or a shared link shows the same records. Each table writes its
keys with its front-end ID as a prefix (`<feid>_filter[Status]=active`), so several tables on one page don't clash. Give your table a
fixed `ID` if you want those URLs to stay valid.

You can also link into a table with plain keys: `?filter[Status]=active`. A filter with several values takes a JSON array:
`?filter[Status]=["active","pending"]`. A key naming a filter your table doesn't have is ignored.

A request carries at most 20 filters. A filter keeps the first 100 of its values, and each value is cut to 255 bytes.

A filter the user clears gets its default back after a reload, or from a shared link: an empty filter isn't kept in the URL.

To remember a user's filters between visits, see the table's `Persist` method.
