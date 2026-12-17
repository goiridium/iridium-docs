# Attributes
Attributes are a simple way to shape how Iridium behaves. They let you script and customize your components beyond the options Iridium provides, without fully [overriding them](./overriding/index.md).

Fields, layouts, tables, columns, filters, actions, pages and icons have an `Attributes` method (or `CellAttributes`, `RowAttributes`, ...; most also have a `*Fn` callback version) that takes a `templ.Attributes`, which is just a `map[string]any`.
Iridium writes each entry as an HTML attribute on the component's main tag. Combine that with [htmx](https://htmx.org/) and [Alpine.js](https://alpinejs.dev/), which every Iridium page loads, and your components can do a lot more.

<<< @/sandbox/advanced/attributes.go#intro{go}

<IridiumDemo id="attributes-intro" />

*Try typing a space.*

Iridium uses attributes itself, too: the `Live` method on form fields works by adding the htmx attributes that send the field to the server when it changes.

:::danger Danger! - XSS risk
Iridium (through templ) escapes attribute values, so a value can't break out of its attribute. But Alpine (`x-*`, `@click`, `:value`, ...) and htmx (`hx-on`, `hx-vals`, ...) attributes are **code**: if you build one from data your users control, they can run their own JavaScript on your page, a <Tooltip text="XSS" tip="Cross-site scripting attacks. <a target='_' href='https://en.wikipedia.org/wiki/Cross-site_scripting'>Read more here</a>"> </Tooltip> attack.
Hardcoded attributes you write yourself are fine. To get data into a script, pass it in a plain `data-*` attribute and read it from the script ([example](#passing-data-to-your-scripts)).
:::

## Where can I use them?

| Component | Method | Where they go |
|---|---|---|
| [Form fields](../forms/components/fields/index.md#attributes) | `Attributes` / `AttributesFn` | The field's `<input/>` (or `<select/>`, `<textarea/>`, ...) |
| [Layouts](../forms/components/layouts/index.md) | `Attributes` / `AttributesFn` | The layout's element: a grid, card, fieldset, the tabs, repeater and wizard containers, a wizard step, and a tab's button |
| [Actions](../actions/index.md#attributes-client-side) | `Attributes` / `AttributesFn` | The action's `<button/>` |
| [Tables](../tables/index.md) | `Attributes` / `AttributesFn`, `RowAttributes` / `RowAttributesFn`, `InfiniteRowAttributes` / `InfiniteRowAttributesFn` | The table's root element, each `<tr>`, and the two elements of an infinite table that stand in for the rows not loaded, which load them |
| [Columns](../tables/columns/index.md) | `CellAttributes` / `CellAttributesFn`, `ComponentAttributes` / `ComponentAttributesFn` | Each cell's `<td>`, and the element inside it (the text, badge, icon or image) |
| [Filters](../tables/filters/index.md) | `Attributes`, and `TabsAttributes` / `TabsAttributesFn` on tab filters | The filter's input, or single tab buttons |
| [Pages](../pages/index.md) | `Attributes`, `HeaderAttributes` | The page's root element and its header |
| [Panels](../panels/index.md#branding) | `NavTopAttributes` | The branding link (or button) at the top of the navigation |
| [Icons](../customization/icons.md) | `Attributes` | The icon's `<svg>` |

The `*Fn` versions take the same context as the component's other callbacks, so the attributes can depend on the request, the record or the row:

<<< @/sandbox/advanced/attributes.go#callback{go}

## Values
Attributes are written in key order. A value can be a string, a number or a bool:

<<< @/sandbox/advanced/attributes.go#values{go}

renders

```html
<input ... data-length="6" data-secret spellcheck="false" title="Six characters">
```

`true` writes the attribute without a value and `false` leaves it out, so an attribute that needs the text `"false"` takes it as a string. Values of any other type (structs, slices, `templ.SafeURL`, ...) are silently left out: format them into a string first.

## Your attributes and Iridium's
Iridium puts its own attributes on the same tags. When both of you set the same one, which wins depends on how Iridium sets it:

* **`class`**: yours is added to Iridium's own classes.
* **`x-data` on Iridium's Alpine components** (the table, cards, repeaters, tab containers, tabs and their buttons, wizards): yours is dropped, with an assert (a panic in development), because it would replace Iridium's component. Put your `x-data` on an element inside or around it.
* **Other attributes written in Iridium's template** (`id`, `name`, ...): the tag ends up with the attribute twice, and browsers keep the first one, Iridium's. Yours is ignored.
* **Built by Iridium from your options**: on form fields, yours win. That's how you [change a live field's trigger](../forms/reactivity.md#custom-live-triggers) with `hx-trigger`. On a column's `<td>` yours win as well (don't replace `data-col-key`: the table uses it to hide and reorder columns). On actions yours win too, including the attributes that run the action (`hx-post`, `hx-swap`, a link's `href` and `target`), so replacing one changes what the button does.

When in doubt, render your component and inspect it in your browser's developer tools.

### Styling
For styling, use `style`, or a `class`: it's added to the classes Iridium gives the element. Only classes in a stylesheet do anything, and Iridium's only has the ones its own views use (like `font-mono` and `uppercase` below), unless you [compile your own Tailwind CSS](../customization/assets.md#compiling-your-own-tailwind-css).

<<< @/sandbox/advanced/attributes.go#styling{go}

<IridiumDemo id="attributes-styling" />

### Scripting
For scripting, if you're not familiar with [htmx](https://htmx.org/) or [Alpine.js](https://alpinejs.dev/), reading their documentation is a good start.
Many of Iridium's components are already Alpine components, so an Alpine attribute works without an `x-data` of your own, and can use the component's `$refs`. A table's components share some useful Alpine variables too, see [Alpine in tables](../tables/alpine.md).

:::tip What if I don't want to (or can't) use htmx or Alpine?
You are free to [register your own scripts](../customization/assets.md#javascript) and call on them through attributes.
:::

## Examples

### Copy & generate buttons
Say you want a button that copies your field's value to the clipboard. Give the input an `x-ref`, and an icon an Alpine `@click` that reads it. Text inputs are Alpine components, so the icons and the input share their `$refs`:

<<< @/sandbox/advanced/attributes.go#copy{go}

<IridiumDemo id="attributes-copy" />

*Click the arrows to generate a key, and the copy icon to copy it.*

This produces the following <Tooltip text="simplified" tip="Some noise is left out here. Your HTML will look a little different, inspect element to see it all."></Tooltip> HTML:

```html
<div class="ir-input-wrapper" x-data="global_input"> <!-- the input's Alpine component -->
    <div class="ir-input-icon"><svg @click="$refs.key.value = crypto.randomUUID()">...</svg></div>
    <input name="Code" x-ref="key"/> <!-- x-ref names this input "key" -->
    <div class="ir-input-icon"><svg @click="navigator.clipboard.writeText($refs.key.value)">...</svg></div>
</div>
```

### Passing data to your scripts
An action without a `Callback` is just a button carrying your attributes. Here each row's button copies that row's email. The email is a `data-*` value, never part of the script, so whatever is in it can't run:

<<< @/sandbox/advanced/invoices/attributes.go#data{go}

<IridiumDemo id="attributes-row-data" />

*Paste somewhere to see what was copied.*

### Server to client
Your server can talk back to your attributes too. `ctx.Trigger` adds an [`HX-Trigger`](https://htmx.org/headers/hx-trigger/) header to the response, which fires a browser event with your data, and an Alpine listener on the table picks it up:

<<< @/sandbox/advanced/invoices/attributes.go#trigger{go}

<IridiumDemo id="attributes-hx-trigger" />

## CSP mode
With [CSP mode](../getting-started/global_config.md#csp-mode) on:

* Iridium adds the request's `hx-nonce` to any tag whose attributes include an htmx one (`hx-*`, `data-hx-*`, or their `:`/`x-bind:` forms), yours included, so your htmx attributes keep working.
* Alpine's CSP build evaluates expressions itself, and refuses some: no globals (`navigator`, `window`, `crypto`, ...), arrow functions, template literals and more (see [CSP mode](../getting-started/global_config.md#csp-mode)). The copy and clipboard examples on this page call `navigator` or `crypto`, so they wouldn't work.
  Move the logic into a component registered with `Alpine.data()` in a [registered script](../customization/assets.md#javascript), and only name it in your attributes, e.g. `{"x-data": "copyEmail", "data-email": ..., "@click": "copy"}` with:

```js
document.addEventListener('alpine:init', () => {
    Alpine.data('copyEmail', () => ({
        copy() {
            navigator.clipboard.writeText(this.$el.dataset.email)
        },
    }))
})
```

## Notes
### When attributes aren't enough
<Tooltip text="Trying to do something and attributes just can't cut it?" tip="For example, changing the actual HTML shape of your components"></Tooltip> It's time to talk [overriding](./overriding/index.md).

### Attributes can be messy
If you're turned off by inlining your scripts, perhaps you'd rather [override](./overriding/component_views.md) your components, create a specific [Alpine data component](https://alpinejs.dev/globals/alpine-data), or call out to a JS script.
Iridium is built off a lot of <Tooltip text="inline scripting" tip="Alpine.js behaviour is written inline, in HTML attributes."/>, but inline scripts don't suit everything, and they get hard to maintain as they grow.
