//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Account -source=fields/account.go
package troubleshooting

import (
	"log"
	"net/http"
	"os"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/page/example"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/fields"
)

// Examples for v1/docs/troubleshooting.md. They're about starting an app
// (a main function, a whole panel), so they're compiled but never called.

func appMain() {
	// #region order
	cfg := config.NewIridiumConfig()
	cfg.AppEnv = os.Getenv("APP_ENV") // "development" on your machine, unset in production
	cfg.AppKey = os.Getenv("APP_KEY")
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")
	cfg.InputDebounceMs = 300

	// 1. Create the app first: this is when Iridium takes your config.
	app := iridium.NewIridiumApp(cfg)

	// 2. Then build your panels (and with them, your forms and tables).
	mux := http.NewServeMux()
	app.RegisterPanels(NewAdminPanel(mux))

	if err := app.Serve(mux); err != nil {
		log.Fatal(err)
	}
	// #endregion order
}

var accounts []fields.Account

// #region panel
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		PanelItems(
			example.GetDefaultDashboard(), // the page at /admin itself
			PanelTablePage("Accounts", Table(slicedriver.NewSliceDriver(&accounts, nil)).
				Columns(TextColumn("Name"))),
		).
		PanelMiddleware(
			middleware.Spa, // wraps your pages in the panel, with its CSS & scripts
			middleware.ErrorPages,
		)
}

// #endregion panel

func registerTypes() {
	// #region register-type
	batch.RegisterUserType[fields.Account]()
	// #endregion register-type
}

var (
	_ = appMain
	_ = registerTypes
)
