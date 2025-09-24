---
footer: true
---
# Introducting Iridium

Iridium is a <Tooltip 
  text="SSR Framework" 
  tip="Server Side Rendered"
/>, <Tooltip text="HATEOAS" tip="Hypermedia as the engine of application state. However, there is client side state for certain complex components"/> 
UI framework for golang. Built with [HTMX](https://htmx.org/), [Alpine.js](https://alpinejs.dev/), & styled like [Shadcn](https://ui.shadcn.com/).
<!-- Iridium is a
<Tooltip text="SSR">
  <template #content>
    Server Side Rendered with [VitePress docs](https://vitepress.dev) support.
  </template>
</Tooltip>
framework for Go.
, <Tooltip text="HATEOAS" tip="Hypermedia as the engine of application state. However, there is client side state for certain complex components"/>, UI framework for golang. Built with [HTMX](https://htmx.org/), [Alpine.js](https://alpinejs.dev/), & styled like [Shadcn](https://ui.shadcn.com/). -->

::: danger NOTICE
Iridium is pre-alpha currently. It's APIs and documentation are subject to change rapidly prior to it's V1 launch. Feel free to try it out, but expect lots of breaking changes & bugs as it settles into its first version.
:::


### What Iridium is
Iridium is a package to develop admin panels rapidly that perform well & look good. That is what it does best. It lets you get resources, forms, tables, widgets, etc up and running quickly so you, the backend loving Gopher, can stay in the backend, yet still produce a quality interface.

This package is ultimately intended for solo go developers, small teams, and larger teams that need straightforward admin panels built quickly, would prefer to keep the entire stack in GO and avoid writing their UIs in another JS framework, and are comfortable with some basics around SSR.

### What Iridium isn't
Iridium is not intended, nor is it recommened, as a general UI framework. For larger teams with dedicated front-end devs experienced with an SPA framework, or teams who need maximal flexibility for the future, Iridium is likely not a good fit - and that's okay!

Iridium's goal is to give you intelligent defaults and options for 95% of your admin panel's UI requirements, and a smooth experience extending or overriding that last 5%.


### Alternatives
Iridium is early in development and hence is probably not the right fit for a production application <Tooltip text="today." tip="Hey! <a href='/v1/contributing'>Contributions</a> are welcome to push it there!"> </Tooltip>

Looking for alternatives? Comfortable with some Laravel? Please check-out the wonderful:
* 💡 [FilamentPHP](https://filamentphp.com)