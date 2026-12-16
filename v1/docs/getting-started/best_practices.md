# Best Practices for Iridium
These are recommendations for working with and organizing an Iridium-based application.

[Want to contribute your recommendations?](https://github.com/goiridium/iridium-docs/tree/main/v1/docs/getting-started/best_practices.md)

## Inspect your contexts
Frequently when using a callback like `AfterStateUpdated` or something as simple as `LabelFn` you want to use some additional
information to set or control the behaviour of the component. We make a concerted effort to document here what data and methods 
are available to you in your contexts, but sometimes we miss things. 

We highly encourage you to inspect the contexts of your components to see what data and methods are available to you. Digging a little 
beyond Iridium's surface yourself can help you understand how to create your application in a more efficient way.

## Use `.templ` files
If you choose to create your own custom components for Iridium, we highly recommend creating dedicated `.templ` files for organization.

You are able to inline your custom components using templ, but this is bad for maintainability and readability.

## Complex customization callbacks are a code smell
Iridium uses `Fn` variants throughout its API (`LabelFn`, `RequiredFn`, and many more). These customization callbacks
let you change a component's behaviour per request.

*These callbacks should be simple and idempotent.*

In the case of a form, for example, these methods are rerun on every render (including live requests), so if you perform heavy or I/O-intensive operations here,
like reading from a database, making network calls or processing large amounts of data, you will re-run these costly operations each time the form re-renders. Worse, if
these methods produce side effects that influence the results of future operations, you've created bugs that
can be hard to track down.

Put large operations in your form's action callbacks instead, or cache their results, so they don't waste resources or slow down your application.


## Escape user content in templ files
A common oversight when developing your own custom `.templ` files with `Alpine.js` is misunderstanding what HTML content is escaped by `templ` and what is not.

Templ's HTML escaping does not protect you when manually creating JS strings and injecting them for use with Alpine.

```go
// UNSAFE - user input concatenated into a JS string
templ BadComponent(userValue string) {
    <div x-data={"{ value: '" + userValue + "' }"}></div>
}
```

Templ escapes that `userValue` for HTML, not for JavaScript, so if you source its value from your users, and they provide the string `' + alert(document.cookie) + '`, their script runs in your other users' browsers.

```go
// SAFE - user input passed through json.Marshal
templ GoodComponent(userValue string) {
    {{
        valueJSON, _ := json.Marshal(userValue)
        value := string(valueJSON)

        // Or using templ's method
        value, _ = templ.JSONString(userValue)
    }}
    <div x-data={ fmt.Sprintf("{ value: %s }", value) }></div>
}
```
*Always JSON-encode user values that Alpine will evaluate. See more [here](https://templ.guide/security/injection-attacks)*.

The same encoding works in [CSP mode](./global_config.md#csp-mode), which reads the `\u0026`-style escapes `json.Marshal` and `templ.JSONString` write for `&`, `<` and `>`; `csp.AlpineJSON` writes those characters as they are.

Note: this protects against JS injection in `x-data`, `x-on`, etc., but is not sufficient if the value is later rendered as HTML via `x-html`. In that case, sanitize it with [DOMPurify](https://github.com/cure53/DOMPurify) before rendering, or better yet, avoid `x-html` with user-sourced content entirely.

## Project structure
We recommend keeping your Iridium-specific files together in one section of your application.

Here is an example of how to organize your Iridium project. The CLI's `init` and `make:resource` follow this layout, and [AGENTS.md](./first_steps/agents.md) describes the same one to coding agents.
```sh
my-app/
├── main.go                       # config; registers the panels
├── models/                       # your structs
└── iridium/
    ├── panels/
    │   ├── admin_panel.go        # NewAdminPanel: your administrator panel
    │   └── user_panel.go         # one file per panel
    ├── access/
    │   └── access.go             # Authorize checks your pages share
    ├── resources/                # one package per resource
    │   ├── users_resource/
    │   │   ├── resource.go       # the resource, its table and form, and its go:generate line
    │   │   ├── resource_iridium.go # generated aliases
    │   │   ├── view.go
    │   │   ├── create.go
    │   │   └── edit.go
    │   └── appointments_resource/
    ├── pages/                    # one package per custom page
    │   └── reports/
    ├── widgets/                  # widgets several pages share
    └── views/                    # custom templ components, view and resolver overrides
```

Each package holds one model's aliases, so give every resource and page its own package rather than grouping several in one. Two models' aliases in one package clash (both have a `Form`, a `Table`, ...).

## Reading list
We're compiling a list of articles and blog posts that we think are relevant to Iridium and which we encourage users to read:
* [Hypermedia-Driven Applications](https://htmx.org/essays/hypermedia-driven-applications/) - Carson Gross, 2022
* [Web Security Basics (with htmx)](https://htmx.org/essays/web-security-basics-with-htmx/) - Alexander Petros, 2024
