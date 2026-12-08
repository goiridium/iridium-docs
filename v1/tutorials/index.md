# Tutorials & Showcases
This part of the documentation covers advanced techniques and tutorials that don't fit naturally into the regular pages.

## Tutorials
* [Modals](./attributes/index.md): open your own HTML in Iridium's modal with a few attributes, alongside the modal forms and confirmations Iridium gives you.

## Why these exist
These pages show how far you can take Iridium. Some techniques may make you wonder why the feature isn't a dedicated API in the library, and one day it may be. Until then, they show what you can do when a client asks for UI that Iridium doesn't support out of the box.

Iridium isn't unlimited in its customization (if you need that level of freedom, it may not be the right fit), but it does let you work with htmx and Alpine directly to get a change working that it doesn't support natively.

Iridium's front-end isn't a custom SSR framework: it's htmx and Alpine, both built around locality of behaviour, with events and data stores for client-side state.

For example, if you create a custom component within your table and want it to interact with your table's state, look at
[`table.js`](https://github.com/goiridium/iridium/blob/main/static/js/components/table.js), find the Alpine data you'd like to read or change, and access it the same way you would in your own Alpine components (see [Alpine & tables](../docs/tables/alpine.md)).

Don't hesitate to dig into Iridium's internals to customize things. If you've built an htmx or Alpine app before, its front-end will look familiar, and its routes use `net/http`.
