// Command sandbox is the Iridium app behind the live examples in the docs.
// Built for GOOS=js GOARCH=wasm it runs inside a service worker in the
// reader's browser (bridge_js.go); built natively it is a plain HTTP server
// for working on examples (serve.go).
package main

import (
	"net/http"

	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	_ "github.com/goiridium/iridium-specs/sandbox/actions"
	_ "github.com/goiridium/iridium-specs/sandbox/advanced"
	_ "github.com/goiridium/iridium-specs/sandbox/auth"
	_ "github.com/goiridium/iridium-specs/sandbox/columns"
	_ "github.com/goiridium/iridium-specs/sandbox/concepts"
	_ "github.com/goiridium/iridium-specs/sandbox/customization"
	_ "github.com/goiridium/iridium-specs/sandbox/displayfields"
	_ "github.com/goiridium/iridium-specs/sandbox/drivers"
	"github.com/goiridium/iridium-specs/sandbox/examples"
	_ "github.com/goiridium/iridium-specs/sandbox/fields"
	_ "github.com/goiridium/iridium-specs/sandbox/filters"
	_ "github.com/goiridium/iridium-specs/sandbox/forms"
	_ "github.com/goiridium/iridium-specs/sandbox/layouts"
	_ "github.com/goiridium/iridium-specs/sandbox/misc"
	_ "github.com/goiridium/iridium-specs/sandbox/morefields"
	_ "github.com/goiridium/iridium-specs/sandbox/notifications"
	_ "github.com/goiridium/iridium-specs/sandbox/pages"
	_ "github.com/goiridium/iridium-specs/sandbox/panels"
	_ "github.com/goiridium/iridium-specs/sandbox/reactivity"
	_ "github.com/goiridium/iridium-specs/sandbox/tableactions"
	_ "github.com/goiridium/iridium-specs/sandbox/tables"
	_ "github.com/goiridium/iridium-specs/sandbox/testguide"
	_ "github.com/goiridium/iridium-specs/sandbox/troubleshooting"
	_ "github.com/goiridium/iridium-specs/sandbox/validation"
	_ "github.com/goiridium/iridium-specs/sandbox/widgets"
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
	panels := []*panel.Panel{panel.NewPanel(mux).
		ID("sandbox").
		Path("sandbox").
		PanelItems(examples.Pages()...).
		HideTopBar().
		PanelMiddleware(middleware.Spa)}
	// Examples that are whole panels, each under /sandbox/p/<slug>.
	for _, p := range examples.Panels() {
		panels = append(panels, p.Build(mux, "sandbox/p/"+p.Slug))
	}
	iridium.NewIridiumApp(cfg).
		RegisterPanels(panels...).
		Initialize(mux)
	return mux
}

func main() { serve(newHandler()) }
