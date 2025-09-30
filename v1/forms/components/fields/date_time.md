# Date Time
The date time component allows your users to select dates & times on your form.

:::info
The date time picker is not built inside Alpine.js. We simply wrap the popular [flatpickr.js](https://flatpickr.js.org/). This means your Date Time picker can do everything flatpickr can.
:::

## Modes
Iridium provides methods to set [flatpickr](https://flatpickr.js.org/)'s mode.

## Single
Allow your users to select a single date:

```go
FormDateTime("birthday").
    Single()
```
**This is the default setting***

## Multiple
Allow your users to select multiple dates:

```go
FormDateTime("birthday").
    Multiple()
```

## Range
Allow your users to select a range of dates:
```go
FormDateTime("birthday").
    Range()
```

## DateTime
Allow your users to a select a single date + a time.

```go
FormDateTime("birthday").
    DateTime()
```

## Mode 
You can use one of our configuration constants to set the mode as well.

```go
import "github.com/iridiumgo/iridium/core/field/components/config"

// static
FormDateTime("birthday").
    Mode(config.DateTime)

// callback
FormDateTime("birthday").
    ModeFn(
        func (ctx FieldContext) string {
            return "datetime"
        }
    )
```

## Custom Config
You can pass your own [flatpickr](https://flatpickr.js.org/) config to take full control over your component's configuration:

```go
// static
FormDateTime("birthday").
    CustomConfig(map[string]any{
        "dateFormat": "d.m.Y",
        "maxDate": "15.12.2017"
    })

// callback
FormDateTime("birthday").
    CustomConfig(
        func (ctx FieldContext) map[string]any {
            return map[string]any{
                "dateFormat": "d.m.Y",
                "maxDate": "15.12.2017"
            }
        }
    )
```