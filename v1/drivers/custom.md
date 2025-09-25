# Custom Drivers
A custom driver is a set of functions that implement our `driver.IDriver` interface and allow you to bridge between your resources and a source of data.

You could, for example, create an Iridium resource that reads and writes to:
* An API
* A Queue
* A File

## Writing a custom driver
You'll need to develop your own custom driver, then register it with Iridium before using it. 

The best way to get started is by first taking a look at the source code for our [array driver](https://github.com/iridiumgo/iridium/blob/main/core/driver/drivers/array.go).

You'll need to create a type or struct that implements the following functions

```go
type IDriver[T any] interface {
	// QueryFn operations
	ListQuery(columns collections.OrderedMap[string, column.IColumn], filters collections.OrderedMap[string, filter.IFilters], ctx *context.ColumnContext) (*ListQueryResult, error)
	FindByID(id string) (*T, error)
	FindByIDRaw(id string) (map[string][]string, error)

	// CRUD operations
	Create(data map[string]interface{}) (*T, error)
	Update(id string, data map[string]interface{}) (*T, error)
	Delete(id string) error
	BulkDelete(ids []string) error

	// Validation and schema
	GetSchema() map[string]FieldDefinition
	ValidateData(data map[string]interface{}) error

	// IDriver metadata
	GetName() string
	GetType() DriverType
}
```

## Register your driver
After creating a custom driver, you'll need to register it with iridium
```go
func init() {
	driver.RegisterDriver(
		"array", func(config map[string]interface{}) (interface{}, error) {
			return func(data interface{}) interface{} {
				return NewArrayDriver(data.([]interface{}))
			}, nil
		},
	)
}
```
