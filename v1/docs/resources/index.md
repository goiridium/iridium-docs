# Resources
Resources group together the pages that work with a single kind of record, like the books in a shop or the users of your app.

A typical resource has `List`, `Create`, `View` & `Edit` pages, giving your users a place to perform traditional <Tooltip text="CRUD" tip="Create, Read, Update, Delete"/> operations.

## Pages
Resources themselves have no renderable content. A resource is an entry in your sidebar, a slug its pages live under (`/admin/books/...`), and the list of those pages.
The pages are regular [panel pages](../pages/index.md), so they can hold tables, forms, widgets and custom components. You can put any pages you like under a resource, you aren't required to have the traditional `CRUD` ones.

## Building a Resource
To build a resource:
1. Create a new directory/package to house your resource's files (see our [suggested project structure](../getting-started/best_practices.md#project-structure)).
2. Generate the type aliases for your model with [code gen](../getting-started/code_gen.md).
3. Define a table for the list page, and a form for the create, view & edit pages.
4. Build the resource, and register it with your [panel](../panels/index.md).

:::tip CLI
The [CLI](../getting-started/first_steps/cli.md) can scaffold a resource for you: `make:resource Book` writes the package `iridium/resources/book_resource`, with its `//go:generate` line, the four pages and the buttons between them, and an empty table (`ListTable`) and forms (`RecordForm`, and `Details` for the view page) to fill in. Its records live in memory, or in your database with `--driver gorm`. Run `go generate ./...` after it.
:::

### Type Generation
Put a `//go:generate` line at the top of your resource's file and run `go generate ./...` from your module's root:

```go
//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Book -source=models/book.go
package book_resource
```

Among many others, this generates `Resource`, `ListPage`, `CreatePage`, `ViewPage` & `EditPage`, plus `BookResource`, `BookTable` & `BookForm` type aliases. The [code gen](../getting-started/code_gen.md) page has the details.

### Table & Form
The list page shows a table, and here the create, view & edit pages share one form (the CLI's scaffold gives the view page its own `Details` form of display fields). Both read and write your records through a [driver](../drivers/data/index.md):

<<< @/sandbox/pages/resources.go#definitions{go}

### Example
Hand the table and form to the generated pages, and the pages to your resource:

<<< @/sandbox/pages/resources.go#resource{go}

Then register the resource with your panel's `PanelItems`:

<<< @/sandbox/pages/resources.go#register{go}

The resource's sidebar entry links to its first page the user may open (with `ListPage` first, that's `/books` itself), and its pages are listed beneath it. The record pages (view & edit) are left out of the sidebar, as they need a record to show.

For a sidebar with one line per resource, hide its pages with [`NavHidden`](../pages/common_methods.md#navigation), as the CLI's scaffold does, and give the list a button that opens the create page (see [below](#linking-the-pages)). The resource's entry is then a plain link, which stays marked while the user is on any of its pages.

## Generated Pages
The generated pages are shortcuts for the [panel page](../pages/index.md#panel-pages) constructors, preconfigured for each job. They're served beneath the resource's slug:

| Alias | Builds a | Route | Preconfigured with |
| --- | --- | --- | --- |
| `ListPage(table)` | `PanelTablePage` | `/books` | `Title("Book")`, `Description("List of Books")`, `ContentSize(enum.PageSize6Xl)` |
| `CreatePage(form)` | `PanelFormPage` | `/books/create` | `Title("Create Book")`, `Description("Define a new Book.")`, the create operation |
| `ViewPage(form)` | `PanelFormRecordPage` | `/books/{id}/view` | `Title("Book")`, `Description("View Book details.")`, the view operation, a disabled copy of your form, `TabHidden()` |
| `EditPage(form)` | `PanelFormRecordPage` | `/books/{id}/edit` | `Title("Edit Book")`, `Description("Edit this Book.")`, the edit operation, `TabHidden()` |

A form saves its record when submitted unless you give it an `Action` of its own, so the create and edit pages save without any extra setup. Each page takes its own copy of your form, so one form can build all three form pages. For a view page that reads better than a disabled form, give `ViewPage` a form of [display fields](../forms/components/display/index.md) instead. They're ordinary pages too: chain any [page method](../pages/common_methods.md) to change their titles, descriptions, header actions, widgets, and so on.

The record pages fill `{id}` from the URL, and load that record through their form's driver before rendering. An `{id}` that doesn't match a record answers with a 404.

## Linking the Pages
The generated pages don't link to each other on their own, that's up to you. A row click, and a couple of [header actions](../pages/common_methods.md#header-actions) do the trick:

<<< @/sandbox/pages/resources.go#linked{go}

<IridiumDemo id="p/resources-books/books" :min-height="520" />

*Click **New book** to add a book, a row to view it, then **Edit** to change it.*

* `ClickRecordPage(view)` opens the clicked row's record page. See [tables](../tables/index.md).
* A page's `URL(r, ...)` method builds that page's path within the panel (the form `ctx.Redirect` takes), taking any route values (like `{id}`) from the current request. Pass `routes.Set("id", 7)` (from `github.com/goiridium/iridium/core/routes`) to override one. It returns an error when a value the route needs is missing, and escapes every value, so a value can't change the shape of the path.
* `ctx.Redirect(url)` sends the browser there.
* `TitleFn` on a record page receives a `*ctxpanel.PanelPageRecord[T]`, with the loaded record in `ctx.Model`.
* `RecordAction` is the header action for record pages: its callback gets the same record context. It loads the record through the page's form driver, unless you pass it a driver of its own (`RecordAction(name, driver)`, or its `Driver`/`DriverFn`).

A form with an `Action` of its own replaces the default save, so the create page above saves the record itself, then returns to the list.

:::info Record parameter
`PanelFormRecordPage` routes are `/{id}/<name>` by default. Use `RecordParam("book")` to rename the parameter (`/{book}/edit`), and `Route(...)` for an entirely different pattern. See [nested record pages](../pages/common_methods.md#nested-pages).
:::

## Navigation
A resource is a sidebar entry. You can configure it with:

* `NavLabel`: the text shown. Defaults to the resource's name.
* `NavIcon`: an icon from `github.com/goiridium/iridium-icons/icon/icons` (e.g. `icons.BookOpen`). Without one, the entry shows the first letter of its name in the icon's place.
* `NavGroup`: puts the resource under a heading in the sidebar, with the other entries of that group.
* `NavOrder`: the resource's position among its siblings, lower first.
* `NavTooltip`: a tooltip shown when hovering the entry.
* `NavHidden` / `NavVisible`: hides the resource from the sidebar (its pages are still served), or shows it again.

Each has an `Fn` variant, resolved every time the sidebar is rendered, which receives a `*ctxpanel.PanelPage`: `NavLabelFn`, `NavIconFn`, `NavGroupFn`, `NavOrderFn`, `NavTooltipFn`, `NavHiddenFn` & `NavVisibleFn`.

<<< @/sandbox/pages/resources.go#nav{go}

<IridiumDemo id="p/resources-nav/books" :min-height="520" />

There's no navigation badge yet: `NavLabelFn` above puts a count in the label instead.

:::info Navigation order
Entries are shown in the order you register them, the pages beneath a resource too. `NavOrder` moves one: entries without one count as `1000`, lower numbers come first. See [panels](../panels/index.md#navigation-groups-ordering) for ordering the groups themselves.
:::

### Slug
A resource's URL segment comes from its name: `Resource("Staff picks")` is served at `/staff-picks/...`. `Slug("picks")` changes it, which keeps your URLs stable if you later rename the resource.

## Driver
A resource doesn't take a driver: the list page reads through its table's driver, and the form pages through their form's. Give your table and form a driver, as above (or a `DriverFn` on each, to pick the driver per request).

## Custom Pages
`Pages` takes any panel page, so a resource can hold more than CRUD pages: a [custom page](../pages/custom.md) (here, the report from that page), a second table, a settings form, ... Each is served beneath the resource's slug, and listed beneath it in the sidebar.

<<< @/sandbox/pages/resources.go#custom-subpage{go}
