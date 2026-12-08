# Scaffolding your app
Iridium ships a small CLI that writes the boilerplate for a panel and its resources. It's part of the Iridium module, so you add it to your app as a [Go tool](https://go.dev/doc/modules/managing-dependencies#tools) at the same version as the library.

In this guide we'll scaffold an admin panel with list, view, create, and edit pages for an `Appointment`, stored in SQLite through the [GORM driver](../../drivers/data/gorm.md).

:::info
The CLI is a starting point, not a requirement. Everything it writes is plain Go you could type yourself, and the [manual guide](./manual.md) builds the same app one piece at a time.
:::

Run every command below from your module's root (the directory holding `go.mod`), after [installing Iridium](../install.md).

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
The examples assume your module is called `my-app` (`go mod init my-app`). If yours is named something else, check the `module` line of your `go.mod` and use that path in place of `my-app` in every import below, including those in `main.go`. Go doesn't resolve imports by folder name: a leftover `my-app/...` import fails with `package my-app/... is not in std`.
:::

## 1. Add the CLI
```sh
go get -tool github.com/goiridium/iridium/cmd/iridium
```

This records the CLI in your `go.mod` (a `tool` line) along with the few packages only it needs, so `go mod tidy` keeps them and the CLI always matches your Iridium version. Run it with `go tool iridium`.

## 2. Create a panel
```sh
go tool iridium init
```

`init` writes `iridium/panels/admin_panel.go`: a `NewAdminPanel` function returning an admin panel served under `/admin`, with a starter dashboard and the recommended middleware already mounted. The lines that add a login page and require users to sign in are there too, commented out until you have a user type (see [authentication](../../authentication/index.md)). It writes no `main.go` or models, and doesn't run `go mod init`. Pass a path to put it somewhere other than `./iridium`, e.g. `init internal/admin`, and give `make:resource` the same path with `--dir internal/admin`. It won't overwrite an existing `admin_panel.go`, and checks for one before asking anything.

`init` also asks whether to write the [agent guide](#the-agent-guide), `AGENTS.md` and `CLAUDE.md`, at the root of your module, keeping any you already have as `make:agents` does. The answer defaults to yes, also when there's no terminal to ask in. Pass `--agents=true` or `--agents=false` to answer without being asked.

## 3. Create a model
The CLI builds a resource from a struct, so write one first. It can't live in `package main`, because the resource has to import it:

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
A [resource](../../resources/index.md) is a set of pages (list, view, create, and edit) for a single model. Point the CLI at your struct, then generate its helpers:

```sh
go tool iridium make:resource Appointment ./models/appointment.go appointments
go generate ./...
go mod tidy
```

| Argument | Default | Meaning |
| --- | --- | --- |
| `ModelName` | *(required)* | The exported struct to build the resource for |
| `ModelPath` | `./models/<modelname>.go` | The Go file that declares the struct |
| `ResourceName` | the model name in lower case | The resource's name: its directory and package are this name followed by `_resource` (lower case letters, digits, and underscores) |

`make:resource` writes `iridium/resources/appointments_resource/`, and `go generate` reads the `//go:generate` line at the top of its `resource.go` to write `resource_iridium.go`: short, typed [helpers](../code_gen.md) for your model, like `TextColumn("Name")` and `FormInput("Name")`. Rerun `go generate ./...` whenever you update Iridium, and never edit that file by hand.

`go mod tidy` then adds the modules your new code imports through Iridium (templ, its icons, and a few others) to `go.mod` and `go.sum`. `go get` added only what Iridium's top package needs, so until you tidy, builds and your editor report `missing go.sum entry` for each of them. Don't reach for `go get -u` to fix these: it upgrades every dependency past the versions Iridium was tested with. Run `go mod tidy` again whenever you add an import.

The scaffold has a function for each piece:

| Function | File | What it is |
| --- | --- | --- |
| `New(d)` | `resource.go` | The resource. It takes the [driver](../../drivers/data/index.md) that stores your records and wires the pages together |
| `ListTable(d)` | `resource.go` | The list page's table. Clicking a row opens the record's view page |
| `RecordForm(d)` | `resource.go` | The form the create and edit pages share |
| `Details(d)` | `view.go` | What the view page shows |
| `EditButton(edit)` | `edit.go` | The view page's **Edit** button, which opens the edit page |

The pages themselves are `List` (in `resource.go`) and `View`, `Create` and `Edit` (each in its own file). You'll mostly edit the functions in the table above.

Running `make:resource` a second time for the same resource fails rather than overwriting your edits. Pass `--force` to replace the files.

## 5. Fill in the table and forms
The table and forms start out empty. Add a column for each field to list, and a field for each one to edit, in `resource.go`:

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

Then what the view page shows, in `view.go`. [Display fields](../../forms/components/display/index.md) show a value and are never saved:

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
Open `iridium/panels/admin_panel.go` and add the resource to `PanelItems`, with a GORM driver for your model:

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
The CLI doesn't touch your `main.go`. Open your database and hand it to the GORM driver with `SetGlobalDB` **before** you build the panel, since `gormdriver.New` needs it. Then serve the panel. This guide uses SQLite; any database [GORM supports](../../drivers/data/gorm.md) works the same way.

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
`gorm.io/driver/sqlite` uses cgo, so it needs a C compiler. Without one, use a pure Go SQLite driver for GORM, or point GORM at Postgres or MySQL instead.
:::

Iridium signs and encrypts its session cookies, so it refuses to start without an `AppKey` and an `AppEncryptionKey`. Generate them once, then run your app:

```sh
export APP_KEY=$(openssl rand -base64 64 | tr -d '\n')
export APP_ENCRYPTION_KEY=$(openssl rand -base64 32)
go mod tidy
go run .
```

Visit `http://localhost:3333/admin` and pick **Appointments** in the sidebar. Add an appointment from **Create**, click its row to view it, then use **Edit** to change it. See [Configuration](../global_config.md) for the keys and the other settings.

Once your tables and forms are written, `go tool iridium prune:aliases ./iridium/...` removes the generated helpers you don't use, which speeds up builds considerably. A pruned helper no longer exists, so run `go generate ./...` to get them all back before you add more fields. See [pruning unused helpers](../code_gen.md#pruning-unused-helpers).

This panel has no login yet: anyone who can reach `/admin` can use it. Add [authentication](../../authentication/index.md) before exposing it to a network.

## The agent guide
`make:agents` writes Iridium's guide for coding agents into your app:

```sh
go tool iridium make:agents
```

It writes two files at the root of your module (the directory holding `go.mod`, at or above the path you pass; the current directory by default):

* `AGENTS.md`: the guide for the Iridium version your `go.mod` names, headed with that version.
* `CLAUDE.md`: imports that guide with the line `@AGENTS.md`, so Claude Code reads it too.

An `AGENTS.md` or `CLAUDE.md` you already have is kept, since it may hold your own instructions. The guide goes into `iridium_agents.md` (and `iridium_claude.md`) beside it instead, and the command tells you to point your file at it. Pass `--force` to overwrite both, e.g. after upgrading Iridium. See [Building with agents](./agents.md).

## Next steps
* Read the [core concepts](../concepts.md) to see how the generated files fit together
* Add more [form fields](../../forms/components/fields/index.md) and [validation](../../forms/validation.md)
* Add [filters](../../tables/filters/index.md) and [actions](../../tables/actions/index.md) to your table
* Read our [best practices](../best_practices.md) for organizing a larger application
