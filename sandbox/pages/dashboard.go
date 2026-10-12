package pages

import (
	"context"
	"strconv"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// Examples for v1/docs/panels/dashboard.md ("Your own content"). Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	demoPanel("pages-dashboard", "", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{NewDashboard(), NewLinkedBookResource()}
	})
}

// #region dashboard
func NewDashboard() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Dashboard", "/").
		Title("Dashboard").
		NavigationIcon(icons.LayoutDashboard).
		NavigationOrder(-1000). // first in the sidebar
		HeaderWidgets(
			StatWidget("catalog").Stats(
				Stat("titles in the catalog").
					Title("Books").
					Icon(icons.BookOpen).
					DescriptionFn(func(ctx *ctxWidget.Widget) string {
						return strconv.Itoa(len(allBooks(ctx.Request.Context())))
					}),
				Stat("ready to ship").
					Title("In stock").
					Icon(icons.Archive).
					DescriptionFn(func(ctx *ctxWidget.Widget) string {
						return strconv.Itoa(inStock(ctx.Request.Context()))
					}),
			),
		).
		Content(welcome())
}

// #endregion dashboard

func inStock(ctx context.Context) int {
	n := 0
	for _, b := range allBooks(ctx) {
		if b.InStock {
			n++
		}
	}
	return n
}
