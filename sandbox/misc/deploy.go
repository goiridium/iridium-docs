package misc

import (
	"log"
	"net/http"
	"net/netip"
	"os"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
)

// Examples for v1/docs/deployment/index.md. A main function can't run in the
// docs, so this one is compiled but never called.

func newAdminPanel(mux *http.ServeMux) *panel.Panel { return panel.New(mux) }

func productionMain() {
	// #region main
	cfg := config.New()
	cfg.AppName = "My App"

	// Secrets come from the environment, never from source control.
	cfg.AppKey = os.Getenv("APP_KEY")                      // openssl rand -base64 64
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY") // openssl rand -base64 32

	// Unset (or anything but development, dev, local or test) is production.
	cfg.AppEnv, _ = config.ParseEnv(os.Getenv("APP_ENV"))

	// Listen on every interface, e.g. inside a container. Your reverse
	// proxy terminates HTTPS and forwards plain HTTP to this port.
	cfg.AppHost = "0.0.0.0"
	cfg.AppPort = "3333"

	// The proxy in front of the app, so login throttling sees the real client.
	cfg.TrustedProxies = []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
	}

	// NewApp refuses a config it can't run with (a missing key, say).
	app, err := iridium.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	app.RegisterPanels(newAdminPanel(mux))

	// Serve blocks until SIGINT/SIGTERM, then drains in-flight requests.
	if err := app.Serve(mux); err != nil {
		log.Fatal(err)
	}
	// #endregion main
}
