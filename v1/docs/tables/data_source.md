# Data Source
Tables read (and, through their actions, write) their rows through a [driver](../drivers/data/index.md). Iridium ships with two:

* [GORM Driver](../drivers/data/gorm.md)
* [Slice Driver](../drivers/data/slice.md) (a slice in memory)

For any other data source, you can write your own [custom driver](../drivers/data/custom.md). The same drivers power your [forms](../forms/index.md#driver).

## Selecting a driver
Hand your table a driver when you create it, or later with `Driver`:

<<< @/sandbox/tables/index.go#driver{go}

With GORM, that looks like:

```go
import "github.com/goiridium/iridium/core/driver/gormdriver"

// once at startup, where db is your *gorm.DB: gormdriver.SetGlobalDB(db)
Table(gormdriver.New[models.User]())
```

The driver does the searching, filtering, sorting and paging your users ask for, so your table only ever fetches the rows it shows.

## DriverFn
`DriverFn` picks the driver per request instead. Its context carries the request (and so the signed-in user), plus the table's `TableRequest`: the search, filters, sorts and page being asked for.

Here, the Office tab decides which list of employees the table shows:

<<< @/sandbox/tables/data_source.go#driver-fn{go}

<<< @/sandbox/tables/data_source.go#offices{go}

<IridiumDemo id="data-source-driver-fn" :min-height="420" />

`DriverFn` runs after your filters' [default values](./filters/index.md#default-value) and [OnTableRequest](#on-table-request) are applied, so on a
first visit it sees a filter's default as if your user had picked it. Otherwise the filter values you read in `DriverFn` are raw: they're whatever the
request sent, and haven't been checked against your filter's options yet.

Returning an error when the page first renders shows a generic error message in place of the table, and the rest of the page still renders.
When a later request fails (a search or a page change, say), your user gets an error notification instead. It shows your error's text only in development (`AppEnv` set to `config.EnvDevelopment`): otherwise the message is generic.

:::info
Your [row](./actions/row_actions.md), [bulk](./actions/bulk_actions.md) and [header](./actions/header_actions.md) actions read and write through the same driver. It's resolved when the action runs, so it doesn't matter
whether you call `Driver` / `DriverFn` before or after adding your actions.
:::

## Scoping rows
Filters narrow what a user sees, but they are **not** access control: a request can leave any filter out, or send it values your user was never offered. To limit which rows a user can see at all, scope the driver
itself, e.g. with the driver's global query, built per user in `DriverFn`:

::: code-group
<<< @/sandbox/tables/data_source.go#scoped{go} [array]

```go [GORM]
Table().
    DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Employee], error) {
        user, ok := ctx.User()
        if !ok {
            return nil, errors.New("not signed in")
        }
        // Managers only ever see their own reports
        return gormdriver.New[Employee]().
            WithGlobalQuery(func(query *gorm.DB) *gorm.DB {
                return query.Where("manager_id = ?", user.GetID())
            }), nil
    })
```
:::

A global query applies to everything the driver does, so actions can't reach rows outside of it either. To keep the table's listing on one value of a filter instead,
lock the filter to its default with [Disabled](./filters/index.md#disabled). That only locks the listing: actions still read the filters the browser sent.

## On Table Request
`OnTableRequest` changes the table's request (its search, filters, sorts, page, hidden columns...) before your filters, columns, actions and driver see it.

Here the table sorts by sales until the user picks a sort of their own:

<<< @/sandbox/tables/data_source.go#on-table-request{go}

<IridiumDemo id="data-source-on-table-request" :min-height="460" />

It runs after [disabled filters](./filters/index.md#disabled) are set to their defaults, so a value you give one of them here is kept.
