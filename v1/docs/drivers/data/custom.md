# Custom Drivers
A custom driver is any type that implements our `driver.IDriver[T]` interface and bridges your tables and forms to a source of data.

You could, for example, create an Iridium resource that reads and writes to:
* An API
* A queue
* A file
* A key-value store

Or an optimized driver tailored to one data source.

Drivers are isolated parts of Iridium, so you don't need to understand much about how Iridium works internally to write one. There's nothing to register either: anything that implements the interface can be passed to `Table(...)`, `Form(...)`, `DriverFn`, etc.

## The interface
```go
import "github.com/goiridium/iridium/core/driver"

type IDriver[T core.Model] interface {
	Query(context.Context, Query) (*Page[T], error)
	FindByID(context.Context, string, ...string) (*T, error)
	Create(context.Context, ...*T) ([]*T, error)
	Update(context.Context, ...*T) ([]*T, error)
	Upsert(context.Context, ...*T) ([]*T, error)
	Delete(context.Context, ...*T) error
}
```

What Iridium expects of each method:
* `Query(ctx, q)` returns one page of records and the total number of records matching (the total drives the table's pagination).
* `FindByID(ctx, id, relations...)` returns one record, or an error wrapping `driver.ErrNotFound` when there's none: `fmt.Errorf("order %s: %w", id, driver.ErrNotFound)`. Any other error means that the lookup failed: the request answers with a 500, not a 404, and your [error reporter](../../getting-started/global_config.md#error-reporter) gets it. `relations` names the relationships the form shows, for drivers that load them separately; ignore it if yours doesn't. One reached through another goes by its path: for a field named `Customer.Company.Name`, you're given `"Customer"` and `"Customer.Company"`. Skip a name that isn't a relationship, since a field inside an embedded struct (`Address.City`) names `"Address"` too.
* `Create(ctx, models...)` saves new records and fills in their IDs.
* `Update(ctx, models...)` replaces existing records, matched by ID. A record that doesn't exist is an error wrapping `driver.ErrNotFound`.
* `Upsert(ctx, models...)` creates the records that don't exist and updates the rest.
* `Delete(ctx, models...)` deletes records by ID. Deleting with no models, or a model without an ID, should be an error (so a bug never deletes "everything"); deleting a record that's already gone needn't be.

Methods take several models at once because bulk actions save many in one call. Return copies of your stored records, so a caller changing one doesn't change your store.

## Writing a driver
Here's a complete driver that keeps records in a map, keyed by ID. Swap the map for whatever you store records in.

<<< @/sandbox/drivers/mapdriver.go#map-driver{go}

`FindByID` returns a copy of the stored record, or `driver.ErrNotFound`:

<<< @/sandbox/drivers/mapdriver.go#find{go}

`Create` gives each new record an ID with `core.SetID`, which writes your model's `ID` field (or calls its `SetID` method, see [IDs](index.md#ids)):

<<< @/sandbox/drivers/mapdriver.go#create{go}

`Update` and `Upsert`:

<<< @/sandbox/drivers/mapdriver.go#update{go}

`Delete`:

<<< @/sandbox/drivers/mapdriver.go#delete{go}

And `Query`. Filtering, searching, sorting and paging records in memory is exactly what the [slice driver](slice.md) does, so this driver hands it the records:

<<< @/sandbox/drivers/mapdriver.go#query{go}

That's it. Here it is behind a whole resource: a table, plus create and edit forms. Click a planet to edit it.

<<< @/sandbox/drivers/custom.go#resource{go}

<IridiumDemo id="p/custom-driver/planets" :min-height="620" />

## Answering a query yourself
Most drivers translate the `driver.Query` into a query for their source instead: SQL, an API's query parameters, a search engine's request. Here's what a table sends:

```go
type Query struct {
	Fields  []Field  // the columns shown: Name, plus Relationship for "Customer.Name"
	Filters []Filter // each filter the user set: its Name and the Values they picked
	Search  Search   // the search text (Value), and the searchable columns (Fields)
	Sorts   []Sort   // the columns to sort by (Field), each Ascending or Descending
	Offset  int      // the records to skip
	Limit   int      // the records to return, at least 1
}
```

And here's a small read-only driver that answers it by hand, for a fixed list of planets:

<<< @/sandbox/drivers/catalogue.go#catalogue{go}

<<< @/sandbox/drivers/catalogue.go#catalogue-query{go}

<<< @/sandbox/drivers/custom.go#catalogue-table{go}

<IridiumDemo id="custom-driver-catalogue" :min-height="560" />

A few things worth copying from it:
* **Skip filters without values.** A filter the user hasn't set can still arrive, with no values.
* **Refuse what you can't do.** An error for a filter you don't know beats silently showing every record. The table shows an error in its place (with your error's text in development).
* **Match exactly when you're asked to.** A form field marked [`Unique`](../../forms/validation.md#unique) looks for its value with a filter named after the field, whose `Exact` is `true`. If you answer that filter name in a way of your own, such as matching part of the text, compare the whole value instead when `Exact` is set.
* **Store the zeros a form shows.** If your database, or a library over it, fills in a default for a value it takes for missing, ask `driver.ZerosOf(ctx)` in `Create`, and in an `Update` that adds rows. It returns pointers to the fields whose `false` or `0` your user saw and saved. A driver that stores your records as they are has nothing to do.
* **Break ties.** Finish your ordering with something unique (the ID), or records that sort equal can jump between pages.
* **Clamp the window.** Treat a negative `Offset` as 0 and a `Limit` under 1 as 1, like the built-in drivers.
* **Use the window you're given.** Read `Offset` and `Limit` from the query rather than working them out from the table's page and page size: a live refresh asks for several pages at once, and [Select all](../../tables/actions/bulk_actions.md#selecting-every-row) for every matching row, up to 1001 by default. If yours returns fewer than there are, *Select all* asks for the rest. In a column or filter callback, `ctx.PaginationBounds()` gives the same offset and limit.

Your driver only has to understand the filters, searchable columns and sortable columns your tables actually use.

To catch a filter your driver can't apply before a user does, also implement `driver.IFilterChecker`:
```go
type IFilterChecker interface {
	CheckFilter(name string) error
}
```
A table given your driver with `Driver` (not `DriverFn`) calls `CheckFilter` for each of its filters when your app starts, and an error stops the app in development (it's logged in production).

`driver.IColumnChecker` does the same for forms. Its `CheckColumn(name string) error` returns an error for a field your driver doesn't store, and a form that marks that field `Unique` stops the app when it starts.

Both built-in drivers have `CheckFilter`, and the GORM driver has `CheckColumn` too.

## Testing your driver
Iridium ships the behavioural suite its own drivers pass, in `core/driver/drivertest`. It creates, finds, updates, upserts and deletes records, and checks paging, search, sorting and the default filters against the same expectations as the slice and GORM drivers. Run it from a test:

<<< @/sandbox/drivers/mapdriver_test.go#conformance{go}

The suite uses its own model, `drivertest.TestModel`, so it fits drivers that work for any model, like the map driver above (which passes it). If your driver scopes records, `drivertest.RunScopedSuite` also checks that updates, upserts and deletes (and `FindByIDs`, if your driver has one) stay inside the scope. Its factory returns your driver scoped to the records whose `Status` is `drivertest.ScopeStatus`, and one that sees every record. A driver written for one model, like the catalogue, needs tests of its own.

## Building on a built-in driver
You don't have to start from scratch: embed a built-in driver and override only the methods you need. Here, the GORM driver does the work, and shipped orders can't be deleted:
```go
type OrderDriver struct {
	*gormdriver.GormDriver[models.Order]
}

func (d OrderDriver) Delete(ctx context.Context, orders ...*models.Order) error {
	for _, o := range orders {
		if o.Status == "shipped" {
			return errors.New("shipped orders can't be deleted")
		}
	}
	return d.GormDriver.Delete(ctx, orders...)
}

orders := OrderDriver{gormdriver.New[models.Order](db)}
```

:::info
A driver that embeds another also inherits its `FindByIDs`, the one-query lookup bulk actions use. It looks records up through the embedded driver, not through any `FindByID` you override, so Iridium notices and calls your `FindByID` for each selected row instead. Implement both `FindByIDs` and `LookupDriver` (see `driver.IFindByIDs`) if you want the single query back.
:::

## Sharing your custom driver
Did you create a useful driver? Please share it with the community as a [plugin](../../plugins/index.md).
