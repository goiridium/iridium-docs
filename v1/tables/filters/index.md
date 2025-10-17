# Table Filters
Table filters allow you to define custom filters for your data that are avaliable to your users.

Iridium supports 5 types of filters:
1. [Text](./text.md)
2. [Select](./select.md)
3. [Switch](./switch.md)
4. [Date](./date.md)
5. [Tabs](./tabs.md)

## Common Methods:
Below are common methods to all of Iridium's filters:

## Filter callbacks
Filters work on-top of your [driver](../../drivers/index.md) of choice. They provide a custom hook for your to define what happens when a user inputs a value into a particular filter.

### GORM Queries
Interact directly with your GORM query to apply your filter.
```go
TextFilter("name").
    GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
        query.Where("name LIKE ?", "%"+ctx.Value+"%")
    }),
```

### Array Queries
todo

### API Queries
todo

## Positioning your filters
Filters can be placed in 3 locations on your table. They also can appear in multiple places at the same time.

The supported positions are:
1. Above your Table
2. Pinned in your table's header
3. Inside your filter modal

```go
TextFilter("name").
    AboveTable(). // Place this filter above the table 
    Pinned(). // Place this filter directly in your table header
    Modal() // Place this filter inside your filter modal
```

## Hidden
The `Hidden` method allows you to hide your filter.

:::info
Please note `hidden` removes the filter from your HTML entirely. It is not a css property.
:::

```go
// static
TextFilter("name").
    Hidden(true)

// callback
TextFilter("name").
    HiddenFn(
        func(ctx context.FilterQueryContext) bool {
            return false
        },
    )
```

## Disabled
The `Disabled` method allows you to disable your filter input.

:::warning
Please note the underlying route is still registered for this filter. This is a css `disabled` property applied to your filter's `<input/>` tag
:::

```go
// static
TextFilter("name").
    Disabled()

// callback
TextFilter("name").
    DisabledFn(
        func (ctx context.FilterQueryContext) bool {
            return false
        }
    )
```