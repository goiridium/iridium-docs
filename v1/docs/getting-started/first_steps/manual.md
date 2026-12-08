# Building your first Iridium application (manually)
In this guide we'll build and launch a basic admin panel with a list, view, create, and edit page for a
single model: an `Appointment`. To keep things self-contained, the appointments live in an in-memory slice
instead of a database.

:::info Before you begin
* You'll need Go and a Go module with Iridium installed. See [Installation](../install.md).
* If you'd rather skip some of the manual steps, use our [CLI](./cli.md). It writes the same layout and function names you'll type here, split across a few more files.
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
        └── appointments_resource/
            ├── resource.go
            └── resource_iridium.go # generated
```

:::warning
The examples assume your module is called `my-app` (`go mod init my-app`). If yours is named something else, check the `module` line of your `go.mod` and use that path in place of `my-app` in every import below, including those in `main.go`. Go doesn't resolve imports by folder name: a leftover `my-app/...` import fails with `package my-app/... is not in std`.
:::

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
A [resource](../../resources/index.md) is a collection of CRUD pages for a single model type. Give it a package of its own:

```sh
mkdir -p iridium/resources/appointments_resource
touch iridium/resources/appointments_resource/resource.go
```

## 3. Generate your type aliases
Iridium's forms, tables, and pages are generic over your model, which gets verbose fast (`fields.NewInput[models.Appointment]("Name")`).
A [code generator](../code_gen.md) writes short aliases for them (`FormInput("Name")`) into your resource's package.

Put this at the very top of `resource.go`:

```go
// iridium/resources/appointments_resource/resource.go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Appointment -source=models/appointment.go
package appointments_resource
```

`-type` is your struct's name and `-source` is the file declaring it, relative to your module's root. Now run the generator from your module's root:

```sh
go generate ./...
go mod tidy
```

You should see `resource_iridium.go` appear next to your resource file. It contains the generated aliases and should not be edited by hand.
Rerun `go generate` whenever you change the `//go:generate` line or update Iridium.

`go mod tidy` adds the modules the generated file imports through Iridium to `go.mod` and `go.sum`. Until you run it, builds and your editor report `missing go.sum entry` for each of them. Run it again whenever you add an import.

## 4. Create a table
Tables power the list page. Add a function returning your table to `resource.go`. It takes a [driver](../../drivers/data/index.md), which tells Iridium how to read and write your records; you'll pick one when you register the resource in step 7.

```go
// iridium/resources/appointments_resource/resource.go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Appointment -source=models/appointment.go
package appointments_resource

import (
    "my-app/models"

    "github.com/goiridium/iridium/core/context/ctxpanel" // used in step 6
    "github.com/goiridium/iridium/core/driver"
)

// ListTable lists the appointments.
func ListTable(d driver.IDriver[models.Appointment]) *AppointmentTable {
    return Table(d).
        Columns(
            TextColumn("Name"),
            TextColumn("Date").DateTime(),
        )
}
```

`AppointmentTable`, `Table`, and `TextColumn` all come from the generated file. `DateTime()` formats the column's time. You can read more about tables [here](../../tables/index.md).

## 5. Create a form
Forms power the view, create, and edit pages:

```go
// iridium/resources/appointments_resource/resource.go

// RecordForm has two fields, bound to the appointment's
// Name and Date properties.
func RecordForm(d driver.IDriver[models.Appointment]) *AppointmentForm {
    return Form(d).
        Schema(
            FormInput("Name").Required(),
            FormTime("Date"),
        )
}
```

You can read more about forms [here](../../forms/index.md).

## 6. Create the resource and its pages
The generated file also has ready-made list, create, view, and edit pages. Hand them your table and form, then link them: clicking a row in the list opens that appointment's view page, and the view page gets an **Edit** button.

```go
// iridium/resources/appointments_resource/resource.go

// New is the Appointments resource, storing its records in d.
func New(d driver.IDriver[models.Appointment]) AppointmentResource {
    // The view page shows the form read-only; the edit page saves it.
    view := ViewPage(RecordForm(d))
    edit := EditPage(RecordForm(d))

    view.HeaderActions(
        RecordAction("Edit").Callback(func(ctx *ctxpanel.PanelPageRecord[models.Appointment]) error {
            // {id} comes from the current request: on /appointments/7/view
            // this is /appointments/7/edit.
            url, err := edit.URL(ctx.Request)
            if err != nil {
                return err
            }
            ctx.Redirect(url)
            return nil
        }),
    )

    return Resource("Appointments").
        Pages(
            // The list page shows your table; clicking a row opens the view page
            ListPage(ListTable(d).ClickRecordPage(view)),
            CreatePage(RecordForm(d)),
            view,
            edit,
        )
}
```

The create and edit pages save through the driver when submitted. Handed the edit form, the view page shows it as disabled inputs. That's fine to start with; for a page that reads better, give `ViewPage` a form of [display fields](../../forms/components/display/index.md) instead, as the [CLI guide](./cli.md) does.

## 7. Create a panel and register your resource
A [panel](../../panels/index.md) is a self-contained admin area mounted under a path on your router. Create one, and add your resource to it with a driver. We'll use the slice driver, which stores records in a Go slice guarded by a mutex:

```sh
mkdir -p iridium/panels
touch iridium/panels/admin_panel.go
```

```go
// iridium/panels/admin_panel.go
package panels

import (
    "net/http"
    "sync"
    "time"

    "my-app/iridium/resources/appointments_resource"
    "my-app/models"

    "github.com/goiridium/iridium/core/driver/slicedriver"
    "github.com/goiridium/iridium/core/page/example"
    "github.com/goiridium/iridium/core/panel"
    "github.com/goiridium/iridium/network/middleware"
)

// The appointments, kept in memory while the app runs.
var (
    appointments = []models.Appointment{
        {ID: 1, Name: "Planning meeting", Date: time.Now()},
        {ID: 2, Name: "Design review", Date: time.Now().Add(24 * time.Hour)},
    }
    appointmentsMu sync.RWMutex
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
    return panel.New(mux).
        ID("admin").
        Path("admin"). // served under /admin
        PanelItems(
            example.GetDefaultDashboard(), // a starter dashboard at /admin
            appointments_resource.New(slicedriver.New(&appointments, &appointmentsMu)), // your resource <---
        ).
        // Runs on every route of the panel
        Middleware(
            middleware.Recovery,
            middleware.SecurityHeaders,
            middleware.CSRF,
        ).
        // Runs on the panel's pages, and on its "not found" answers
        PanelMiddleware(
            middleware.Compression,
            middleware.Spa,
            middleware.ErrorPages,
        )
}
```

:::info
In a real application you'd likely use the [GORM driver](../../drivers/data/gorm.md) to connect to a database, or write a [custom driver](../../drivers/data/custom.md).
Only the line that registers the resource changes: `appointments_resource.New(gormdriver.New[models.Appointment]())`. The [CLI guide](./cli.md#_7-open-the-database-and-serve-the-panel) shows the database setup.
:::

:::warning
Iridium doesn't mount any middleware on its own. Keep `Recovery`, `SecurityHeaders`, and `CSRF`
unless you are replacing them with your own equivalents. If you turn on [CSP mode](../global_config.md#csp-mode), mount
`SecurityHeadersCSP` in place of `SecurityHeaders`: without it, nothing in your panel responds.
:::

This panel has no login yet: anyone who can reach `/admin` can use it. Add [authentication](../../authentication/index.md) before exposing it to a network.

## 8. Launch your application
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
    cfg := config.New()
    cfg.AppName = "My App"
    cfg.AppEnv = config.EnvDevelopment
    cfg.AppKey = os.Getenv("APP_KEY")
    cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

    mux := http.NewServeMux()
    err := iridium.NewApp(cfg).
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
See [Configuration](../global_config.md) for these and the other settings, including why `AppEnv` is set to `EnvDevelopment` here.

Now run your app:

```sh
go mod tidy
go run .
```

Visit `http://localhost:3333/admin` and pick **Appointments** in the sidebar to see your table. Add an appointment from **Create**, click a row to view it, then use **Edit** to change it.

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
