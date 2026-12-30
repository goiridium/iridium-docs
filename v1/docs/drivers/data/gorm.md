# GORM Driver
Iridium's GORM driver is our pre-built translation layer to quickly talk to a database with minimal setup. It works with any database [GORM](https://gorm.io) supports.

:::info
The examples on this page need a database, so unlike most pages they have no live demos.
:::

## Getting started
The driver is part of Iridium (`core/driver/gormdriver`), so there's nothing extra to install besides GORM's driver for your database:
```sh
go get gorm.io/driver/postgres # or mysql, sqlite, sqlserver
```

Open your database, then get a driver for each model with `New`, giving it the database:
```go
import (
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	orders := gormdriver.New[models.Order](db)
	// Table(orders), Form(orders), ...
}
```

There's no global database: pass your `*gorm.DB` to the code that builds your panels, and from there to each driver. A driver for another database (a reporting replica, say) is just `gormdriver.New[models.Order](reportingDB)`, and two apps or two tests in one program each read their own.

The driver doesn't hand the database back, so keep your own `*gorm.DB` for queries of your own, like the `db` in the examples below.

Each call to `New` builds a new driver, so configuring one (with the methods below) never changes another. To share a configuration, keep the driver you configured and pass it around.

## Global queries
`WithGlobalQuery` adds conditions to everything the driver does: listing, finding, updating, upserting and deleting.
```go
openOrders := gormdriver.New[models.Order](db).
	WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("status = ?", "open")
	})
```

A record outside the global query is invisible: `FindByID` doesn't find it, `Update` and `Upsert` refuse it with `driver.ErrNotFound`, and `Delete` leaves it alone. `Upsert` checks this in a transaction before writing, and needs your model to have a single primary key to do so. `Create` doesn't check: the global query can't fill in your new record's fields, so set them yourself.

A driver with a global query also leaves related records out of `Create` and `Upsert`, since GORM would save them by their own keys, possibly outside your scope.
Save them through their own scoped drivers, or call `WithAssociations()` when your scope covers them too.

This makes it the place to scope records per user or tenant. Build the driver per request in a `DriverFn`:
```go
Table().
	DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[models.Order], error) {
		u, ok := ctx.UserAs[*models.User]()
		if !ok {
			return nil, errors.New("not signed in")
		}
		return gormdriver.New[models.Order](db).
			WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
				return q.Where("team_id = ?", u.TeamID)
			}), nil
	})
```

A table's `DriverFn` receives a `*ctxdriver.TableResolve`, which also carries the table's request; a form's and an action's receive a `*ctxdriver.Resolve`. See [Data Source](../../tables/data_source.md).

A global query can also `Joins` a relationship, to narrow the records by it in SQL:
```go
adaOrders := gormdriver.New[models.Order](db).
	WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Joins("Customer").Where("Customer.name = ?", "Ada")
	})
```

The driver names its own columns with your model's table (`orders.status`, `ORDER BY orders.id`), so they don't clash with the joined table's, and a joined relationship isn't preloaded a second time.

## Filters, search and sorting
Out of the box, the driver turns a table's request into SQL:
* **Filters** match records whose column equals one of the values the user picked (`WHERE status IN (...)`), with the values converted to the field's Go type first, so a switch filter's `"true"` matches a boolean column. Filters name a field (`CountryCode`) or a column (`country_code`).
* **Search** keeps records where any searchable column contains the search text, ignoring case (`LOWER(column) LIKE LOWER('%text%')`, with `%` and `_` in the text matched literally). Columns that don't hold text, such as a number or a `uuid`, are cast to text first.
* **Sorting** orders by the column, then by primary key, so records that tie don't jump between pages.

A filter on a time field, or on a field through a relation (`Customer.Name`), is refused with an error, as is a search or sort through a relation: register your own for those.
A table given the driver with `Driver` (not `DriverFn`) checks its filters when it starts: such a filter stops your app in development, and is logged in production.
A filter naming a column your model doesn't have can't be caught then (only your database knows its columns), so it fails when a user applies it.

`WithFilter`, `WithSearch` and `WithSort` replace the default for one name. Each is handed the query to extend:
```go
orders := gormdriver.New[models.Order](db).
	// A partial, case-insensitive match instead of an exact one.
	WithFilter("Reference", func(q *gorm.DB, f driver.Filter) *gorm.DB {
		return q.Where("LOWER(reference) LIKE ?", "%"+strings.ToLower(f.Get())+"%")
	}).
	// Orders placed on the picked day.
	WithFilter("CreatedAt", func(q *gorm.DB, f driver.Filter) *gorm.DB {
		day, err := time.Parse("2006-01-02", f.Get())
		if err != nil {
			return q
		}
		return q.Where("created_at >= ? AND created_at < ?", day, day.AddDate(0, 0, 1))
	})
```

A custom search is OR-ed with the other searchable columns, like the default. A custom sort is only called with `asc` or `desc`, so `s.Direction.String()` is safe to put in SQL. The defaults are the functions `gormdriver.DefaultSearchQuery` and `gormdriver.DefaultSortQuery`, if you want to wrap them.

:::info SQLite and accents
SQLite ignores case only for the letters A to Z, so a search for `émile` doesn't find "Émile". To find it, keep a lower-case copy of the column and search that (or build SQLite with its ICU extension):

```go
clients := gormdriver.New[models.Client](db).
	WithAfterSave(func(c *models.Client) {
		// NameLower is the copy. Go knows the lower case of every letter.
		db.Model(c).UpdateColumn("name_lower", strings.ToLower(c.Name))
	}).
	WithSearch("Name", func(q *gorm.DB, s driver.Search) *gorm.DB {
		return q.Where("name_lower LIKE ?", "%"+strings.ToLower(s.Value)+"%")
	})
```
:::

See [Filters](../../tables/filters/index.md) and [Columns](../../tables/columns/index.md) for the table side.

## Relationships
The driver `Preload`s the relationships your table uses: a column named `Customer.Name` loads each order's `Customer`, and one named `Customer.Company.Name` loads each customer's `Company` too. Forms do the same when loading a record (`FindByID` preloads the relationships of the form's fields).

A list it preloads (`Lines`) comes in the order of its rows' primary keys, so rows stay where they are after a save.

A column that reads a relationship without naming it in its key, like a custom column showing the whole customer, names it with `Relationship`:
```go
CustomColumn("Customer").
	Relationship("Customer"). // preloads each order's Customer
	ComponentFn(func(ctx *ctxdriver.TableCell[models.Order]) (templ.Component, error) {
		return templ.Raw(templ.EscapeString(ctx.Model.Customer.Name + " <" + ctx.Model.Customer.Email + ">")), nil
	})
```

A relationship you already `Preload` in your global query isn't loaded twice, so use the global query to control how it loads, such as in another order:
```go
orders := gormdriver.New[models.Order](db).
	WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Preload("Lines", func(q *gorm.DB) *gorm.DB {
			return q.Order("position")
		})
	})
```

Filtering, searching or sorting by a related record's field needs your own query. Subqueries keep the main query on one table:
```go
orders := gormdriver.New[models.Order](db).
	WithFilter("Customer.Name", func(q *gorm.DB, f driver.Filter) *gorm.DB {
		customers := db.Model(&models.Customer{}).Select("id").Where("name IN ?", f.Values)
		return q.Where("customer_id IN (?)", customers)
	}).
	WithSearch("Customer.Name", func(q *gorm.DB, s driver.Search) *gorm.DB {
		customers := db.Model(&models.Customer{}).Select("id").
			Where("LOWER(name) LIKE ?", "%"+strings.ToLower(s.Value)+"%")
		return q.Where("customer_id IN (?)", customers)
	}).
	WithSort("Customer.Name", func(q *gorm.DB, s driver.Sort) *gorm.DB {
		return q.Order("(SELECT name FROM customers WHERE customers.id = orders.customer_id) " + s.Direction.String())
	})
```

See [Relationships](../../forms/relationships.md) for forms, and for models that point at each other or at themselves (`Book.Reviews` and `Review.Book`).

## Saving
* `Create` inserts your records, and their related records, using GORM's defaults (a driver with a [global query](#global-queries) leaves the related records out unless you call `WithAssociations()`). A record, or a related one, whose text key is still empty is refused: set the key in a `BeforeCreate` hook, or give its column a default (`gorm:"default:gen_random_uuid()"` on Postgres). If a trigger in your database fills the key in, say so with `gorm:"default:(-)"`. `Upsert`, and an `Update` that adds a related row, refuse it too. A new record with a row under a key that's taken, such as a variant under the code of another product's, is refused as well: GORM would move the other product's variant. To move a row on purpose, load it and give it to the new record as it is.
* `Update` writes **all** of the record's own columns (zero values included, so clearing a field sticks), never its primary key, and only within the [global query](#global-queries). It saves related records too when the context names them ([below](#saving-related-records)). It runs in one transaction, then reloads the record from the database with those relationships.
* `Upsert` inserts records, or updates every column of those that already exist (`ON CONFLICT ... DO UPDATE`).
* `Delete` deletes by primary key. A model without one is an error rather than a delete of everything. Models with a `gorm.DeletedAt` field are soft deleted, as usual with GORM.

### Column defaults {#column-defaults}
GORM can't tell a zero you chose from a field you left out, so it stores a column's default over both. Your forms know the difference, and tell the driver:
```go
type Product struct {
	ID     uint
	Name   string
	Active bool `gorm:"default:true"`
	Stock  int  `gorm:"default:5"`
}
```

* A switch on `Active` that's left off is stored as `false`, and a `0` typed into `Stock` as `0`.
* `Stock` left empty is stored as `5`, and so is one the user can't change (disabled, read-only or hidden).

A new product's switch starts off, whatever its column says. To start it on, give the field the column's default:
```go
fields.NewSwitch[Product]("Active").DefaultValue(true)
```

When you create a record yourself, name the zeros you mean with `driver.WithZeros`, by pointers to their fields. Fields of related rows work too, and so does `Upsert`:
```go
product := &Product{Name: "Cup"}
products.Create(driver.WithZeros(ctx, &product.Active), product)
```
In a form's `Action`, `ctx.FormModel()` does this for you: pass `ctx.Request.Context()` to the driver's `Create` after calling it. `ctx.Save()` needs nothing.

A `BeforeCreate` or `BeforeSave` hook still has the last word on what's stored. A driver whose [global query](#global-queries) picks its columns with `Select` keeps GORM's way.

### After save
`WithAfterSave` runs a function for each record after a successful `Create`, `Update` or `Upsert`:
```go
orders := gormdriver.New[models.Order](db).
	WithAfterSave(func(o *models.Order) {
		log.Printf("order %d saved", o.ID)
	})
```

### GORM's hooks {#hooks}
Your model's [hooks](https://gorm.io/docs/hooks.html) run for what a panel saves and deletes, as they do for `db.Save` and `db.Delete`:
```go
type Post struct {
	ID    uint
	Title string
	Slug  string
}

// BeforeSave keeps the slug in step with the title, on a new post and an edited one.
func (p *Post) BeforeSave(tx *gorm.DB) error {
	if p.Title == "" {
		return errors.New("a post needs a title")
	}
	p.Slug = slugify(p.Title)
	return nil
}
```

* `BeforeSave` and `BeforeUpdate` get the record with its key and its new values, and what they set is saved. An error from one refuses the save.
* `AfterUpdate` and `AfterSave` run once the record's relationships are stored.
* `BeforeDelete` and `AfterDelete` get each deleted record, in one transaction with the delete.

An edited record holds only the relationships your form's fields read. A hook that adds up `o.Lines` finds none if the form doesn't show them, so load them in the hook. To see what an edit changes, read the stored record there too:
```go
func (p *Post) BeforeUpdate(tx *gorm.DB) error {
	var stored Post
	if err := tx.First(&stored, p.ID).Error; err != nil {
		return err
	}
	if stored.Title != p.Title {
		p.TitleChangedAt = time.Now()
	}
	return nil
}
```
`tx.Statement.Changed` doesn't tell you: it compares the record with itself, as it does in a `db.Save`.

### Saving related records
An edit form's `ctx.Save()` passes `Update` the relationships its fields read, and `Update` saves the form's edits to them:

* **belongs-to** (`Customer.Name`): the related row's changed columns, as long as the record still points at it. If the form also changed the key (`CustomerID`, from a select), the new key wins and the old customer is left alone.
* **has-one and has-many** (a [repeater](../../forms/components/layouts/repeater.md) over `Lines`): new rows are created under the record, edited rows are updated, and rows removed in the form are deleted. A key that your database doesn't give out, such as an order line's number or a code your users type, can be new or taken. A row with a new one is created, and a taken one is refused, as your database refuses it. A row carrying a number from the database that isn't one of the record's (another record has it, or the row was deleted meanwhile) is refused with `driver.ErrNotFound`. After a refusal nothing is saved.
* **many-to-many**: the join rows follow the related keys. The related records themselves aren't edited.

Only columns that changed are written, so a relationship the form only shows is left untouched. It goes one level deep: `Lines` are saved, but not a `Product` you edited through `Lines.Product.Name`. A driver with a [global query](#global-queries) leaves related records out unless you call `WithAssociations()`.

Calling `Update` yourself saves only the record's own columns, unless you name the relationships:
```go
updated, err := orders.Update(driver.WithRelations(ctx, "Lines", "Customer"), order)
```

Name only relationships your model holds as loaded (from `FindByID` with them, say): a named list that is nil or empty has all its rows deleted.

If your form's Action writes related rows itself, do it after `ctx.Save()`: `Update` compares the form's model with what the database holds, and would put back a relationship you changed before it.

## Performance tips
* Index the columns you filter, search and sort on.
* The default search (`LIKE '%text%'`) can't use an ordinary index. On large tables, register a `WithSearch` that uses your database's full-text search, or a prefix match.
* Every relationship a column uses is preloaded with an extra query per page. Show only the related fields you need.
* Each page of a table runs two queries: a `COUNT` for the total, then the page itself.
