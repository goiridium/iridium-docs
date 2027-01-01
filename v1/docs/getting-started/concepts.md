# Core Concepts
A handful of ideas show up on nearly every page of these docs, but they're only properly explained deep in the advanced sections. Here's the short version of each, so the rest of the docs read a little easier.

## Where things live
Everything hangs off a tree:

```sh
Panel                  # your admin area, e.g. /admin
├── Resource           # a set of pages for one model (list, create, edit, view)
│   ├── List page      # → a table: columns, filters, actions
│   └── Edit page      # → a form: fields, layouts
└── Custom page        # → your own templ content, widgets, actions
```

In Go, that looks like:

<<< @/sandbox/concepts/concepts.go#structure{go}

Panels hold resources and pages, pages hold forms, tables and widgets, and actions hang off just about all of them. See [panels](../panels/index.md) for the top of the tree.

## Generated aliases
Everything in Iridium is generic over your model, which gets verbose fast. We generate short aliases for you:

<<< @/sandbox/concepts/concepts.go#aliases{go}

Both lines build the exact same field. These docs use the aliases everywhere (`Form`, `Table`, `FormInput`, ...), along with [`Pair`](./code_gen.md#pair), the short name for an option's key and label.

Since those names are fixed, you can only generate aliases for **one model per package**. Give each resource its own package. See [code generation](./code_gen.md).

## Names are struct fields
The name you give a field or column is the name of the struct field it reads and writes:

<<< @/sandbox/concepts/concepts.go#names{go}

Names must match exactly (and the field must be exported). Indexes bind into slices, dots reach into [relationships](../forms/relationships.md) (`Car.Make`), and a name with no matching field is fine too: it's just not saved. See [naming components](../forms/index.md#naming-components).

## Drivers supply the data
Iridium doesn't care where your records live. A driver does: it lists, finds and saves records for one model, and you hand it to whatever needs data.

<<< @/sandbox/concepts/concepts.go#driver{go}

We ship a [GORM](../drivers/data/gorm.md) driver and a [slice](../drivers/data/slice.md) one, or you can [write your own](../drivers/data/custom.md). See [data drivers](../drivers/data/index.md).

## Built once, resolved per request
You build your forms, tables and pages once, when your app starts. That definition is a *resolvable*: a description of the component, holding plain values and callbacks. On each request, Iridium *resolves* it: runs your callbacks against that request and renders the result.

<<< @/sandbox/concepts/concepts.go#built-once{go}

So `accountForm()` runs once, but that `LabelFn` runs every time the form renders. If you're curious about the full journey (resolvable → concrete → view), see [overriding](../advanced/overriding/index.md#variants).

## `Label` vs `LabelFn`
Most options come in pairs: a static method (`Label`, `Required`, `Hidden`, ...) and an `Fn` version (`LabelFn`, `RequiredFn`, `HiddenFn`, ...) that takes a callback and decides per request. Here the email's label reads another field:

<<< @/sandbox/concepts/concepts.go#label-fn{go}

<IridiumDemo id="concepts-label-fn" />

*Type a name.*

`Fn` callbacks run on **every** render, live requests included. Keep them cheap and free of side effects: no database calls, no network. Do the heavy lifting in your form's actions instead, see [best practices](./best_practices.md#complex-customization-callbacks-are-a-code-smell).

Every `Fn` callback returns an error after its value (`LabelFn(func(ctx *ctxform.Field[T]) (string, error))`): a form field's and a form's, a table's, column's and filter's, a page's and resource's, a widget's and an action's alike, and every access check (`Authorize`). So a callback that can't decide, after a failed lookup say, can return the error instead of guessing. Iridium then fails the request rather than render or act on a made-up value: an htmx request shows the generic *Something went wrong* toast, a page load shows the error page, a table's or widget's route answers with the error, and the error is logged with the field and setter it came from (`Email.LabelFn: ...`). On a page with [widgets](../widgets/index.md#when-a-widget-fails), a widget whose callback fails shows an error in its own place, and the rest of the page is fine. An action whose `HiddenFn`, `DisabledFn` or `Authorize` fails runs nothing. A callback that returns `ctx.Halt(msg)`'s error halts a form with its message, as calling `Halt` does. Set [`ErrorReporter`](./global_config.md#error-reporter) to send these errors to your error tracker.

## One app, no globals
`iridium.NewApp(cfg)` returns your app and an error (a config it can't run with, such as a missing key). Everything Iridium keeps belongs to that app: its config, its SSE broker, its notification inbox, its panels. Nothing is kept in a package variable, so two apps (or two tests) can run in one program.

Each request carries its app: `ctx.Config()` (or `config.From(r.Context())` in a handler) is its config, and `sse.From(r.Context())` its broker. Code outside a request, such as a background job, keeps the app `NewApp` returned and uses `app.Broker()`, or `app.Context(ctx)` to send notifications and render with the app's settings.

## Contexts
Every callback gets a context: the current request, plus whatever it's working on. Which one depends on where the callback lives:

| Callback on a... | Context | Handy bits |
| --- | --- | --- |
| Form field (`LabelFn`, `AfterStateUpdated`, ...) | `*ctxform.Field[T]` | `Get`/`Set` other fields, `Operation`, `Record()` |
| Form hook (`Action`, `BeforeAction`, `FillModel`, ...) | `*ctxform.FormSubmit[T]` | `Model`, `Operation`, `Record()`, `State()`, `Halt(msg)` |
| Table (`TitleFn`, `PerPageFn`, `EmptyMessageFn`, ...) | `*ctxdriver.Table` | `TableRequest` (search, sorting, filters, page) |
| Column (`LabelFn`, `SortableFn`, ...) | `*ctxdriver.Column` | `TableRequest` (search, sorting, filters, page) |
| Cell (`StateFn`, `CellTooltipFn`, ...) | `*ctxdriver.TableCell[T]` | `Model` (the row), `Value` |
| Row action | `*ctxtable.TableRowAction[T]` | `Model` (the row), `RowIndex`, `RefreshTable()` |
| Bulk action | `*ctxtable.TableBulkAction[T]` | `Models` (the selected rows), `RefreshTable()` |
| Table header action | `*ctxtable.Table[T]` | `TableRequest` (the table as your user sees it: search, filters, sort, page), `RefreshTable()` |
| Page (`TitleFn`, `NavLabelFn`, ...) and page header actions | `*ctxpanel.PanelPage` | the request |
| Record page header action | `*ctxpanel.PanelPageRecord[T]` | `Model` (the page's record) |
| Panel header action | `*ctxaction.Action` | the request |
| Widget (`LabelFn`, ...) | `*ctxwidget.Widget` | the request |

All of them carry the request: `Request`, `Writer`, `User()`, `Param(name)`, plus helpers like `Redirect` and `Reload`.

<<< @/sandbox/concepts/concepts.go#contexts{go}

The model-aware ones are typed with your model, so `ctx.Model.Name` just works, no type assertions. When in doubt, [inspect your contexts](./best_practices.md#inspect-your-contexts): there's usually more on them than we've listed.

## Live re-rendering
Forms are rendered on the server, even while your users type. Mark a field `Live()` and every change sends a request: Iridium runs that field's `AfterStateUpdated` hook, re-renders the **whole** form (every `Fn` callback included), and morphs it into the page. That's how the email's label in the [demo above](#label-vs-labelfn) kept up with the name. See [reactivity](../forms/reactivity.md#live).
