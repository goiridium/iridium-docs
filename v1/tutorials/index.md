# Tutorials & Showcases
This part of Iridium's documentation is for showcasing advanced techniques and tutorials that don't naturally fit into the regular documentation.

## Tutorials
* [Modals](./attributes/index.md): open your own HTML in Iridium's modal with a few attributes, alongside the modal forms and confirmations Iridium gives you.

## Why these exist
Browsing through these sections will showcase Iridium's flexibility. Some of the techniques used to customize Iridium may make you question why the desired functionality isn't a dedicated
pathway or API in the library, and perhaps one day it will be, but the intention is to highlight what you can do when you feel boxed in, as UI frameworks can often make you feel when clients
begin to ask for non-standard UI requests. Generally, telling clients "No, our UI library doesn't natively support that" isn't conducive to long-term business success.

Iridium does not claim to be unlimited in its customization (and if you require that level of freedom, Iridium is not for you), but it does aspire to let you get down into HTMX and Alpine yourself to get a UI change working that isn't natively
supported. Otherwise, it would be a pretty poor UI library.

It's important to remember when digging into customization that Iridium's front-end is not powered by any magic custom SSR framework or library. It's HTMX and Alpine, both of which love locality of behaviour and are designed to easily allow you to ask for and perform client-side state changes through events and data stores.

For example, if you create a custom component within your table, and you'd like to have it interact with your table's state, then you can! Just take a look at
[`table.js`](https://github.com/goiridium/iridium/blob/main/static/js/components/table.js), find the Alpine data you'd like to read or mutate, and access it the same way you would in your own Alpine components (see [Alpine & tables](../docs/tables/alpine.md)).

Essentially, we want to remind you that there is no magic here: dig into Iridium's internals to customize things as you see fit, and you're likely to have pretty good success doing so. Oftentimes when working with frameworks there is a hesitation to touch the machine directly, but we highly encourage you to do so. There's nothing going on in Iridium you won't have seen if you've built an HTMX or Alpine powered app before. Our routes use `net/http` as well.
