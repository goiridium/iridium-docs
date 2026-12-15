package panels

import (
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

// Compiled only: an app's main, serving two panels.

// #region staff
func NewStaffPanel(mux *http.ServeMux) *panel.Panel {
	return panel.New(mux).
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
	app, err := iridium.NewApp(cfg)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	return app.
		RegisterPanels(
			NewAdminPanel(mux), // /admin/...
			NewStaffPanel(mux), // /staff/...
		).
		Serve(mux)
	// #endregion register
}

var _ = serveTwoPanels
