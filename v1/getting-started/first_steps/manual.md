# Building your first Iridium application (manually)

## 1. Create a new Iridium package
Create a new go package in your application to store your iridium files
```sh
mkdir iridium
```

### Create your first panel
*See more on panels [here](../../panels/index.md)*

```sh
# in root directory.
# Create a new panel directory & admin_panel go file
mkdir iridium/panels
touch iridium/panels/admin_panel.go
```

Create a basic adminstrator panel

```go
// admin_panel.go

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
            /* Will register your first resource here */
        ).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
			middleware.ErrorPages,
		)
}
```

## 2. Create a resource
Create a resources directory
```sh
# in root directory.
mkdir iridium/resources/
```


