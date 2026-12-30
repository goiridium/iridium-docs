# Custom Widgets
When the built-in widgets don't fit, build your own: a widget is a Go type that resolves itself for a request, and a templ component that renders the result. Here's a goal widget, showing progress towards a target as a bar:

<IridiumDemo id="widgets-custom" :min-height="620" />

*Toggle a book's stock: the stock goal follows.*

## The widget
A page takes any `widget.IWidgetResolvable` (from `github.com/goiridium/iridium/core/widget`) in its `HeaderWidgets` & `FooterWidgets`. The easiest way to get there is to embed `widget.WidgetResolvable`, which brings the slug, label, hidden flag & grid span every widget has, and to add your own settings next to it:

<<< @/sandbox/widgets/custom.go#resolvable{go}

* `Resolve` runs your callbacks for the request and returns the resolved widget. `g.WidgetResolvable.Resolve(ctx)` resolves the shared parts (label, hidden, span).
* `ResolveViaRequest` & `Component` do the same from a bare request. The page calls `ResolveViaRequest`, for all of its widgets [at the same time](./index.md#loading-together); `Component` is for rendering the widget in your own content.
* `RegisterRoutes` registers the widget's own routes, nested under the page's route. This one has none. A widget whose content loads or posts something (with htmx, say) registers its handlers here, on paths under `g.GetSlug()`. `widget.NewWidget` starts the slug with a `/` (it adds one if you leave it out), so the page puts your routes beneath its own.
* [`ctx.RefreshWidget`](index.md#refreshing-a-widget) works for your widget too: the page adds a route for it, `GET <the widget's slug>/widget`, which calls `ResolveViaRequest` and answers with your component. Leave that path to it in your `RegisterRoutes`.
* The builders (`Label`, `SpanFixed`, ...) are yours to write: the built-in widgets' builders are generated onto each widget type, so they aren't inherited. Set the embedded fields with `tools.SetFieldValue` (from `github.com/goiridium/iridium/core/tools`), which takes a value or a callback.

Embedding also brings `HiddenFor`, which the page uses to leave out a hidden widget and refuse its routes.

## The resolved widget
`Resolve` returns a `widget.IWidgetConcrete`: the widget's values for this request, and a `Component()` rendering them. Embed `*widget.WidgetConcrete` for the shared parts:

<<< @/sandbox/widgets/custom.go#concrete{go}

And the templ component, which reads the label with `GetLabel()`:

<<< @/sandbox/widgets/custom.templ#view{templ}

Iridium's stylesheet doesn't include every Tailwind class, so style your widget with Iridium's own classes (`ir-card` here), inline styles, or your own CSS. See [using our components](../customization/using_our_components.md) and [assets](../customization/assets.md).

## Using it
The widget is used like any other:

<<< @/sandbox/widgets/custom.go#usage{go}

## Changing a built-in widget's look
To restyle every stats, chart or table widget instead, override its view (`views.StatWidget`, `views.ChartWidget`, `views.TableWidget`, `views.FormWidget`). See [overriding views](../advanced/overriding/component_views.md).
