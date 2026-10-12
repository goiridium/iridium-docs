# Table Widgets
A table widget puts a [table](../tables/index.md) on a page next to your other content: the latest orders on a dashboard, a list of related records under a form.

## Creating a table widget
Build one with the generated `TableWidget(slug, table)` alias, passing it any table definition: <Tooltip tip="A <a href='../getting-started/code_gen'>code gen</a> alias for <code>widgetTable.NewTableWidgetResolvable(slug, table)</code>, from <code>github.com/goiridium/iridium/core/widget/table</code>."/>

<<< @/sandbox/widgets/table.go#basic{go}

<IridiumDemo id="widgets-table" :min-height="460" />

Then add it to a page with `HeaderWidgets` or `FooterWidgets` (see [widgets](index.md#adding-widgets-to-a-page)).

It's a full table: everything in the [tables](../tables/index.md) section works, columns, search, filters, sorting, pagination, row, bulk & header actions, drivers. The page registers the table's routes (its data and its actions) under its own, at `<page>/<slug>/...`, so the slug must be unique on the page.

`Label` adds a heading above the table. Leave it out if the table has a `Title` of its own, as above.

## Actions
Row actions work as on a table page. A row action changing your data can call `ctx.RefreshTable()` to re-render the table, or `ctx.Reload()` to re-render the whole page, so the page's other widgets follow:

<<< @/sandbox/widgets/table.go#actions{go}

<IridiumDemo id="widgets-charts-dynamic" :min-height="720" />

*Toggle a book's stock: the [chart](charts.md) above the table follows.*

:::tip
A form field marked [`Broadcast`](../forms/components/fields/index.md#broadcast) can filter a table widget on the same page as the user edits the form.
:::

## A table per page
A table widget belongs to one page, as its routes are nested under that page. To show the same table on two pages, build it twice, from a function returning the table definition for example.

If the widget's model has no table page or [resource](../resources/index.md) of its own, its views are registered by the generated aliases file (`batch.RegisterUserType` in its `init`). Without the aliases, call `batch.RegisterUserType[YourModel]()` (from `github.com/goiridium/iridium/bootstrap/batch`) at startup: the error you get otherwise says so.
