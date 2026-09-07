# Table Widgets
<<<<<<< Updated upstream
=======
A table widget places an existing table definition inside a page's widget area.

```go
import tableWidget "github.com/goiridium/iridium/core/widget/table"

func NewRecentUsersWidget() *tableWidget.TableWidgetResolvable[User] {
    definition := table.NewTable[User]().
        Columns(
            columns.NewTextColumn[User]("name").Label("Name"),
            columns.NewTextColumn[User]("email").Label("Email"),
        )

    return tableWidget.NewResolvableTableWidget("recent-users", definition).
        SpanFull()
}
```

Pass the widget to `HeaderWidgets` or `FooterWidgets`. The page registers the table's data and action routes, and keeps the widget slug synchronized with the underlying table routes.

Table widgets support `Span`, `SpanFixed`, and `SpanFull`. All normal table definition APIs still apply, including columns, filters, row actions, bulk actions, pagination, and drivers. See [Tables](../tables/index.md) for the complete table API.
>>>>>>> Stashed changes
