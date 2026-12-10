# Scaffolding your app
We'll use the Iridium CLI to scaffold an admin panel for an `Appointment` model, stored in SQLite with the [GORM driver](../../drivers/data/gorm.md). Prefer to write it by hand? See the [manual guide](./manual.md).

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
            ├── resource.go
            ├── resource_iridium.go # generated
            ├── view.go
            ├── create.go
            └── edit.go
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

This creates `iridium/resources/appointments_resource/`. `go generate` writes `resource_iridium.go`, typed [helpers](../code_gen.md) like `TextColumn("Name")`. Don't edit it by hand. `go mod tidy` adds the packages the new code imports; without it the build fails with `missing go.sum entry`.

## 5. Fill in the table and forms
The table and forms start empty. Add your fields in `resource.go`:

```go
// iridium/resources/appointments_resource/resource.go
func ListTable(d driver.IDriver[models.Appointment]) *table.TableDefinition[models.Appointment] {
	return table.New[models.Appointment](d).
		Columns(
			TextColumn("Name"),
			TextColumn("Date").DateTime(),
		)
}

func RecordForm(d driver.IDriver[models.Appointment]) *form.FormDefinitionResolvable[models.Appointment] {
	return form.New[models.Appointment](d).
		Schema(
			FormInput("Name").Required(),
			FormTime("Date"),
		)
}
```

And what the view page shows, in `view.go`:

```go
// iridium/resources/appointments_resource/view.go
func Details(d driver.IDriver[models.Appointment]) *form.FormDefinitionResolvable[models.Appointment] {
	return form.New[models.Appointment](d).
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
    "my-app/models"

    "github.com/goiridium/iridium/core/driver/gormdriver"
)

// ...
        PanelItems(
            example.GetDefaultDashboard(),
            appointments_resource.New(gormdriver.New[models.Appointment]()),
        ).
```

## 7. Open the database and serve the panel
Write `main.go`. Call `gormdriver.SetGlobalDB` **before** building the panel:

```sh
go get gorm.io/gorm gorm.io/driver/sqlite
```

```go
// main.go
package main

import (
    "log"
    "net/http"
    "os"

    "my-app/iridium/panels"
    "my-app/models"

    "github.com/goiridium/iridium/config"
    "github.com/goiridium/iridium/core/driver/gormdriver"
    "github.com/goiridium/iridium/core/iridium"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func main() {
    db, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
    if err != nil {
        log.Fatal(err)
    }
    if err := db.AutoMigrate(&models.Appointment{}); err != nil {
        log.Fatal(err)
    }
    gormdriver.SetGlobalDB(db)

    cfg := config.New()
    cfg.AppName = "My App"
    cfg.AppEnv = config.EnvDevelopment
    cfg.AppKey = os.Getenv("APP_KEY")
    cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

    mux := http.NewServeMux()
    err = iridium.NewApp(cfg).
        RegisterPanels(panels.NewAdminPanel(mux)).
        Serve(mux)
    if err != nil {
        log.Fatal(err)
    }
}
```

:::tip
`gorm.io/driver/sqlite` needs a C compiler (cgo). Without one, use a pure Go SQLite driver, Postgres, or MySQL.
:::

Generate the two required keys, then run:

```sh
export APP_KEY=$(openssl rand -base64 64 | tr -d '\n')
export APP_ENCRYPTION_KEY=$(openssl rand -base64 32)
go mod tidy
go run .
```

Open `http://localhost:3333/admin` and pick **Appointments** in the sidebar.

:::warning
The panel has no login yet. Add [authentication](../../authentication/index.md) before exposing it to a network.
:::

## Next steps
* Read the [core concepts](../concepts.md) to see how the generated files fit together
* Add more [form fields](../../forms/components/fields/index.md) and [validation](../../forms/validation.md)
* Add [filters](../../tables/filters/index.md) and [actions](../../tables/actions/index.md) to your table
* Read our [best practices](../best_practices.md) for organizing a larger application
* Speed up builds by [pruning unused helpers](../code_gen.md#pruning-unused-helpers)
