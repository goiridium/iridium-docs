package panels

import (
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/panels/orders"
)

// Examples for v1/docs/panels/dashboard.md.

func init() {
	mount("dashboard-custom", "", customDashboardPanel)
}

func customDashboardPanel(mux *http.ServeMux) *panel.Panel {
	// #region custom
	dashboard := PanelCustomPage("Dashboard").
		Route("/"). // the panel's root: /admin
		NavigationOrder(-1000).
		NavigationIcon(icons.LayoutDashboard).
		Title("Good morning").
		Description("Here's how the store is doing.").
		HeaderWidgets(
			StatWidget("totals").Stats(
				Stat("across every plan").
					Title("Customers").
					Icon(icons.Users).
					DescriptionFn(func(ctx *ctxWidget.Widget) string {
						customersMu.RLock()
						defer customersMu.RUnlock()
						return fmt.Sprint(len(customers))
					}),
				Stat("up 8% on last month").
					Title("Revenue this month").
					Icon(icons.CreditCard).
					Description("$12,480"),
				Stat("this month").
					Title("Refunds").
					Icon(icons.Receipt).
					Description("3"),
			),
		).
		FooterWidgets(
			TableWidget("newest", Table(customerDriver()).
				Columns(
					TextColumn("Name"),
					TextColumn("Company"),
					BadgeColumn("Plan"),
				)).
				Label("Newest customers"),
		)
	// #endregion custom
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			dashboard,
			NewCustomerResource(),
			orders.NewOrderResource(),
		).
		PanelMiddleware(middleware.Spa)
}
