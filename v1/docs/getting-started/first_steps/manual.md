# Building your first Iridium application (manually)
In this guide we'll build and launch a basic admin panel with a list, view, create, and edit page for a
single model: an `Appointment`. To keep things self-contained, the appointments live in an in-memory slice
instead of a database.

:::info Before you begin
* You'll need Go and a Go module with Iridium installed. See [Installation](../install.md).
* If you'd rather skip some of the manual steps, use our [CLI](./cli.md).
* Our full-featured demo is available [here](https://github.com/goiridium/iridium-demo). Feel free to clone and run it yourself.
:::

By the end, your project will look like this:

```sh
my-app/
├── go.mod
├── main.go
├── models/
│   └── appointment.go
└── iridium/
    ├── panels/
    │   └── admin_panel.go
    └── resources/
        └── appointments/
            ├── appointment_resource.go
            └── appointment_resource_iridium.go # generated
```

The examples assume your module is called `my-app`. Swap in your own module path wherever you see it.

## 1. Create a model
Iridium builds its forms and tables from your own structs. Any struct works, and it doesn't need to be a database model.

```go
// models/appointment.go
package models

import "time"

type Appointment struct {
    ID   uint
    Name string
    Date time.Time
}
```

## 2. Create a resource file
A [resource](../../resources/index.md) is a collection of CRUD pages for a single model type. Create a package for it:

```sh
mkdir -p iridium/resources/appointments
touch iridium/resources/appointments/appointment_resource.go
```

## 3. Generate your type aliases
Iridium's forms, tables, and pages are generic over your model, which gets verbose fast (`components.NewInputResolvable[models.Appointment, string]("Name")`).
A [code generator](../code_gen.md) writes short aliases for them (`FormInput("Name")`) into your resource's package.

Put this at the very top of `appointment_resource.go`:

```go
// iridium/resources/appointments/appointment_resource.go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Appointment -source=models/appointment.go
package appointments
```

`-type` is your struct's name and `-source` is the file declaring it, relative to your module's root. Now run the generator from your module's root:

```sh
go generate ./...
```

You should see `appointment_resource_iridium.go` appear next to your resource file. It contains the generated aliases and should not be edited by hand.
Rerun `go generate` whenever you change the `//go:generate` line or update Iridium.

## 4. Create a driver
A [driver](../../drivers/data/index.md) tells Iridium how to read and write your records. We'll use the slice driver, which stores
records in a Go slice guarded by a mutex.

```go
// iridium/resources/appointments/appointment_resource.go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Appointment -source=models/appointment.go
package appointments

import (
    "sync"
    "time"

    "my-app/models"

    "github.com/goiridium/iridium/core/driver"
    "github.com/goiridium/iridium/core/driver/slicedriver"
)

var (
    appointments = []models.Appointment{
        {ID: 1, Name: "Planning meeting", Date: time.Now()},
        {ID: 2, Name: "Design review", Date: time.Now().Add(24 * time.Hour)},
    }
    appointmentsMu sync.RWMutex
)

// getDriver returns a driver over the in-memory appointments slice.
func getDriver() driver.IDriver[models.Appointment] {
    return slicedriver.NewSliceDriver(&appointments, &appointmentsMu)
}
```

:::info
In a real application you'd likely use the [GORM driver](../../drivers/data/gorm.md) to connect to a database, or write a [custom driver](../../drivers/data/custom.md).
The rest of this guide doesn't change when you swap drivers.
:::

## 5. Create a form
Forms power the view, create, and edit pages. Add a function returning your form definition to the same file:

```go
// iridium/resources/appointments/appointment_resource.go

// GetAppointmentForm has two fields, bound to the appointment's
// Name and Date properties.
func GetAppointmentForm() *AppointmentForm {
    return Form(getDriver()).
        Schema(
            FormInput("Name").Required(),
            FormTime("Date"),
        )
}
```
`AppointmentForm`, `Form`, `FormInput`, and `FormTime` all come from the generated file. You can read more about forms [here](../../forms/index.md).

## 6. Create a table
Tables power the list page:

```go
// iridium/resources/appointments/appointment_resource.go

func GetAppointmentTable() *AppointmentTable {
    return Table(getDriver()).
        Columns(
            TextColumn("Name"),
            TextColumn("Date"),
        )
}
```

You can read more about tables [here](../../tables/index.md).

## 7. Create the resource and its pages
The generated file also has ready-made list, create, view, and edit pages. Hand them your table and form:

```go
// iridium/resources/appointments/appointment_resource.go

func GetAppointmentResource() AppointmentResource {
    return Resource("Appointments").
        Pages(
            // The list page shows your table
            ListPage(GetAppointmentTable()),

            // The create, view, and edit pages share your form
            CreatePage(GetAppointmentForm()),
            ViewPage(GetAppointmentForm()),
            EditPage(GetAppointmentForm()),
        )
}
```

The resource itself takes no driver: the table and form already have one. The create and edit pages save through it when submitted. The view page shows the same form read-only.

## 8. Create a panel and register your resource
A [panel](../../panels/index.md) is a self-contained admin area mounted under a path on your router. Create one and add your resource to it:

```sh
mkdir -p iridium/panels
touch iridium/panels/admin_panel.go
```

```go
// iridium/panels/admin_panel.go
package panels

import (
    "net/http"

    "my-app/iridium/resources/appointments"

    "github.com/goiridium/iridium/core/page/example"
    "github.com/goiridium/iridium/core/panel"
    "github.com/goiridium/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
    return panel.NewPanel(mux).
        ID("admin").
        Path("admin"). // served under /admin
        PanelItems(
            example.GetDefaultDashboard(),           // a starter dashboard at /admin
            appointments.GetAppointmentResource(),   // your resource <---
        ).
        // Runs on every route of the panel
        Middleware(
            middleware.RecoveryMiddleware,
            middleware.SecurityHeaders,
            middleware.CSRFMiddleware,
        ).
        // Runs on the panel's pages, and on its "not found" answers
        PanelMiddleware(
            middleware.Compression,
            middleware.Spa,
            middleware.ErrorPages,
        )
}
```

:::warning
Iridium doesn't mount any middleware on its own. Keep `RecoveryMiddleware`, `SecurityHeaders`, and `CSRFMiddleware`
unless you are replacing them with your own equivalents. If you turn on [CSP mode](../global_config.md#csp-mode), mount
`SecurityHeadersMiddleware` in place of `SecurityHeaders`: without it, nothing in your panel responds.
:::

This panel has no login yet: anyone who can reach `/admin` can use it. Add [authentication](../../authentication/index.md) before exposing it to a network.

## 9. Launch your application
Finally, create your app in `main.go`, register the panel, and serve it.

```go
// main.go
package main

import (
    "log"
    "net/http"
    "os"

    "my-app/iridium/panels"

    "github.com/goiridium/iridium/config"
    "github.com/goiridium/iridium/core/iridium"
)

func main() {
    cfg := config.NewIridiumConfig()
    cfg.AppName = "My App"
    cfg.AppEnv = "development"
    cfg.AppKey = os.Getenv("APP_KEY")
    cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

    mux := http.NewServeMux()
    err := iridium.NewIridiumApp(cfg).
        RegisterPanels(panels.NewAdminPanel(mux)).
        Serve(mux)
    if err != nil {
        log.Fatal(err)
    }
}
```

Iridium signs and encrypts its session cookies, so it refuses to start without an `AppKey` and an `AppEncryptionKey`. Generate them once:

```sh
export APP_KEY=$(openssl rand -base64 64 | tr -d '\n')
export APP_ENCRYPTION_KEY=$(openssl rand -base64 32)
```

Keep these values secret and out of source control. Changing `AppKey` signs every user out.
See [Configuration](../global_config.md) for these and the other settings, including why `AppEnv` is set to `development` here.

Now run your app:

```sh
go mod tidy
go run .
```

Visit `http://localhost:3333/admin` and pick **Appointments** in the sidebar to see your table, then create, view, and edit a few records.

:::tip
If port 3333 is taken, Iridium picks the next free port during development and prints the address it chose.
:::

## Next steps
Now that you've created your first Iridium panel, you can explore the rest of the documentation:
* Read the [core concepts](../concepts.md) to see how the pieces you just used fit together
* Add more [form fields](../../forms/components/fields/index.md) and [validation](../../forms/validation.md)
* Add [filters](../../tables/filters/index.md) and [actions](../../tables/actions/index.md) to your table
* Swap the slice driver for the [GORM driver](../../drivers/data/gorm.md)
* Read our [best practices](../best_practices.md) for organizing a larger application
