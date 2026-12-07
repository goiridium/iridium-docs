---
footer: true
layout: doc
---
# Introducing Iridium

Iridium is a server-side rendered hypermedia-driven
UI framework for building admin panels in [Go](https://go.dev/). Built with [htmx](https://htmx.org/) and [Alpine.js](https://alpinejs.dev/), and styled like [shadcn/ui](https://ui.shadcn.com/).

It lets you get resources, forms, tables, widgets, etc. up and running quickly so you, the backend-loving Gopher, can stay in the backend yet still produce a quality interface.

::: warning Iridium is in alpha
APIs are subject to change between releases, and stabilization is an ongoing process. See [Versions & Upgrading](./versions.md) for what changed in each release.

Questions and feedback are welcome in [GitHub Discussions](https://github.com/goiridium/iridium/discussions).
:::

## A quick look
Here's a complete resource for a `Book` struct: a table to list your books, a form to create, view & edit them, and the pages that use both. That's all the UI code there is.

<<< @/sandbox/pages/resources.go#definitions{go}

<<< @/sandbox/pages/resources.go#resource{go}

Register it with a panel, along with the [recommended middleware](./first_steps/manual.md#_7-create-a-panel-and-register-your-resource), and you have a working admin panel:

<<< @/sandbox/pages/resources.go#register{go}

<IridiumDemo id="p/intro-books/books/list" :min-height="520" />

*Try it out.* The [manual guide](./first_steps/manual.md) builds one of these from scratch.

## Is Iridium right for you?
### Who it's for
Iridium is a package for building admin panels quickly that perform well and look good. It's intended for solo Go developers, small teams, and larger teams who:
* need straightforward admin panels built quickly,
* would prefer to keep the entire stack in Go, and avoid writing their UIs in another JS framework,
* are comfortable with some basics around server-side rendering.

Iridium aims to cover most of what an admin panel's UI needs with sensible defaults, and to make extending or overriding the rest straightforward.

### Who it isn't for
Iridium is not intended, nor is it recommended, as a general UI framework. For larger teams with dedicated front-end devs experienced with an SPA framework, or teams who need maximal flexibility for the future, Iridium is likely not a good fit.

### Just how much of a `Framework` is this?
Iridium is **not** a batteries-included, general application framework. We only take control of a section of your `net/http` router to display pages and handle requests. The rest of the application
is built from your choices.

_In other words:_

***We don't***:
* Enforce a particular ORM, database, logger, migration style, or router for your application
* Require additional build steps
* Take full control of your router
* Pull GORM, a database driver or other heavy dependencies into your build unless you import the packages that use them

***We do***:
* Take control of sections of your `net/http` router, specifically the routes under, say, `/admin` where your panel lives
* Require the use of [templ](https://templ.guide/) _when extending or overriding Iridium's components_
* Encourage the use of htmx, Alpine, and Tailwind when customizing Iridium

*Iridium's routing is plain `net/http`, so it mounts under whichever router you already use.*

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
* **Build times and binary sizes:** Iridium relies heavily on generics to provide type-safe callbacks, forms, tables, etc. This increases the safety of your application by relying more on compile-time checks for correctness, and speeds up your development, but it is not a free lunch: generics inflate both your build times and the size of your final binary. The CLI's [`prune:aliases`](./code_gen.md#pruning-unused-helpers) command cuts build times considerably, but Iridium still produces larger binaries than you may expect.
* **Network round trips:** Iridium renders on the server, so live form fields, filters, table pages, etc. are requests to your app. On a reasonably fast connection that feels instant, but on a slow one your users will notice. See [reactivity](../forms/reactivity.md#drawbacks).

### Before committing
You should scan our documentation first and ideally run our [demo](https://github.com/goiridium/iridium-demo) locally or build your own MVP. Most features in these docs come with a live example, so you can try them before you install anything. Imagine features Iridium does not have that may be asked of you or your team, and explore our customization and overriding sections to see how you can bend Iridium to your will.

You'll end up with three likely conclusions:
:::details Iridium fits what I need, and I feel confident that I can override it for any edge case features I need.
Start with [installation](./install.md).
:::
:::details Iridium could work, but doesn't have enough native features today to commit
This is likely a common conclusion, particularly in Iridium's alpha phases. If you need an admin panel builder now, see the [alternatives](#alternatives).

Just one (or a couple) things holding you back? Start a thread in [GitHub Discussions](https://github.com/goiridium/iridium/discussions) and say what you need.
:::
:::details Iridium doesn't work for me or my team.
That's fine. Thanks for considering it, and see the [alternatives](#alternatives).

Iridium is MIT-licensed, so if there are sections you'd like to take for your project, feel free to grab any (just include our license). Here is our [GitHub](https://github.com/goiridium/iridium).
:::

### Alternatives
Iridium is still in alpha, so it may not be the right fit for your production application today. <Tooltip tip="<a href='/v1/docs/contributing'>Contributions</a> are welcome." type="bulb"> </Tooltip>

* Comfortable with Laravel and need a mature admin panel builder?
  * [FilamentPHP](https://filamentphp.com)
* Want to build everything yourself?
  * Our style sheets are forked from [Basecoat](https://basecoatui.com)
  * We forked some prebuilt Tailwind + Alpine components from [PinesUI](https://devdojo.com/pines)

## About the project
### Will Iridium continue to be maintained?
Yes. Iridium runs in production in industrial broadcast software, so its upkeep doesn't depend on a community forming around it.
I hope new contributors bring their own ideas and take the library beyond where I've taken it, but updates and bug fixes will keep coming either way.

### How is AI used in this project?
How AI is used in building Iridium has changed over its development, so here's an upfront account.

When the project started in 2025, I led development and used AI as support. AI models weren't reliable enough for large changes then, so I wrote most of Iridium by hand. I designed the core architecture myself: how an app boots, and how each component is declared as a configurable *resolvable* and turned into a *concrete* value for each request.

In 2026 the roles reversed. Frontier models like Claude Opus 5.5 became capable enough to lead much of the implementation, and my role shifted to directing and supporting that work. Before release they reviewed the whole codebase, catching bugs and finding performance improvements I wouldn't have had time for. Without them, Iridium would have released later, or in a rougher state.

AI is now part of how Iridium is built, and that won't change.

## Next Steps
Ready to give it a go?
1. [Install](./install.md) Iridium.
2. Scaffold a panel with the [CLI](./first_steps/cli.md), build one by hand with the [manual guide](./first_steps/manual.md), or [build with a coding agent](./first_steps/agents.md).
3. Read the [core concepts](./concepts.md) to see how the pieces fit together.
