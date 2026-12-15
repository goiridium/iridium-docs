package customization

import (
	"context"
	"embed"
	"log"
	"net/http"
	"os"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/i18n"
)

// Examples for v1/docs/customization/assets.md. Registering an asset changes
// the <head> of every page in the sandbox, so none of these run: they're
// compiled only. (The sandbox's own theme, in main.go, is the one asset it
// registers.)

// #region embed

//go:embed assets
var appAssets embed.FS

func registerAssets() {
	asset.Register(
		asset.CSS("app", appAssets, "assets/app.css"),
		asset.JS("app", appAssets, "assets/app.js").Module(),
	)
	asset.Favicon(appAssets, "assets/favicon.svg")
}

// #endregion embed

func exampleMain() {
	// #region main
	registerAssets() // before the app starts serving

	cfg := config.New()
	cfg.AppKey = os.Getenv("APP_KEY")
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

	app, err := iridium.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	app.RegisterPanels( /* ... */ )
	if err := app.Serve(mux); err != nil {
		log.Fatal(err)
	}
	// #endregion main
}

func registerCSS() {
	// #region css
	asset.Register(
		// Served at /static/registered/app/custom-stylesheet.css
		asset.CSS("custom-stylesheet", appAssets, "assets/app.css"),
		// Linked from the CDN, never served by Iridium
		asset.CSSURL("fontawesome", "https://cdn.example.com/fa.css"),
	)
	// #endregion css
}

func registerJS() {
	// #region js
	asset.Register(
		asset.JS("custom-script", appAssets, "assets/app.js"),       // <script>
		asset.JS("app-module", appAssets, "assets/app.js").Module(), // <script type="module">
		asset.JS("analytics", appAssets, "assets/app.js").Defer(),   // <script defer>
		asset.JSURL("stripe", "https://js.stripe.com/v3/"),          // external
	)

	// Attr adds any attribute to the tag
	asset.Register(
		asset.JSURL("chart-lib", "https://cdn.example.com/chart.min.js").
			Attr("integrity", "sha384-...").
			Attr("crossorigin", "anonymous"),
	)
	// #endregion js
}

func registerPlugin() {
	// #region plugin
	asset.Register(
		asset.CSS("styles", appAssets, "assets/app.css").Package("acme/blog"),
		asset.JS("editor", appAssets, "assets/app.js").Package("acme/blog").Module(),
	)
	// #endregion plugin
}

func registerLazy() {
	// #region lazy
	asset.Register(
		asset.CSS("editor", appAssets, "assets/editor.css").LoadedOnRequest(),
	)
	// #endregion lazy
}

func registerCSSVariables() {
	// #region css-vars
	asset.RegisterCSSVariables(map[string]string{
		"brand-color":      "#0a7cff",
		"background-image": "url(/static/registered/app/bg.jpg)",
	})
	// #endregion css-vars
}

func registerFavicon() {
	// #region favicon
	asset.Favicon(appAssets, "assets/favicon.svg") // served at /favicon.ico
	// or
	asset.FaviconURL("https://cdn.example.com/favicon.ico")
	// #endregion favicon
}

func registerFiles() {
	// #region file
	asset.File("/robots.txt", appAssets, "assets/robots.txt")
	asset.File("/manifest.webmanifest", appAssets, "assets/manifest.webmanifest").
		ContentType("application/manifest+json")
	// #endregion file
}

func registerHead() {
	// #region head
	asset.Register(
		asset.CSS("cjk-fonts", appAssets, "assets/cjk.css").LoadedOnRequest(),
	)

	// Runs on every page render, with the request's context.
	asset.RegisterHead(func(ctx context.Context) templ.Component {
		switch i18n.Locale(ctx) {
		case "ja", "ko", "zh":
			return stylesheet(asset.StyleHref("cjk-fonts"))
		}
		return nil // nothing for this request
	})
	// #endregion head
}

var (
	_ = exampleMain
	_ = registerCSS
	_ = registerJS
	_ = registerPlugin
	_ = registerLazy
	_ = registerCSSVariables
	_ = registerFavicon
	_ = registerFiles
	_ = registerHead
	_ = editorPanel
)
