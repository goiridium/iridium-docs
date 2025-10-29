---
footer: true
layout: doc
---
# Introducting Iridium

Iridium is a <Tooltip text="SSR" tip="<a href='https://developer.mozilla.org/en-US/docs/Glossary/SSR' target='_'>Server Side Rendered</a>"/>, <Tooltip text="HATEOAS-based" tip="<a href='https://htmx.org/essays/hateoas/' target='_'>Hypermedia as the engine of application state.</a> Iridium is HATEOAS-based because we handle some complex state client side in Alpine.js."/> 
UI framework for building admin panels in [Go](https://go.dev/). Built with [HTMX](https://htmx.org/), [Alpine.js](https://alpinejs.dev/), & styled like [Shadcn](https://ui.shadcn.com/).

::: danger NOTICE
Iridium is pre-alpha currently. It's APIs and documentation are subject to change rapidly prior to it's V1 launch. Expect lots of breaking changes & bugs as it settles into its first version.

Iridium is not currently released publicly. Start tuned for the V1 release this year. Feel free join browse our docs (work-in progress) or join our [discord](https://discord.gg/WpCQ3EVRwg).
:::


## What Iridium is
Iridium is a package to develop admin panels rapidly that perform well & look good. That is what it does best. It lets you get resources, forms, tables, widgets, etc up and running quickly so you, the backend loving Gopher, can stay in the backend, yet still produce a quality interface.

This package is ultimately intended for solo go developers, small teams, and larger teams that need straightforward admin panels built quickly, would prefer to keep the entire stack in GO and avoid writing their UIs in another JS framework, and are comfortable with some basics around SSR.

## What Iridium isn't
Iridium is not intended, nor is it recommened, as a general UI framework. For larger teams with dedicated front-end devs experienced with an SPA framework, or teams who need maximal flexibility for the future, Iridium is likely not a good fit - and that's okay!

Iridium's goal is to give you intelligent defaults and options for 95% of your admin panel's UI requirements, and a smooth experience extending or overriding that last 5%.

## Should I use Iridium for my project?
If you're looking for a Go based Admin Panel builder, Iridium may fit your needs!

Iridium is not perfect (and is still pre-alpha) however, even in it's final state it will have shortcomings you should think carefully about before investing your time and energy.

### Customization
Iridium has many different paths to customize itself:
1. CSS overridng
2. Attributes
3. View & Resolver overriding
4. Using custom pages with our static components

That flexibilty gives you a lot of power to account for unforseen and unsupported funtionality in Iridium while still reaping the benefits of rapid development. However, a lot of devs do not like working with Admin builders or UI frameworks because ultimately you need to buy into our way of doing things. 

That "buy-in" takes your time and effort. We feel that within the bounds of Iridium's intented use case (Admin Panels) that commitment is worth the time saving you'll experience, but that is not always true, particularly if your app's requirements may vary widely in the future into areas Iridium does not have native support.

### Before commiting
You should scan our documentation first and ideally run our demo locally, or build your own MVP. Imagine features Iridium does not have that may be asked of you or your team, and explore our customization and overriding sections to see how you can bend Iridium to your will.

You'll end up with 3 possible conclusions:
:::details Iridium fits what I need, and I feel confident that I can override it for any edge case features I need.
Great! Get to work then :)
:::
:::details Iridium could work, but doesn't have enough native features today to commit
This is likely the most common conclusion particulary in Iridiums (pre-)alpha phases. Still need an Admin Panel builder? See our [alternatives](#alternatives) section!

Just one (or a couple) things holding you back? Feel free to join our [discord](https://discord.gg/WpCQ3EVRwg) and share what you need!
:::
:::details Iridium doesn't work for me or my team.
That is totally cool! Thanks for considering it!

Iridium is MIT licensed, so if there are sections you'd like to take for your project, feel free to grab any (just include our license). Here is our [Github](https://github.com/iridiumgo/iridium).
:::




## Alternatives
Iridium is early in development and hence is probably not the right fit for a production application today. <Tooltip tip="Hey! <a href='/v1/contributing'>Contributions</a> are welcome to push it there!"> </Tooltip>

* Comfortable with some Laravel and need an excellent admin panel builder? Filament was our inspiration!
  * 💡 [FilamentPHP](https://filamentphp.com)
* Want to build everything yourself? 
  * Our style sheets are forked from the lovely [BasecoatUI](https://basecoatui.com)
  * We forked some prebuilt tailwind + alpine components from the awesome [PinesUI](https://devdojo.com/pines)
