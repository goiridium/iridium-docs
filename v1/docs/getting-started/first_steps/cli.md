# Scaffolding your app
We'll use the Iridium CLI to scaffold an admin panel for an `Appointment` model, kept in memory with the [slice driver](../../drivers/data/slice.md). Prefer to write it by hand? See the [manual guide](./manual.md).

Run every command from your module's root, after [installing Iridium](../install.md).

By the end, your project will look like this:

```sh
my-app/
├── go.mod
├── main.go
├── AGENTS.md            # the guide for coding agents
├── CLAUDE.md
├── models/
│   └── appointment.go
└── iridium/
    ├── panels/
    │   └── admin_panel.go
    └── resources/
        └── appointments_resource/
            ├── driver.go           # the records and their driver
            ├── resource.go
            └── resource_iridium.go # generated
```

:::warning
The examples assume your module is named `my-app`. If not, replace `my-app` in the imports with the `module` name from your `go.mod`.
:::

## 1. Add the CLI
```sh
go get -tool github.com/goiridium/iridium/cmd/iridium
```

Run it with `go tool iridium`. Add `--help` to any command to see its options.

## 2. Create a panel
```sh
go tool iridium init
```

This writes `iridium/panels/admin_panel.go`, an admin panel at `/admin`. When asked about the [agent guide](./agents.md), press Enter to accept.

## 3. Create a model
Write the struct the resource is built from. Put it in its own package, not `main`:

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

## 4. Create a resource
A [resource](../../resources/index.md) is the list, view, create, and edit pages for one model:

```sh
go tool iridium make:resource Appointment ./models/appointment.go appointments
go generate ./...
go mod tidy
```

This creates `iridium/resources/appointments_resource/` with two files:

* `driver.go` keeps the appointments in a slice, and `Driver()` returns the one driver every table, form and page uses.
* `resource.go` has the table, the forms and the pages, already joined up:
  * The sidebar has one entry, which opens the list. A **Create** button above the list opens the create page.
  * Clicking a row opens that record's edit page, and each row has **View** and **Edit** buttons.
  * Saving a new record says "Appointment created" and goes back to the list. Saving an edit says "Saved" and stays on the page.

It's all ordinary code for you to change.

`go generate` writes `resource_iridium.go`, typed [helpers](../code_gen.md) like `TextColumn("Name")`. Don't edit it by hand. `go mod tidy` adds the packages the new code imports; without it the build fails with `missing go.sum entry`.

:::tip Using a database
Add `--driver gorm` to keep the records in a database, through the [GORM driver](../../drivers/data/gorm.md). The resource's functions then take your `*gorm.DB`: `ListTable(db)`, `RecordForm(db)` and `Details(db)` in the next step, and `appointments_resource.New(db)` when you register the resource. The model's table is yours to create, with `db.AutoMigrate(&models.Appointment{})` for example.
:::

## 5. Fill in the table and forms
The table and forms start empty. Add your fields in `resource.go`:

```go
// iridium/resources/appointments_resource/resource.go
func ListTable() *AppointmentTable {
	return Table(Driver()).
		Columns(
			TextColumn("Name"),
			TextColumn("Date").DateTime(),
		).
		EmptyMessage("No records found. Use Create to add one.")
}

func RecordForm() *AppointmentForm {
	return Form(Driver()).
		Schema(
			FormInput("Name").Required(),
			FormTime("Date"),
		)
}

// Details is what the view page shows.
func Details() *AppointmentForm {
	return Form(Driver()).
		Schema(
			DisplayText("Name"),
			DisplayText("Date").DateTime(),
		)
}
```

See [tables](../../tables/index.md) and [forms](../../forms/index.md) for everything else you can add.

## 6. Register the resource
Add the resource to `PanelItems` in `iridium/panels/admin_panel.go`:

```go
// iridium/panels/admin_panel.go
import (
    // ...
    "my-app/iridium/resources/appointments_resource"
)

// ...
        PanelItems(
            example.GetDefaultDashboard(),
            appointments_resource.New(),
        ).
```

## 7. Serve the panel
Write `main.go`:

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

    app, err := iridium.NewApp(cfg) // an error names what the config is missing
    if err != nil {
        log.Fatal(err)
    }
    mux := http.NewServeMux()
    if err := app.RegisterPanels(panels.NewAdminPanel(mux)).Serve(mux); err != nil {
        log.Fatal(err)
    }
}
```

Generate the two required keys, then run:

```sh
export APP_KEY=$(openssl rand -base64 64 | tr -d '\n')
export APP_ENCRYPTION_KEY=$(openssl rand -base64 32)
go mod tidy
go run .
```

Open `http://localhost:3333/admin`, pick **Appointments** in the sidebar, and add one with the **Create** button. The appointments live in memory, so they're gone when the app stops.

:::warning
The panel has no login yet. Add [authentication](../../authentication/index.md) before exposing it to a network.
:::

## Next steps
* Read the [core concepts](../concepts.md) to see how the generated files fit together
* Add more [form fields](../../forms/components/fields/index.md) and [validation](../../forms/validation.md)
* Add [filters](../../tables/filters/index.md) and [actions](../../tables/actions/index.md) to your table
* Read our [best practices](../best_practices.md) for organizing a larger application
* Speed up builds by [pruning unused helpers](../code_gen.md#pruning-unused-helpers)
