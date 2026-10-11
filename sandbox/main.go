// Command sandbox is the Iridium app behind the live examples in the docs.
// Built for GOOS=js GOARCH=wasm it runs inside a service worker in the
// reader's browser (bridge_js.go); built natively it is a plain HTTP server
// for working on examples (serve.go).
package main

import (
	"net/http"

	iridiumconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/asset"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
	_ "github.com/goiridium/iridium-specs/sandbox/fields"
	_ "github.com/goiridium/iridium-specs/sandbox/reactivity"
)

func newHandler() http.Handler {
	cfg := iridiumconfig.NewIridiumConfig()
	cfg.AppName = "Iridium"
	cfg.InternalLogLevel = "error"
	// Everything runs in the reader's browser, so these keys guard nothing.
	// They're fixed because the browser restarts idle service workers, and a
	// form rendered before a restart must still verify after it.
	cfg.AppKey = "aXJpZGl1bS1kb2NzLXNhbmRib3gtbm90LWEtc2VjcmV0"
	cfg.AppEncryptionKey = "aXJpZGl1bS1kb2NzLXNhbmRib3gtbm90LXNlY3JldCE="

	// The docs' cobalt accent, applied the way an app adds its own theme.
	asset.Register(asset.CSSURL("docs-theme", "/sandbox/rt/theme.css"))

	mux := http.NewServeMux()
	iridium.NewIridiumApp(cfg).
		RegisterPanels(panel.NewPanel(mux).
			ID("sandbox").
			Path("sandbox").
			PanelItems(examples.Pages()...).
			HideTopBar().
			PanelMiddleware(middleware.Spa)).
		Initialize(mux)
	return mux
}

func main() { serve(newHandler()) }
