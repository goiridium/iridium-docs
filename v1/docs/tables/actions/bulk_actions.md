# Bulk Actions
Bulk actions allow you to define methods that operate over a selection of records.

You can define a bulk action as so:
```go
Table(getDriver()).
    BulkActions(
        BulkAction("Delete"),
    )
```

## Callback
You can define the action to be performed by attaching a callback method to your BulkAction.

```go
BulkAction("Delete").
    Callback(func(ctx *ctxTable.TableBulkAction[T]) {
        for _, m := range ctx.Models {
            deleteModel(m)
        }
    })

```

A bulk actions callback will provide a list of models within it, it sourced from those model's ID's and your supplied driver,
so you can easily access 