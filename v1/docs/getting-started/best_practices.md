# Best Practices for Iridium
These are recommendations for working with and organizing an Iridium-based application. 

[Want to contribute your recommendations?](https://github.com/goiridium/iridium-docs/tree/main/v1/docs/getting-started/best_practices.md)

## Inspect your contexts
Frequently when using a callback like `AfterStateUpdated` or something as simple as `LabelFn` you want to use some additional
information to set or control the behavior of the component. We make a concerted effort to document here what data and methods 
are available to you in your contexts, but sometimes we miss things. 

We highly encourage you to inspect the contexts of your components to see what data and methods are available to you. Digging a little 
beyond Iridium's surface yourself can help you understand how to create your application in a more efficient way.

## Use `.templ` files
If you choose to create your own custom components for Iridium, we highly recommend creating dedicated `.templ` files for organization.

You are able to inline your custom components using templ, but this is bad for maintainability and readability.

## Complex Customization Callbacks are a code smell
Iridium continually reuses the `Fn` variants through the application. `LabelFn`, `RequiredFn`, etc., just to name a few. These are customization callbacks
that allow you to mutate behaviour. 

*These callbacks should be simple and idempotent.*

In the case of a form, for example, these methods are rerun per render (like on live requests) meaning if you perform heavy, or I/O intensive operations here
like reading from a DB, network calls, large processing, etc. you will be re-running these costly operations each time the form re-renders. Even worse, if somehow
running these methods produce side-effects that then influence the results of future operations, you've now created bugs that
can be hard to track down.

Large operations should be placed in a Form's action(s) callback(s) instead, and/or their results cached, to avoid abusing resources and/or slowing down your application's
performance.


## Escape user content in templ files
A *very* common oversight when developing your own custom `.templ` files with `Alpine.js` is misunderstanding what HTML content is escaped by `templ` and what is not.

Templ's HTML escaping does not protect you when manually creating JS strings and injecting them for use with Alpine.

```go
// BAD!
templ BadComponent(userValue string) {
    <div x-init={"{ value: '" + userValue + "' }"}></div>
}
```

That `userValue` is not escaped, so if you source its value from your users, and they provide the string : `' + alert(document.cookie) + '` you just got yourself pwned.

```go
// SAFE - user input passed through json.Marshal
templ GoodComponent(userValue string) {
    {{
        valueJSON, _ := json.Marshal(userValue)
        value := string(valueJSON)

        // Or using templ's method
        value, _ = templ.JSONString(userValue)
    }}
    <div x-init={ fmt.Sprintf("{ value: %s }", value) }></div>
}
```
*Always json encode your user values if they will be evaluated by Alpine! See more [here](https://templ.guide/security/injection-attacks)*.

Note: this protects against JS injection in x-data, x-on, etc. contexts, but is not sufficient if the value is later rendered as HTML via x-html. In that case, sanitize with [DOMPurify](https://github.com/cure53/DOMPurify) before rendering, or better yet, avoid x-html with user sourced content entirely. 

## Project structure
It's recommended to group together your Iridium specific files into one general section in your application.

Here is an example of how to organize your Iridium project. The CLI's `init` and `make:resource` write this layout, and [AGENTS.md](./first_steps/agents.md) describes the same one to coding agents.
```sh
my-app/
├── main.go                       # config; registers the panels
├── models/                       # your structs
└── iridium/
    ├── panels/
    │   ├── admin_panel.go        # NewAdminPanel: your administrator panel
    │   └── user_panel.go         # one file per panel
    ├── access/
    │   └── access.go             # CanAccess checks your pages share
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
    └── overrides/                # view and resolver overrides, custom templ components
```

Each package holds one model's aliases, so give every resource and page its own package rather than grouping several in one. Two models' aliases in one package clash (both have a `Form`, a `Table`, ...).

## Reading List
We're compiling a list of articles and blog posts that we think are relevant to Iridium and which we encourage users to read:
* [Hypermedia-Driven Applications](https://htmx.org/essays/hypermedia-driven-applications/) - Carson Gross, 2022
* [Web Security Basics (with htmx)](https://htmx.org/essays/web-security-basics-with-htmx/) - Alexander Petros, 2024
