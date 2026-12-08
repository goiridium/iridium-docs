# Using our components
You're able to use a lot of Iridium's components directly inside your [custom pages](../pages/custom.md) and templ components.

Behind every field, layout, button and table is a **concrete** type: the plain, already resolved version of the component that Iridium's views render. <Tooltip tip="Your form definitions are resolved into concretes on every request. See the <a href='../advanced/overriding/'>overriding introduction</a>."/> You can create and configure concretes yourself, from anywhere, and render them with `Component()`.

## Example
Here's a custom page with a small form built from Iridium's input, select, switch and button. It posts to a route of the page's own:

<<< @/sandbox/customization/components.go#page{go}

<<< @/sandbox/customization/components.templ#templ{templ}

<<< @/sandbox/customization/components.go#fields{go}

<IridiumDemo id="components-custom-page" :min-height="380" />

The form spreads `{ csp.HTMXNonceAttrs(ctx)... }` (from `github.com/goiridium/iridium/core/security/csp`) because, under [CSP mode](../security.md#csp-mode), htmx ignores hand-written htmx attributes like its `hx-post` on an element without them. Outside CSP mode it adds nothing.

## Configuring a concrete
The setters look like the ones you use in your forms, with a few differences:

* **There are no callbacks.** A concrete is already resolved, so there's `Label`, but no `LabelFn`. Compute the value in your own code before you set it.
* **Concretes aren't kept identical to the form API.** Some methods differ (a button uses `SetIcon`/`SetStyle`), so look at the constructor and setters of the concrete you want rather than assuming every form method exists.
* **Nothing is validated or saved for you.** Outside of a form, a field is just markup: `Required()` adds the browser's `required` attribute, but reading, validating and saving the posted value is up to your handler.

A field concrete posts under its name: `NewInputConcrete("email")` sends `email`.

## Component
`Component()` renders the concrete through the view registered for its type, so your [view overrides](../advanced/overriding/component_views.md) apply here too. A concrete marked `Hidden()` renders nothing.

## Where to find them
| Component | Package (under `github.com/goiridium/iridium/`) | Constructors |
| --- | --- | --- |
| Fields | `core/field/fields` | `NewInputConcrete`, `NewTextAreaConcrete`, `NewSelectConcrete`, `NewSelectNativeConcrete`, `NewRadioConcrete`, `NewSwitchConcrete`, `NewTimeConcrete`, `NewRangeConcrete`, `NewColorConcrete` |
| Buttons | `core/blocks` | `NewButton(label)` |
| Icons | `github.com/goiridium/iridium-icons/icon/icons` | See [Icons](./icons.md) |

Iridium's stylesheet also gives you its component classes for your own markup: `ir-card`, `ir-btn` (with `-sm`/`-lg` sizes and `-primary`, `-secondary`, `-outline`, `-ghost`, `-destructive`, `-link` styles, e.g. `ir-btn-sm-outline`), and `ir-badge`/`ir-badge-secondary`/... . They follow your [theme](./themes.md).

## Note
During the alpha, these are only lightly documented. In the meantime, the concrete types [in the source](https://github.com/goiridium/iridium/tree/main/core/field/fields) show every setter.
