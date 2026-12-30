# Table Widgets
A table widget puts a [table](../tables/index.md) on a page next to your other content: the latest orders on a dashboard, a list of related records under a form.

## Creating a table widget
Build one with the generated `TableWidget(slug, table)` alias, passing it any table definition: <Tooltip tip="A <a href='../getting-started/code_gen'>code gen</a> alias for <code>tablewidget.New(slug, table)</code>, from <code>github.com/goiridium/iridium/core/widget/tablewidget</code>."/>

<<< @/sandbox/widgets/table.go#basic{go}

<IridiumDemo id="widgets-table" :min-height="460" />

Then add it to a page with `HeaderWidgets` or `FooterWidgets` (see [widgets](index.md#adding-widgets-to-a-page)).

It's a full table: everything in the [tables](../tables/index.md) section works, columns, search, filters, sorting, pagination, row, bulk & header actions, drivers. The page registers the table's routes (its data and its actions) under its own, at `<page>/<slug>/...`, so the slug must be unique on the page.

`Label` adds a heading above the table. Leave it out if the table has a `Title` of its own, as above.

## Actions
Row actions work as on a table page. A row action changing your data can call `ctx.RefreshTable()` to re-render the table, [`ctx.RefreshWidget("in-stock")`](index.md#refreshing-a-widget) for another widget on the page, or `ctx.Reload()` to re-render the whole page, so all of its widgets follow:

<<< @/sandbox/widgets/table.go#actions{go}

<IridiumDemo id="widgets-charts-dynamic" :min-height="720" />

*Toggle a book's stock: the [chart](charts.md) above the table follows.*

:::tip
A form field marked [`Broadcast`](../forms/components/fields/index.md#broadcast) can filter a table widget on the same page as the user edits the form.
:::

## On a record's page
A table widget can show what belongs to a record, on that record's page: an order's lines at `/orders/{id}/edit`, say. Pick the rows in the table's [DriverFn](../drivers/data/index.md#picking-a-driver-per-request), where `id` is the page's record:

```go
TableWidget("lines", Table().
	DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[models.OrderLine], error) {
		orderID, err := ctx.IntParam("id", 1, math.MaxInt)
		if err != nil {
			return nil, err
		}
		return gormdriver.New[models.OrderLine](db).
			WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
				return q.Where("order_id = ?", orderID)
			}), nil
	}).
	Columns(TextColumn("Name")))
```

In a row's own callbacks (its actions, the form one opens, an inline edit), `ctx.Param("id")` is the row's ID. To read the order there too, name the page's record: with `RecordParam("order")`, `ctx.Param("order")` is the order everywhere.

## A table per page
A table widget belongs to one page, as its routes are nested under that page. To show the same table on two pages, build it twice, from a function returning the table definition for example.
