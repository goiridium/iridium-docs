---
footer: true
layout: doc
---
# Introducing Iridium

Iridium is a <Tooltip text="server-side rendered" tip="<a href='https://developer.mozilla.org/en-US/docs/Glossary/SSR' target='_'>Server Side Rendered</a>: your Go code builds the HTML."/>, <Tooltip text="hypermedia-driven" tip="<a href='https://htmx.org/essays/hateoas/' target='_'>Hypermedia as the engine of application state.</a> The server sends HTML, not JSON, and HTMX swaps it into the page. Some complex state still lives client side in Alpine.js."/>
UI framework for building admin panels in [Go](https://go.dev/). Built with [HTMX](https://htmx.org/), [Alpine.js](https://alpinejs.dev/), & styled like [Shadcn](https://ui.shadcn.com/).

It lets you get resources, forms, tables, widgets, etc. up and running quickly so you, the backend loving Gopher, can stay in the backend yet still produce a quality interface.

::: warning Iridium is in alpha
APIs are subject to change between releases, and stabilization is an ongoing process. See [Versions & Upgrading](./versions.md) for what changed in each release.

Join us on [GitHub Discussions](https://github.com/goiridium/iridium/discussions) to get involved!
:::

## A quick look
Here's a complete resource for a `Book` struct: a table to list your books, a form to create, view & edit them, and the pages that use both. That's all the UI code there is.

<<< @/sandbox/pages/resources.go#definitions{go}

<<< @/sandbox/pages/resources.go#resource{go}

Register it with a panel, and you have a working admin panel:

<<< @/sandbox/pages/resources.go#register{go}

<IridiumDemo id="p/intro-books/books/list" :min-height="520" />

*Go ahead, add a book. That's real Iridium, compiled to WebAssembly and running in your browser, like every example in these docs.* The [manual guide](./first_steps/manual.md) builds one of these from scratch.

## Is Iridium right for you?
### Who it's for
Iridium is a package to develop admin panels rapidly that perform well & look good. It's ultimately intended for solo Go developers, small teams, and larger teams who:
* need straightforward admin panels built quickly,
* would prefer to keep the entire stack in Go, and avoid writing their UIs in another JS framework,
* are comfortable with some basics around server-side rendering.

Iridium's goal is to give you intelligent defaults and options for 95% of your admin panel's UI requirements, and a smooth experience extending or overriding that last 5%.

### Who it isn't for
Iridium is not intended, nor is it recommended, as a general UI framework. For larger teams with dedicated front-end devs experienced with an SPA framework, or teams who need maximal flexibility for the future, Iridium is likely not a good fit – and that's okay!

### Just how much of a `Framework` is this?
Iridium is **not** a batteries-included, general application framework. We only take control of a section of your `net/http` router to display pages and handle requests. The rest of the application
is built from your choices.

_In other words:_

***We don't***:
* Enforce a particular ORM, database, logger, migration style, or router for your application
* Require additional build steps
* Take full control of your router
* Have hidden, massive internal dependencies

***We do***:
* Take control of sections of your `net/http` router, specifically the routes under, say, `/admin` where your panel lives
* Require the use of [templ](https://templ.guide/) _when extending or overriding Iridium's components_
* Encourage the use of HTMX, Alpine, and Tailwind when customizing Iridium

*Internally Iridium only uses `net/http` which makes integration with your preferred router easier*

### Buying in
Iridium isn't perfect (and is still in alpha). Even in its final state, it will have shortcomings you should think carefully about before investing your time and energy.

Iridium has many different paths to customize itself:
1. [CSS overriding](../customization/themes.md)
2. [Attributes](../advanced/attributes.md)
3. [View & Resolver overriding](../advanced/overriding/index.md)
4. Using [custom pages](../pages/custom.md) with our [static components](../customization/using_our_components.md)

That flexibility gives you a lot of power to account for unforeseen and unsupported functionality in Iridium while still reaping the benefits of rapid development. However, a lot of devs do not like working with admin builders or UI frameworks because ultimately you need to buy into our way of doing things.

That "buy-in" takes your time and effort. We feel that within the bounds of Iridium's intended use case (admin panels) that commitment is worth the time saving you'll experience, but that is not always true, particularly if your app's requirements may vary widely in the future into areas Iridium does not have native support.

### Trade-offs
* **Binary sizes:** Iridium relies heavily on generics to provide type-safe callbacks, forms, tables, etc. This increases the safety of your application by relying more on compile-time checks for correctness, and speeds up your development, but it is not a free lunch: generics can inflate the size of your final binary. If your Go binary needs
to be as small as possible, or you are particularly attuned to binary sizes, Iridium may grow it beyond what you find acceptable. Experiment with a few pages, and strip debug information from your builds (`go build -ldflags="-s -w"`), to see what its impact could be.
* **Network round trips:** Iridium renders on the server, so live form fields, filters, table pages, etc. are requests to your app. On a reasonably fast connection that feels instant, but on a slow one your users will notice. See [reactivity](../forms/reactivity.md#drawbacks).

### Before committing
You should scan our documentation first and ideally run our [demo](https://github.com/goiridium/iridium-demo) locally or build your own MVP. Most features in these docs come with a live example, so you can try them before you install anything. Imagine features Iridium does not have that may be asked of you or your team, and explore our customization and overriding sections to see how you can bend Iridium to your will.

You'll end up with three likely conclusions:
:::details Iridium fits what I need, and I feel confident that I can override it for any edge case features I need.
Great! Get to work then :)
:::
:::details Iridium could work, but doesn't have enough native features today to commit
This is likely a common conclusion, particularly in Iridium's alpha phases. Still need an admin panel builder? See our [alternatives](#alternatives) section!

Just one (or a couple) things holding you back? Feel free to start a thread in [GitHub Discussions](https://github.com/goiridium/iridium/discussions) and share what you need!
:::
:::details Iridium doesn't work for me or my team.
That is totally cool! Thanks for considering it!

Iridium is MIT-licensed, so if there are sections you'd like to take for your project, feel free to grab any (just include our license). Here is our [GitHub](https://github.com/goiridium/iridium).
:::

### Alternatives
Iridium is still in alpha, so it may not be the right fit for your production application today. <Tooltip tip="Hey! <a href='/v1/docs/contributing'>Contributions</a> are welcome to push it there!" type="bulb"> </Tooltip>

* Comfortable with some Laravel and need an excellent admin panel builder?
  * 💡 [FilamentPHP](https://filamentphp.com)
* Want to build everything yourself?
  * Our style sheets are forked from the lovely [BasecoatUI](https://basecoatui.com)
  * We forked some prebuilt Tailwind + Alpine components from the awesome [PinesUI](https://devdojo.com/pines)

## About the project
### Will Iridium continue to be maintained?
Iridium is in use today for industrial broadcast software, meaning maintenance of Iridium will continue for many years to come.
As the creator, I hope to see new contributors bringing their own ideas and expanding the library beyond where I've taken it,
but even if no community forms or I had chosen to keep this closed-source, Iridium will receive regular updates and bug fixes.

### How is A.I. used in this project?
A.I. was and continues to be used as a development aid for Iridium by its creator, however it would be wrong to classify this project as "vibe-coded". It very much
is the work of a single human over the course of a year who was assisted by A.I., rather than a project made by A.I. at the direction/assistance of a human.

Certain sections involved much more A.I. use, like stylesheets, while others like the architecture, the common user API design, and the feature set leaned much heavier into hand-coded. A.I. was also used as one step in code review in an attempt to catch issues early.

A.I. involvement in codebases is an evolving, complicated, and controversial topic, but we would be remiss if we were not transparent that it has and will continue to play a monitored and constrained role in the development of this project.

## Next Steps
Ready to give it a go?
1. [Install](./install.md) Iridium.
2. Scaffold a panel with the [CLI](./first_steps/cli.md), or build one by hand with the [manual guide](./first_steps/manual.md).
3. Read the [core concepts](./concepts.md) to see how the pieces fit together.
