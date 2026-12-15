// Command sandbox is the Iridium app behind the live examples in the docs.
// Built for GOOS=js GOARCH=wasm it runs inside a service worker in the
// reader's browser (bridge_js.go); built natively it is a plain HTTP server
// for working on examples (serve.go).
package main

import (
	"log"
	"net/http"

	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	_ "github.com/goiridium/iridium-docs/sandbox/actions"
	_ "github.com/goiridium/iridium-docs/sandbox/advanced"
	sandboxauth "github.com/goiridium/iridium-docs/sandbox/auth"
	_ "github.com/goiridium/iridium-docs/sandbox/columns"
	_ "github.com/goiridium/iridium-docs/sandbox/concepts"
	_ "github.com/goiridium/iridium-docs/sandbox/customization"
	_ "github.com/goiridium/iridium-docs/sandbox/displayfields"
	_ "github.com/goiridium/iridium-docs/sandbox/drivers"
	"github.com/goiridium/iridium-docs/sandbox/examples"
	_ "github.com/goiridium/iridium-docs/sandbox/fields"
	_ "github.com/goiridium/iridium-docs/sandbox/filters"
	_ "github.com/goiridium/iridium-docs/sandbox/forms"
	_ "github.com/goiridium/iridium-docs/sandbox/layouts"
	_ "github.com/goiridium/iridium-docs/sandbox/misc"
	_ "github.com/goiridium/iridium-docs/sandbox/morefields"
	_ "github.com/goiridium/iridium-docs/sandbox/notifications"
	_ "github.com/goiridium/iridium-docs/sandbox/pages"
	_ "github.com/goiridium/iridium-docs/sandbox/panels"
	_ "github.com/goiridium/iridium-docs/sandbox/reactivity"
	_ "github.com/goiridium/iridium-docs/sandbox/tableactions"
	_ "github.com/goiridium/iridium-docs/sandbox/tables"
	_ "github.com/goiridium/iridium-docs/sandbox/testguide"
	_ "github.com/goiridium/iridium-docs/sandbox/troubleshooting"
	_ "github.com/goiridium/iridium-docs/sandbox/validation"
	_ "github.com/goiridium/iridium-docs/sandbox/widgets"
)

func newHandler() (http.Handler, error) {
	cfg := iridiumconfig.New()
	cfg.AppName = "Iridium"
	cfg.InternalLogLevel = iridiumconfig.LogLevelError
	// Everything runs in the reader's browser, so these keys guard nothing.
	// They're fixed because the browser restarts idle service workers, and a
	// form rendered before a restart must still verify after it.
	cfg.AppKey = "aXJpZGl1bS1kb2NzLXNhbmRib3gtbm90LWEtc2VjcmV0"
	cfg.AppEncryptionKey = "aXJpZGl1bS1kb2NzLXNhbmRib3gtbm90LXNlY3JldCE="
	// The examples that sign in share the accounts of the auth examples.
	sandboxauth.Configure(cfg)

	// The docs' cobalt accent, applied the way an app adds its own theme.
	asset.Register(asset.CSSURL("docs-theme", "/sandbox/rt/theme.css"))

	app, err := iridium.NewApp(cfg)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	panels := []*panel.Panel{panel.New(mux).
		ID("sandbox").
		Path("sandbox").
		PanelItems(examples.Pages()...).
		HideTopBar().
		PanelMiddleware(middleware.Spa)}
	// Examples that are whole panels, each under /sandbox/p/<slug>.
	for _, p := range examples.Panels() {
		panels = append(panels, p.Build(mux, "sandbox/p/"+p.Slug))
	}
	app.RegisterPanels(panels...).Initialize(mux)
	// The examples' background jobs, which need the app's broker.
	examples.Start(app)
	// The service worker serves the mux itself, not through app.Serve, so
	// every request is given the app here.
	return app.Middleware(mux), nil
}

func main() {
	h, err := newHandler()
	if err != nil {
		log.Fatal(err)
	}
	serve(h)
}
