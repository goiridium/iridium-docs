<<<<<<< Updated upstream
# Custom Page
=======
# Custom Page
A custom panel page is useful when your page does not fit a table, form, or resource. You provide the body as a `templ.Component`, while Iridium still provides the panel navigation, header, breadcrumbs, actions, widgets, and sub-page tabs.

## Creating a custom page
```go
import (
    "github.com/goiridium/iridium/core/page/panel"
    "github.com/goiridium/iridium-icons/icons"
)

func NewReportsPage() *panel.CustomPanelPage {
    return panel.NewCustomPanelPage("Reports", "reports").
        Title("Reports").
        Description("A summary of recent activity.").
        NavigationIcon(icons.ChartBar).
        Content(Reports())
}
```

Register it through your panel's `PanelPages` method:

```go
panel.NewPanel(mux).
    PanelPages(NewReportsPage()).
    RegisterRoutes()
```

`Content` accepts any `templ.Component`. Your component should render only the page's content area; Iridium wraps it in the surrounding panel layout.

## Page configuration
Custom panel pages support the same shared page API as table and form panel pages:

- `Title` and `TitleFn`
- `Description` and `DescriptionFn`
- `HasBreadcrumbs` and `HasBreadcrumbsFn`
- `HeaderActions`
- `HeaderWidgets` and `FooterWidgets`
- `HeaderColumns`, `HeaderColumnsFixed`, `FooterColumns`, and `FooterColumnsFixed`
- `ContentSize` and `ContentSizeFn`
- `VerticalPadding`, `CompactVerticalPadding`, and `NoVerticalPadding`
- `CustomRoutes`, `CustomMiddleware`, and `AppendCustomMiddleware`
- `CanAccess`

Functions ending in `Fn` receive a `*ctxPanel.PanelPage`, allowing the value to be resolved for the current request.

## Navigation
Use `NavigationLabel`, `NavigationIcon`, `NavigationGroup`, `NavigationOrder`, and `NavigationTooltip` to configure the page's navigation item.

`NavigationHidden` hides a page from the sidebar without preventing direct access. `NavigationTabHidden` only hides it from a sub-page tab strip.

Pages can be grouped into tabs with `SubPages`:

```go
panel.NewCustomPanelPage("Settings", "settings").
    Content(SettingsOverview()).
    SubPages(
        panel.NewCustomPanelPage("Billing", "billing").Content(BillingSettings()),
        panel.NewCustomPanelPage("Notifications", "notifications").Content(NotificationSettings()),
    )
```

Sub-page routes are nested beneath the parent route. Each page can also use `NavigationTabShortcut` or `HideNavigationTabShortcut` to control its keyboard shortcut in the tab strip.

## Access and custom routes
`CanAccess` is intended for page-specific authorization. Return `true` to allow the request:

```go
page.CanAccess(func(ctx *ctxPanel.PanelPage) bool {
    return currentUser(ctx.Request).IsAdministrator
})
```

Custom routes are registered beneath the page's own route:

```go
page.CustomRoutes(func(mux wrapper.IMux) {
    mux.HandleFunc("/export", exportReport)
})
```
>>>>>>> Stashed changes
