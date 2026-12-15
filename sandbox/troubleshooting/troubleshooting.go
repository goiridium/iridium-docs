//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Account -source=fields/account.go
package troubleshooting

import (
	"log"
	"net/http"
	"os"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-docs/sandbox/fields"
)

// Examples for v1/docs/troubleshooting.md. They're about starting an app
// (a main function, a whole panel), so they're compiled but never called.

func appMain() {
	// #region order
	cfg := config.New()
	cfg.AppEnv, _ = config.ParseEnv(os.Getenv("APP_ENV")) // "development" on your machine, unset in production
	cfg.AppKey = os.Getenv("APP_KEY")
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")
	cfg.InputDebounceMs = 300

	// 1. Create the app first: this is when Iridium takes your config (and
	// refuses one it can't run with, such as a missing key).
	app, err := iridium.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}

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
	return panel.New(mux).
		PanelItems(
			example.GetDefaultDashboard(), // the page at /admin itself
			PanelTablePage("Accounts", Table(slicedriver.New(&accounts, nil)).
				Columns(TextColumn("Name"))),
		).
		PanelMiddleware(
			middleware.Spa, // wraps your pages in the panel, with its CSS & scripts
			middleware.ErrorPages,
		)
}

// #endregion panel

var (
	_ = appMain
)
