package pages

import (
	"context"
	"strconv"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/page/pages"
)

// Examples for v1/docs/panels/dashboard.md ("Your own content"). Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	demoPanel("pages-dashboard", "", func() []pages.IPanelItem {
		return []pages.IPanelItem{NewDashboard(), NewLinkedBookResource()}
	})
}

// #region dashboard
func NewDashboard() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Dashboard", "/").
		Title("Dashboard").
		NavIcon(icons.LayoutDashboard).
		NavOrder(-1000). // first in the sidebar
		HeaderWidgets(
			StatWidget("catalog").Stats(
				Stat("titles in the catalog").
					Title("Books").
					Icon(icons.BookOpen).
					DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
						return strconv.Itoa(len(allBooks(ctx.Request.Context()))), nil
					}),
				Stat("ready to ship").
					Title("In stock").
					Icon(icons.Archive).
					DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
						return strconv.Itoa(inStock(ctx.Request.Context())), nil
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
