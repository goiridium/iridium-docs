# Scaffolding your app
Iridium ships a small CLI that writes the boilerplate for a panel and its resources. Run it straight from the module; there's nothing extra to install.

:::info
The CLI is a starting point, not a requirement. Everything it writes is plain Go you could type yourself, and the [manual guide](./manual.md) walks through the same pieces one at a time.
:::

Run every command below from your module's root (the directory holding `go.mod`), after [installing Iridium](../install.md).

## 1. Create a panel
```sh
go run github.com/goiridium/iridium/cmd/iridium init
```

`init` writes `iridium/panels/admin_panel.go`: an admin panel served under `/admin`, with a starter dashboard and the recommended middleware already mounted. Pass a path to put it somewhere other than `./iridium`, e.g. `init internal/admin`.

`init` won't overwrite an existing `admin_panel.go`.

On Iridium's `main` branch (not in a release yet), `init` also writes the [agent guide](#the-agent-guide), `AGENTS.md` and `CLAUDE.md`, at the root of your module. Pass `--agents=false` to leave them out.

## 2. Create a resource
A [resource](../../resources/index.md) is a set of pages (list, view, create, and edit) for a single model. Point the CLI at a model struct:

```sh
go run github.com/goiridium/iridium/cmd/iridium make:resource Appointment ./models/appointment.go appointments
```

| Argument | Default | Meaning |
| --- | --- | --- |
| `ModelName` | *(required)* | The exported struct to build the resource for |
| `ModelPath` | `./models/<modelname>.go` | The Go file that declares the struct |
| `ResourceName` | the model name in lower case | The resource's directory and package name (lower case letters, digits, and underscores) |

The files are written to `iridium/resources/<ResourceName>_resource/`:

```sh
iridium/resources/appointments_resource/
├── resource.go # The resource, its list page, table, and form
├── view.go     # Read-only page for one record
├── create.go   # Page that creates a record
└── edit.go     # Page that edits a record
```

The table and form start out empty. Add columns to `Table` and fields to `Form` in `resource.go` (see [tables](../../tables/index.md) and [forms](../../forms/index.md)).

`view.go` also holds a `Details` form, which the view page shows: add [display fields](../../forms/components/display/index.md) to it.

Running `make:resource` a second time for the same resource fails rather than overwriting your edits. Pass `--force` to replace the files.

:::warning
The model can't live in `package main`, because the resource has to import it. Move it to its own package (e.g. `models`) first.
:::

## 3. Register the resource
The generated resource takes the [driver](../../drivers/data/index.md) that stores your records. Open `iridium/panels/admin_panel.go` and add it to `PanelItems`:

```go
PanelItems(
    example.GetDefaultDashboard(),
    appointments_resource.AppointmentResource(gormdriver.New[models.Appointment]()),
).
```

The example above uses the [GORM driver](../../drivers/data/gorm.md). For an in-memory slice, see step 4 of the [manual guide](./manual.md#_4-create-a-driver).

## 4. Serve the panel
The CLI doesn't touch your `main.go`. Build the app and serve the panel from there, as shown in step 9 of the [manual guide](./manual.md#_9-launch-your-application).

## The agent guide
On Iridium's `main` branch (not in a release yet), `make:agents` writes Iridium's guide for coding agents into your app:

```sh
go run github.com/goiridium/iridium/cmd/iridium make:agents
```

It writes two files at the root of your module (the directory holding `go.mod`, at or above the path you pass; the current directory by default):

* `AGENTS.md`: the guide for the Iridium version your `go.mod` names, headed with that version.
* `CLAUDE.md`: the line `@AGENTS.md`, so Claude Code reads the same guide.

A file that already exists is left alone, since it may hold your own instructions. The command says so, and tells you when an existing `CLAUDE.md` doesn't import `AGENTS.md`. Pass `--force` to overwrite both, e.g. after upgrading Iridium. See [Building with agents](./agents.md).

## Next steps
Read the [core concepts](../concepts.md) to see how the generated files fit together.
