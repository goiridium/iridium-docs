# Tutorials & Showcases
This part of Iridium's documention is for showcasing advanced techniques and tutorial information that would not naturally fit into your traditional documentation.

Browsing throught these sections will showcase Iridium's flexbility. Some of the techniques used to customize Iridium may make you question why the desired functionality isn't a dedicated
pathway or API in the library, and perhaps one day it will be, but the intention is to highlight what you can do when you feel boxed in as UI frameworks can often make you feel when clients
begin to ask for non-standard UI requests. Generally, telling clients "No, our UI library doesn't natively support that" isn't reply conducive with long-term business success. 

Iridium does not claim to be unlimited in
its customization (and if you require that level of freedom, Iridium is not for you), but it does aspire you to get down into HTMX and Alpine yourself to get a working UI change in that isn't natively
supported. Otherwise, it would be a pretty poor UI library.

It important to remember when digging into customization, that Iridium's front-end is not powered by any magic custom SSR framework or library. Its HTMX and Alpine, both of which love locality of behaviour and are designed to easily allow you to ask-for and perform client-side state through events and data stores. 

For example, if you create a custom component within your table, and you'd like to have it interact with your table's state, then you can! Just take a look at the `table.js` and find the alpine data you'd like to read or mutate, and you're free to access it in a similar way to your own alpine components. 

Essentinally, we want you remind you that there is no magic here and you should dig into Iridium's internal to customize things as you see fit and are likely to have pretty good success at doing so. Often times when working with frameworks there is a hestitation to touch the machine directly, but we highly encourage you to do so. There's nothing going on in Iridium you will not have seen if you've build an HTMX or Alpine powered app before. Our routes use net/http as well.