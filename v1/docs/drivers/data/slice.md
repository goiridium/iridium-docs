# Slice Driver
:::info
Our slice driver is one interpretation of how to build a driver over an in-memory slice.

If you don't like the way we organized it, skip to the [custom driver](custom.md) section and implement the driver interface over your own structure. Its source (`core/driver/slicedriver`) also serves well as an example of a working driver.
:::

Iridium's slice driver lets you create forms and tables that source their data from a Go slice held in memory.

## Getting started
Pass the driver the **address** of your slice, and a mutex:

<<< @/sandbox/drivers/slice.go#new{go}

The driver changes your slice in place when it creates, updates or deletes records, so your variable always holds the current data. Every operation takes the mutex, so one driver is safe to share between goroutines and requests. The mutex may be `nil` (the driver then makes its own), but pass your own whenever your code also reads or writes the slice outside the driver, and take the same lock when you do:

<<< @/sandbox/drivers/slice.go#outside{go}

Hand the driver to a table, a form, or both:

<<< @/sandbox/drivers/slice.go#basic{go}

<IridiumDemo id="slice-driver-basic" :min-height="560" />

:::tip
Every live example on these pages uses the slice driver, since they run in your browser where there's no database. Your changes last until you reload the page.
:::

### Slices of pointers
If your data is naturally a `[]*T` (your model has pointer-receiver methods, or you need records to keep their identity), use `NewPtr`:

<<< @/sandbox/drivers/slice.go#ptr{go}

`nil` entries are skipped. Note the driver stores the very pointers you pass to `Create`, `Update` and `Upsert`, so don't keep changing a model after saving it, or you'll change the stored record without the lock. Reads (`FindByID`, `Query`) hand back copies.

## IDs
The driver reads and writes your model's `ID` field (see [IDs](index.md#ids)). `Create` (and `Upsert`) give records without an ID (`0` or `""`) the next one after the largest numeric ID in your slice and among the records saved with them, so records you append to the slice yourself (under the lock) never have their ID handed out again. `Create` refuses an ID that already exists.

The driver only gives out numbers. A model with another kind of ID, such as a `uuid.UUID`, needs one before it's saved, or the driver refuses it with an error that names the type. Set it in the `Action` of your create form, and create the record yourself, in place of `ctx.Save()` (which builds a model of its own, without your ID):

<<< @/sandbox/drivers/slice.go#uuid{go}

## Querying
Out of the box the driver handles everything a table asks of it:
* **Filters** keep the records whose field equals one of the values the user picked, compared in the field's type: text exactly, numbers by value, booleans in their `strconv.ParseBool` forms (what a switch filter sends), and a `driver.Valuer` such as `sql.NullString` by the value it stores. A filter on a name that isn't an exported field of your model, or on a time field (a time filter sends the date picker's text), is an error: register a custom filter for those. A table given the driver with `Driver` checks this for each of its filters when your app starts (see [How a filter matches](../../tables/filters/index.md#how-a-filter-matches)).
* **Search** keeps the records where any searchable column contains the search text, ignoring case.
* **Sorting** compares values in their type, so `2` sorts before `10`. Text that holds numbers sorts as numbers too. Records that tie are ordered by ID, so pages don't shuffle between requests.
* **Nested fields** work with dots, like `Author.FirstName` for a struct field (or a pointer to one) inside your model. A `nil` pointer along the way counts as empty.

Unexported fields can't be filtered, searched or sorted.

## Global queries
A global query decides which records the driver can see at all. It's handed a getter and the slice's length, and returns the indices of the visible records:

<<< @/sandbox/drivers/slice.go#global-query{go}

<IridiumDemo id="slice-driver-global-query" :min-height="520" />

Everything goes through it: tables list only those records, `FindByID` finds only them, and `Update`, `Upsert` and `Delete` refuse (or, for `Delete`, skip) everything else. That makes it the place to scope records per user or tenant: build the driver in a [DriverFn](../../tables/data_source.md) with a global query for the signed-in user. Filters are not access control.

## Custom filters
`WithFilter` replaces the default filter for one filter name. Your function is handed each record and the filter, and returns whether to keep the record. The name doesn't have to be a field: here it's a made-up `HasMoons`:

<<< @/sandbox/drivers/slice.go#filter{go}

<IridiumDemo id="slice-driver-filter" :min-height="560" />

Reach for one for partial or case-insensitive matches, date ranges, or anything computed. `f.Get()` returns the first value the user picked and `f.GetAll()` all of them. See [Filters](../../tables/filters/index.md) for the filters themselves.

## Custom search
`WithSearch` replaces the search for one searchable column, named by the column's field:

<<< @/sandbox/drivers/slice.go#search{go}

<IridiumDemo id="slice-driver-search" :min-height="520" />

Try searching for `ur`: only Uranus starts with it, so Mercury and Saturn no longer match.

## Custom sorts
`WithSort` replaces the sort for one sortable column. It's handed two records and the sort, and returns whether the first goes before the second. Check `s.Direction`, since your function sorts both ways:

<<< @/sandbox/drivers/slice.go#sort{go}

<IridiumDemo id="slice-driver-sort" :min-height="520" />

Records your sort considers equal fall back to the next sort the user picked, then to their IDs.

## FAQ
* Should I use a slice or a GORM driver?
    * We recommend GORM every time you can. You can create an in-memory SQLite database if you want a middle ground. Databases manage joins, migrations, persistence, locking, etc. far more easily than slices in memory. If you don't have a solid reason to use a slice, we recommend a database every time.
* Why build a slice driver then?
    * Some apps already keep data in memory, for example data the backend scans so often that a database is too slow. The slice driver gives that data an admin interface without copying it into a database.
    * It's also handy for prototypes, tests, and data that comes from somewhere else (a file read at startup, an API response) and fits in memory.
