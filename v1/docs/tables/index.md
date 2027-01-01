# Tables
Tables display a collection of records on a page.

Our tables support a variety of functions, including but not limited to:
* Live Updates
* Bulk Actions
* Row Actions
* Infinite Scrolling
* Custom Filters
* Resizable, hideable, and reorderable columns
* Searching & Sorting
* Runtime swappable data sources
* Keyboard support

Here's a table with most of the above switched on:

<<< @/sandbox/tables/index.go#overview{go}

<IridiumDemo id="tables-overview" :min-height="560" />

## Creating a new table
After using [type generation](../getting-started/code_gen.md) to generate your `_iridium.go` file, you can create a table like so:

<<< @/sandbox/tables/index.go#create{go}

`Table()` is functionally equivalent to `table.New[T](nil)` where `T` is the underlying struct of your table (and `Table(d)` to `table.New[T](d)`).

:::warning One table per page
Build each table from a function like the one above, rather than sharing one definition between pages. A table's actions register their routes
with the page they're on, so two pages sharing a definition would both post to the last page's routes.
:::

Your model needs an exported `ID` (or `Id`) field, e.g. from embedding `gorm.Model`. Rows are referenced by it for selection, bulk actions, and row links, so Iridium panics on start up if it's missing.

## Drivers
Your table requires a [driver](../drivers/data/index.md) in order to populate itself with data, handle filters and sorting, bulk actions, etc.

<<< @/sandbox/tables/index.go#driver{go}

Drivers can also be resolved at runtime with `DriverFn`, which opens up swapping between data sources during the request lifecycle:

<<< @/sandbox/tables/index.go#driver-fn{go}

See [Data Source](./data_source.md) for more on `DriverFn` and scoping what your users can see.

## Title
Give your table a heading with `Title`, plus an optional `TitleDescription` and `TitleIcon`. Without a title (or a title [view hook](#view-hooks)), no title bar is rendered.

<<< @/sandbox/tables/index.go#title{go}

<IridiumDemo id="tables-title" :min-height="480" />

Each has a callback alias: `TitleFn`, `TitleDescriptionFn` and `TitleIconFn`.

## Columns
You can attach a list of [columns](./columns/index.md) to your table using the `Columns()` method:

<<< @/sandbox/tables/index.go#columns{go}

<IridiumDemo id="tables-columns" :min-height="460" />

The name of each column should match the name of a field on your model. Calling `Columns()` again adds to (or replaces by name) the columns you already have.

## Searching
Mark one or more columns as [searchable](./columns/index.md#searchable) and a search bar appears above your table. A search matches a row when any searchable column contains it.

<<< @/sandbox/tables/index.go#search{go}

<IridiumDemo id="tables-search" :min-height="460" />

`SearchDebounce`, a `time.Duration`, sets how long the search waits after the last keystroke before asking the server (your app's input debounce by default). `SearchDebounceFn` is its callback alias.

:::tip
You don't have to click the search bar: typing anywhere on a page with one table starts searching.
:::

## Sorting
Mark columns as [sortable](./columns/index.md#sortable) and your users can click their headers to sort. By default, sorting several columns at once is allowed, and the active sorts are shown as chips above the table (where they can be cleared).

<<< @/sandbox/tables/index.go#sorting{go}

<IridiumDemo id="tables-sorting" :min-height="460" />

Turn either off with `MultiSort(false)` and `ActiveSortingLabels(false)` (or their `MultiSortFn` / `ActiveSortingLabelsFn` callbacks):

<<< @/sandbox/tables/index.go#single-sort{go}

<IridiumDemo id="tables-single-sort" :min-height="460" />

### Default Sort
`DefaultSort` picks the rows' order before the user sorts by a column. It takes a model field (which doesn't have to be a column) and a direction, `driver.Ascending` or `driver.Descending`:

<<< @/sandbox/tables/index.go#default-sort{go}

<IridiumDemo id="tables-default-sort" :min-height="460" />

Call it again to add a tie-breaker. Once the user sorts by a column, their sort replaces the default ones.

## Hideable, resizable, and reorderable columns
Your users can rearrange your table to their liking:
* `Toggleable()` on a column lets users hide and show it from the columns menu.
* `HiddenByDefault()` does the same, but starts the column hidden.
* `Resizable()` on a column lets users drag its right edge to change its width.
* `Reorderable()` on the table lets users drag column headers left and right. It's off by default (`ReorderableFn` for a callback).

<<< @/sandbox/tables/index.go#column-layout{go}

<IridiumDemo id="tables-column-layout" :min-height="460" />

Hidden columns are hidden server side: they're neither rendered nor fetched. The choices are kept in the URL, so they survive a reload (and see [Persist](#persist) to keep them for longer).

## Filters
You can attach a list of [filters](./filters/index.md) to your table using the `Filters()` method:

<<< @/sandbox/tables/index.go#filters{go}

### Active Filters Position
The active filters (and search, and sort chips) are listed above your table. You can move them with `ActiveFilterPosition`.

There are three supported positions:
1. Header
2. Footer
3. Hidden

<<< @/sandbox/tables/index.go#active-filter-position{go}

## Header Actions
You can attach [header actions](./actions/header_actions.md), buttons in your table's header bar that act on the table as a whole, using the `HeaderActions()` method:

<<< @/sandbox/tables/index.go#header-actions{go}

## Row Actions
You can attach a list of [row actions](./actions/row_actions.md), rendered inline in each row, using the `RowActions()` method:

<<< @/sandbox/tables/index.go#row-actions{go}

To group your row actions behind a single menu button instead, see [grouped row actions](./actions/grouped_row_actions.md):

<<< @/sandbox/tables/index.go#grouped-actions{go}

## Bulk Actions
You can attach [bulk actions](./actions/bulk_actions.md) that operate over a selection of rows using the `BulkActions()` method:

<<< @/sandbox/tables/index.go#bulk-actions{go}

Rows become selectable (a checkbox appears) once your table has a bulk action. Your users can select the rows on screen, or [every row that matches](./actions/bulk_actions.md#selecting-every-row) the search and filters.

### Bulk Actions Position
You can change the position of your bulk actions using the `BulkActionPosition` method.

There are three supported positions:
1. Header
2. Footer
3. Hidden

<<< @/sandbox/tables/index.go#bulk-action-position{go}

## Pagination
Tables are paginated. `PerPage` sets the page sizes your users can pick from, and the first one is the default (`PerPage(10, 25, 50)` unless you say otherwise). To pass a slice, write `PerPage(sizes...)`:

<<< @/sandbox/tables/index.go#per-page{go}

<IridiumDemo id="tables-per-page" :min-height="340" />

These are the only sizes your table shows: a link or a saved state asking for another (`?per_page=7`) gets the default. A page holds at most 500 rows, and a larger `PerPage` size is capped at that.

`PaginationStyle` picks how the page buttons look:
* `config.PaginationStyleFull` shows numbered pages - default
* `config.PaginationStyleSimple` shows only previous and next
* `config.PaginationStyleNone` hides the page buttons

<<< @/sandbox/tables/index.go#pagination-style{go}

<IridiumDemo id="tables-pagination-simple" :min-height="300" />

Both have callback aliases: `PerPageFn` and `PaginationStyleFn`.

### Keyboard
A table answers these keys while focus is inside it, or anywhere on a page that holds only one table. It leaves them alone while your user is typing in a text input or select, while a modal is open, and when an action's keyboard shortcut on the page uses the same key.

| Key | Paginated table | Infinite table |
| --- | --- | --- |
| Left arrow, Page Up | Previous page | Page Up scrolls up by the visible rows |
| Right arrow, Page Down | Next page | Page Down scrolls down by the visible rows |
| Home | First page | Goes to the first row |
| End | Last page | Goes to the last row |

## Infinite Scrolling
You can enable infinitely scrolling tables by applying the `InfiniteScroll` method:

<<< @/sandbox/tables/index.go#infinite{go}

<IridiumDemo id="tables-infinite" :min-height="560" />

*The scrollbar stands for every row: drag it anywhere, and the rows there load once you stop.*

Infinite scroll loads around 30 rows (whole pages) to start, then pages of the first of your [PerPage](#pagination) sizes as you scroll.
The scrollbar covers every row of the result, not only the rows loaded so far, so it keeps its length while you scroll. A drag of it, a click
in its track, Home and End go straight to their place, and the rows there load in one request once the scrolling pauses, with placeholder
lines until they arrive. The row you're looking at stays where it is while rows load above it or are dropped.

`InfiniteScrollingBottomBar()` shows the record count below the table. `InfiniteScrollFn` and `InfiniteScrollingBottomBarFn` are their callback aliases, and
`InfiniteRowAttributes` adds [attributes](../advanced/attributes.md) to the two elements that stand in for the rows not loaded, which send the requests for rows
(an `hx-include` of a form beside the table, say).

### Notes
* There are no pagination options while infinitely scrolling.
* The browser keeps a window of up to 10 pages, or 500 rows when pages are large. Scroll far enough and earlier pages are dropped, then fetched again when you scroll back.
* Printing the page prints the rows in that window, not every row. Give a table people print pages instead.
* The scrollbar's length comes from the total your driver reports. A driver whose total only says whether there are more rows gets a scrollbar that grows as rows load.
* [Polling](#polling) and [live](./live.md) refreshes re-fetch the pages currently loaded, and keep the row you're looking at where it is.
* Infinite scroll uses offset pagination, and rows that load have to join the ones already there. When rows were added or removed above them in the meantime, the table loads all of its rows again,
  so none is skipped or shown twice. Rows added or removed above the loaded pages move the rows a live refresh brings by as many.
* There's no cursor pagination yet, and your users can scroll past a record that moves from below them to above. If every record must be seen exactly once while the data changes (an export, say), page through it yourself.
* Infinite scroll pages are not preserved when leaving or re-visiting your page. <Tooltip text="Why?" tip="Restoring them would mean caching the loaded rows. It may come in a later release."/>

## Polling
You can enable table polling with the `Poll` method:

<<< @/sandbox/tables/index.go#poll{go}

Returning a 0 as the poll value in `PollInterval` or `PollIntervalFn` (or `false` from `PollFn`) will prevent your table from polling.

Here sales come in every couple of seconds, and the table picks them up by polling every second:

<<< @/sandbox/tables/index.go#poll-ms{go}

<IridiumDemo id="tables-polling" :min-height="460" />

:::tip
Polling asks the server for your table every few seconds whether anything changed or not. To refresh only when something did, see [live tables](./live.md).

Neither keeps a user who has left [signed in](../authentication/logins/user_auth.md#keeping-active-users-signed-in).
:::

## Empty State
When there are no rows to show (an empty table, or a search or filter that matched nothing), the table says so ("No records found", translated into your user's language). Change the message with `EmptyMessage` (or `EmptyMessageFn`):

<<< @/sandbox/tables/index.go#empty{go}

<IridiumDemo id="tables-empty" :min-height="260" />

## Row Clicks
By default, clicking table rows does nothing. A table can have one single-click behaviour, plus an independent double-click.

### ClickURL
The `ClickURL` method allows you to define what URL to visit when a user clicks one of your record rows:

::: code-group
<<< @/sandbox/tables/index.go#click-url{go} [static]
<<< @/sandbox/tables/index.go#click-url-fn{go} [callback]
:::

Providing `ClickURL` with an empty string will prevent redirects on click. So will a URL Iridium won't put in a link, like a `javascript:` one: only `http`, `https`, `mailto`, `tel`, `ftp` and `ftps` URLs (and relative ones) make a row clickable.

### ClickRecordPage
`ClickRecordPage` sends a click to one of your panel's record pages, filling in the row's ID for you:

<<< @/sandbox/tables/index.go#click-record-page{go}

A record without an ID has no page to open, so its row isn't clickable.

### Click
`Click` runs a server side callback instead. It gets the same context as a [row action](./actions/row_actions.md), so you can redirect, refresh the table, send a notification, etc.

<<< @/sandbox/tables/index.go#click{go}

<IridiumDemo id="tables-click" :min-height="460" />

`ClickModalForm` opens a modal with a form on click instead (styled with `ClickModalTitle`, `ClickModalDescription`, `ClickModalSubmitLabel`, and `ClickModalSize` or its `ClickModalSM` ... `ClickModalFull` shorthands).

`ClickHiddenFn` turns the click off on the rows where it returns `true`. Those rows aren't clickable, and the server refuses a click on them:

<<< @/sandbox/tables/index.go#click-hidden-fn{go}

It works with `Click` and `ClickModalForm` only: `ClickURL`, `ClickRecordPage` and `ClickToSelect` ignore it. To switch `ClickToSelect` per request, use `ClickToSelectFn`.

### ClickToSelect & DoubleClick
`ClickToSelect` makes a click select the row. `DoubleClick` (or `DoubleClickModalForm`, with matching `DoubleClickModal*` styling methods) adds a double-click, which can be combined with any of the above (`DoubleClickHiddenFn` turns it off per row, like `ClickHiddenFn`):

<<< @/sandbox/tables/index.go#click-to-select{go}

:::warning
Only one of `ClickURL`, `ClickURLFn`, `ClickRecordPage`, `Click`, `ClickModalForm` and `ClickToSelect` can be used on a table. Iridium panics on start up if you combine them.
:::

`DragSelectRows()` lets users select rows by clicking and dragging across them (without holding shift).

## Keyboard Support
Tables can be driven from the keyboard. With a single table on the page (or focus inside one):
* Type to search, and `Backspace` to delete from the search.
* `↓` from the search bar (or `↑` / `↓` anywhere) moves through the rows, and `Esc` lets go of the row.
* `Space` selects the active row (when rows are selectable).
* `Enter` runs the active row's [`DoubleClick`](#clicktoselect-doubleclick) operation if the table has one; otherwise, without `ClickToSelect`, it clicks the row (see [row clicks](#row-clicks)).
* `←` / `→` flip between pages (see [Keyboard](#keyboard) for the other paging keys).

Try it on the [Click](#click) example above.

## Density
`Compact()` tightens the table's padding so more rows fit on screen, and `Mini()` tightens it further. Both are shorthands for `Density` (or `DensityFn`).

<<< @/sandbox/tables/index.go#density{go}

<IridiumDemo id="tables-density" :min-height="420" />

## Row Styling
`RowBackgroundColor` / `RowBackgroundColorFn` colours a row's background, and for an opaque hex colour picks a readable (black or white) text colour for you, which the row's link buttons and outline badges use too:

<<< @/sandbox/tables/index.go#row-color{go}

<IridiumDemo id="tables-row-color" :min-height="460" />

Write an opaque colour in hex. The text colour is worked out from a hex colour only: with any other, such as `navy` or `rgb(253 230 138)`, the row keeps your theme's text colour, which may not be readable on it in light or in dark mode. That is what you want of a translucent tint (`#2563eb20`, `color-mix(...)`), as your theme's background shows through it.

For anything else, `Attributes` adds [attributes](../advanced/attributes.md) to the table itself, and `RowAttributes` / `RowAttributesFn` to each row:

<<< @/sandbox/tables/index.go#attributes{go}

The table is an Alpine component of Iridium's, so an `x-data` in its `Attributes` is dropped (and stops your app in development): put yours on an element inside or around it, such as a [view hook](#view-hooks).

## View Hooks
View hooks drop your own [templ](https://templ.guide) components into set places around your table: its title bar, toolbar, header actions, content and footer.

<<< @/sandbox/tables/index.go#view-hooks{go}

<IridiumDemo id="tables-view-hooks" :min-height="460" />

The positions are `HookBeforeTable`, `HookAfterTable`, `HookTitleLeft`, `HookTitleCentre`, `HookTitleRight`, `HookToolbarStart`, `HookToolbarEnd`, `HookHeaderActionsBefore`,
`HookHeaderActionsAfter`, `HookBeforeContent`, `HookAfterContent`, `HookFooterStart`, `HookFooterCentre` and `HookFooterEnd` (from `github.com/goiridium/iridium/core/table`).
Add as many hooks to one position as you like.

## Element ids
The ids of a table's controls hold the table's own [ID](./live.md#getting-started), so two tables on a page never share one. Here they are for a table with `ID("employees")`, for your scripts and browser tests:

| Control | Its id |
| --- | --- |
| The search box | `employees-search` |
| A filter named `Region` | `filter-employees-Region` |
| The page size select | `pagination-employees` |

`[data-table-search]` finds a table's search box without the id, and `.ir-table-footer [role=combobox]` its page size select.

## Persist
A table keeps its state (search, filters, sorts, page, hidden and reordered columns) in the URL. `Persist` also saves it in your user's browser (local storage), and restores it when they come back:

<<< @/sandbox/tables/index.go#persist{go}

Give a persisted table a fixed [ID](./live.md#getting-started). Without one, the table gets a random id each time your app starts, and the saved state is lost. `PersistFn` decides per request.

The state kept is the last one your user saw, wherever it came from. A link that carries a state, such as one a colleague sent of their filtered table, replaces the state they had: a later plain visit shows the link's filters again. That goes for the browser and for your own store alike.

Signing in or out clears every table state saved in that browser, so the next person to sign in doesn't see the last user's searches.

Your table may have changed since the state was saved, or the link was made. What no longer fits is ignored:
* a filter, or a sort on a column, that your table no longer has (say after you renamed it),
* a sort on a column that's no longer [sortable](./columns/index.md#sortable),
* a value a select or tab filter no longer offers,
* a value for a filter that's now [disabled](./filters/index.md#disabled), which keeps the value you give it.

Only the columns your user showed or hid themselves stay that way. The others follow your table, so a column you add with `HiddenByDefault` starts out hidden for them too.

### Load Table State Using / Save Table State Using
To keep table state on your server instead (e.g. to follow a user between devices), provide `LoadTableStateUsing` and `SaveTableStateUsing` alongside `Persist`:

<<< @/sandbox/tables/index.go#persist-server{go}

The stored state is shown when your user opens the table without a link that says what to show, and saved whenever they change it, or open a link to another one. Nothing is stored in the browser then. An error from either is logged and never stops the table from rendering.

* `LoadTableStateUsing` runs when your user opens the table, and with each request the table sends as they search, filter, sort, page or scroll, so that only a state that changed is saved. Keep it quick.
* A refresh by [polling](#polling) or by a [live](./live.md) update runs neither.
* Store `HiddenColumnsSet` along with `HiddenColumns` if you don't store the whole state. It's `false` while a user's columns are your table's defaults, and an empty `HiddenColumns` with it set to `true` means they show every column.

## On Table Request
`OnTableRequest` lets you change what a table shows (its search, filters, sorts, page...) before anything is fetched. See [Data Source](./data_source.md#on-table-request).
