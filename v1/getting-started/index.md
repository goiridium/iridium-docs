---
footer: true
layout: doc
---
# Introducting Iridium

Iridium is a <Tooltip text="SSR" tip="<a href='https://developer.mozilla.org/en-US/docs/Glossary/SSR' target='_'>Server Side Rendered</a>"/>, <Tooltip text="HATEOAS-based" tip="<a href='https://htmx.org/essays/hateoas/' target='_'>Hypermedia as the engine of application state.</a> Iridium is HATEOAS-based because we handle some complex state client side in Alpine.js."/> 
UI framework for building admin panels in [Go](https://go.dev/). Built with [HTMX](https://htmx.org/), [Alpine.js](https://alpinejs.dev/), & styled like [Shadcn](https://ui.shadcn.com/).

::: danger NOTICE
Iridium is pre-alpha currently. It's APIs and documentation are subject to change rapidly prior to it's V1 launch. Feel free to try it out, but expect lots of breaking changes & bugs as it settles into its first version.
:::


## What Iridium is
Iridium is a package to develop admin panels rapidly that perform well & look good. That is what it does best. It lets you get resources, forms, tables, widgets, etc up and running quickly so you, the backend loving Gopher, can stay in the backend, yet still produce a quality interface.

This package is ultimately intended for solo go developers, small teams, and larger teams that need straightforward admin panels built quickly, would prefer to keep the entire stack in GO and avoid writing their UIs in another JS framework, and are comfortable with some basics around SSR.

## What Iridium isn't
Iridium is not intended, nor is it recommened, as a general UI framework. For larger teams with dedicated front-end devs experienced with an SPA framework, or teams who need maximal flexibility for the future, Iridium is likely not a good fit - and that's okay!

Iridium's goal is to give you intelligent defaults and options for 95% of your admin panel's UI requirements, and a smooth experience extending or overriding that last 5%.


## Alternatives
Iridium is early in development and hence is probably not the right fit for a production application today. <Tooltip tip="Hey! <a href='/v1/contributing'>Contributions</a> are welcome to push it there!"> </Tooltip>

* Comfortable with some Laravel and need an excellent admin panel builder? Filament was our inspiration!
  * 💡 [FilamentPHP](https://filamentphp.com)
* Want to build everything yourself? 
  * Our style sheets are forked from the lovely [BasecoatUI](https://basecoatui.com)
  * We forked some prebuilt tailwind + alpine components from the awesome [PinesUI](https://devdojo.com/pines)
