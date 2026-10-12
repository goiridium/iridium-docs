package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/page/example"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

// Compiled only: an app's main, serving two panels.

// #region staff
func NewStaffPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("staff").
		Path("staff").
		NavStyle(panel.NavTop).
		PanelItems(
			example.GetDefaultDashboard(),
			NewCustomerResource(), // also on the admin panel
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		)
}

// #endregion staff

func serveTwoPanels(cfg *config.IridiumConfig) error {
	// #region register
	mux := http.NewServeMux()
	return iridium.NewIridiumApp(cfg).
		RegisterPanels(
			NewAdminPanel(mux), // /admin/...
			NewStaffPanel(mux), // /staff/...
		).
		Serve(mux)
	// #endregion register
}

var _ = serveTwoPanels
