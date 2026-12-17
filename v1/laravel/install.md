# Install

## Requirements
* A [Laravel for Go](https://github.com/laravel/go-framework) app on `go.laravel.com` v0.4.0 or newer
* Iridium v0.4.0-alpha.2 or newer, which `go get` brings in with the plugin

## With the installer
```sh
go get github.com/goiridium/iridium-laravel
go run github.com/goiridium/iridium-laravel/cmd/iridium-laravel install
go mod tidy
laravel iridium:make-resource Post
laravel serve   # then open /admin
```

`install`:
* writes an admin panel at `/admin`, in `iridium/panels`, with a user menu to log out;
* adds the plugin to `bootstrap/app.go`, editing its syntax tree rather than its text;
* adds the `iridium-admin-panels` agent skill to `.agents/skills/` and `AGENTS.md`, so a coding agent knows how to build on the panels.

When `models.User` is a Laravel user (it has `auth.Authenticatable`'s methods), the panel signs users in with Laravel's session. The installer leaves files that already exist alone; `--force` writes them again.

`iridium:make-resource Post` writes `iridium/resources/post_resource`, a table, forms and pages on [`laraveldriver`](./models.md). It adds the resource to the admin panel's items and runs `go generate` for the typed helpers Iridium's alias generator writes (`TextColumn("Title")`, `FormInput("Title")`, ...). `--no-generate` leaves that step to you.

The table, forms and view page start with the model's fields:
* strings and numbers are inputs, and bools are switches;
* times, keys and pointers are shown but not edited;
* slices, relations, `json:"-"` fields and fields named like secrets (`Password`, `Token`, `Secret`) are left out.

Saving a new record goes back to the table, and saving an edit goes to the record's page. It's a starting point: change the columns and fields in `resource.go`, and [gate it with a policy](./authorization.md).

## By hand
The plugin is a Laravel package. Give `New` a function that builds your Iridium app:

```go
// iridium/panels/app.go
func NewAdminApp(mux *http.ServeMux, cfg *config.IridiumConfig) (*iridium.IridiumApp, error) {
	app, err := iridium.NewApp(cfg)
	if err != nil {
		return nil, err
	}
	return app.RegisterPanels(NewAdminPanel(mux)), nil
}
```

The panel itself is an ordinary Iridium panel (see [Panels](../docs/panels/index.md)):

```go
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	p := panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(post_resource.New(laraveldriver.New[models.Post]())).
		Middleware(middleware.Recovery, middleware.SecurityHeaders, middleware.CSRF).
		PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPages)

	p.AuthMiddleware(middleware.RequireUserAccount)
	return p
}
```

Then list the plugin in `bootstrap/app.go`:

```go
var admin = iridiumlaravel.New(panels.NewAdminApp).SignInWithLaravel[models.User]()

func Options() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
		},
		// ...
		Packages: []laravel.Package{admin},
	}
}
```

You don't set `AppKey`, `AppEncryptionKey`, the environment or storage paths yourself: the plugin fills in the settings you left at their defaults from Laravel's. See [How it works](./how-it-works.md#building).

## Plugin options
Each option returns the plugin, so they chain:

| Option | Does |
|---|---|
| `SignInWithLaravel[U](...)` | The panels' user is Laravel's signed-in user. [Signing in](./sign-in.md) |
| `Users(users)` | Iridium's own sign-in and sessions, against Laravel's users. [Signing in](./sign-in.md#iridium-sessions-for-laravel-users) |
| `InGroup(iridiumlaravel.Web)` | Mount in Laravel's `Web` group. [Route groups](./how-it-works.md#route-groups) |
| `Without(middleware...)` | Skip some of the `Web` group's middleware |
| `Favicon()` | Serve Iridium's `/favicon.ico` instead of Laravel's |
| `WithGORM(...)` | Open a GORM pool for panels still on Iridium's `gormdriver`. [Models](./models.md#panels-on-gorm) |
| `RelayDatabase()` | Carry live updates between processes. [Live updates](./live-updates.md#across-processes) |
| `Notifications()` | Give the panels an inbox. [Notifications](./notifications.md) |

`RelayDatabase()` and `Notifications()` each keep a table in your app's database. Run `laravel migrate` after adding one.

## Upgrading
After upgrading the plugin, bring its tables up to date, and write the agent skill again without touching anything else:
```sh
laravel migrate
laravel iridium:install --skill
```

## Run the demo
```sh
git clone https://github.com/goiridium/iridium-laravel
cd iridium-laravel/demo
cp .env.example .env
go build . && ./app key:generate
# in .env: DATABASE_URL=sqlite:storage/database.sqlite, SERVER_PORT=8410
./app migrate && ./app db:seed && ./app serve
./app queue:work   # in another terminal: runs the queued jobs; the seeded ones for draft posts fail
```

Open `http://localhost:8410/admin` and sign in as `test@example.com` (an admin) or `author@example.com`, password `password`. The admin also sees the [failed jobs and workflow runs](./queues.md), with the seeded jobs that failed.
