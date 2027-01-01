# Data Drivers
Iridium operates orthogonally to your data source, meaning only at its extremities (those being its data drivers) does it need to understand where your data lives.

This allows you, the developer, to build forms, tables, etc. from your favourite ORM, a file, an in-memory slice, an API, a serial port, etc.

## Getting started
To jump-start your development, Iridium ships with two drivers:
* [GORM](gorm.md), for anything GORM can talk to (Postgres, MySQL, SQLite, SQL Server, ...)
* [Slice](slice.md), for records held in a Go slice in memory

It additionally supports writing your own [custom drivers](custom.md).

## What a driver does
A driver is any type that implements `driver.IDriver[T]` for your model `T`:

```go
type IDriver[T core.Model] interface {
	Query(context.Context, Query) (*Page[T], error)
	FindByID(context.Context, string, ...string) (*T, error)
	Create(context.Context, ...*T) ([]*T, error)
	Update(context.Context, ...*T) ([]*T, error)
	Upsert(context.Context, ...*T) ([]*T, error)
	Delete(context.Context, ...*T) error
}
```

* `Query` answers a table: which rows match its filters and search, in what order, one page at a time, and how many there are in total.
* `FindByID` loads the one record a form, a record page or a row action works on.
* `Create`, `Update`, `Upsert` and `Delete` save your changes.

You hand a driver to whatever needs your data:

<<< @/sandbox/drivers/index.go#use{go}

A table's row, bulk and header actions use the table's driver, and a record page uses its form's. Other actions take one with `.Driver(...)` (or `RecordAction(name, driver)`).

:::warning
Resources don't take a driver: give the driver to each page's table and form.
:::

You can also call a driver yourself, in an action or anywhere else:

<<< @/sandbox/drivers/index.go#direct{go}

A record that doesn't exist (or is outside the driver's [scope](#scoping-rows)) comes back as an error wrapping `driver.ErrNotFound`, so check for it with `errors.Is`. A request for such a record answers with a 404. When a lookup fails for another reason, such as a query your database refused, the request answers with a 500 and the error is logged.

## Picking a driver per request
`Driver(d)` gives a table, form or action the same driver on every request. When the driver depends on the request (the signed-in user, their team, a route parameter, a filter the user picked), use `DriverFn` instead. It's called on each request and returns the driver to use, or an error to refuse it. See [Data Source](../../tables/data_source.md) for a live example.

On a page with route values (`/teams/{team}/members`), read them with `ctx.IntParam(name, min, max)`, which errors when a value is missing or out of range. See [nested pages](../../pages/common_methods.md#nested-pages). The error you return decides the answer:
* the `IntParam` error (returned as it is, or wrapped with `%w`) answers with a 404, as a record page whose record doesn't exist does;
* any other error answers with a 500.

## Scoping rows
Both built-in drivers take a global query, `WithGlobalQuery`, which every operation goes through: listing, finding, updating, upserting and deleting. A record outside it is invisible: `FindByID` doesn't find it, `Update` and `Upsert` refuse it with `driver.ErrNotFound`, and `Delete` skips it.

:::warning Filters are not access control
Users choose their table filters, so never use a filter to hide rows a user mustn't see. Scope the driver instead, with `WithGlobalQuery` inside a `DriverFn`. See [GORM](gorm.md#global-queries) and [Slice](slice.md#global-queries).
:::

## IDs
Drivers find your model's ID through `core.GetID` and `core.SetID`. By default they read a field named `ID` (or `Id`) through reflection. An ID that holds its type's zero value (`0`, `""`, a `uuid.UUID` of zeros) means "not saved yet", as in GORM.

A [table](../../tables/index.md) needs that field. When the key has another name in your database, keep the name with a tag:

```go
type Country struct {
	ID   string `gorm:"primaryKey;column:code"`
	Name string
}
```

If your model implements `core.IDAware` as well, drivers call its methods instead, which is much faster than reflection:

<<< @/sandbox/drivers/planet.go#id-aware{go}

The methods only make reading a key faster. They don't stand in for the field.

## Limits of Iridium's prebuilt drivers
Iridium's drivers need to be able to save, read, sort, etc. a struct they've never seen before, so you can plug and play with them immediately and wire up your data layer without writing any custom code.

However, that means they're relatively slow compared to writing your own methods. In some cases, like sorting or filtering many millions of records in the slice driver, they're extremely slow, since they rely on run-time reflection.

Additionally, the GORM driver automatically `Preload`s the relationships your columns and fields use (for convenience), and selects every column of your model (`SELECT *`) so your callbacks have all of your model's data.

Ultimately, for small to medium collections of data these drivers suit most needs and help you spin up your application quickly, but there can come a time when the overhead becomes noticeable. Both drivers let you replace the default filter, search and sort of any field with your own (`WithFilter`, `WithSearch`, `WithSort`), and you can always write your own driver. *See each driver's page for tips.*

## Custom drivers
Iridium lets you write your own driver for your own data source.

This allows you to power your forms and tables from sources Iridium doesn't support directly, or to take one of our drivers and strip out its generality to massively speed up certain operations.

See our [custom driver](custom.md) section for more info.
