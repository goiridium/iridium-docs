package customization

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/context/ctxAction"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/customization/themes.md.

func init() {
	// A panel's ThemePath only styles that panel, so this one is served. The
	// app-wide and switchable themes below would restyle every example.
	examples.Panel("themes-panel", "books/list", func(mux *http.ServeMux, path string) *panel.Panel {
		return themedPanel(mux, "/"+path).ID("themes-panel")
	})
}

// #region panel
func themedPanel(mux *http.ServeMux, path string) *panel.Panel {
	// Serve the stylesheet from your binary...
	asset.File(path+"/forest.css", appAssets, "assets/forest.css")

	// ...and point the panel at it.
	return panel.NewPanel(mux).
		ID("admin").
		Path(path).
		ThemePath(path+"/forest.css").
		PanelItems(
			example.GetDefaultDashboard(),
			bookResource(),
		).
		PanelMiddleware(middleware.Spa)
}

// #endregion panel

func bookResource() BookResource {
	f := Form(booksDriver).
		Schema(
			FormInput("Title").Required(),
			FormInput("Author").Required(),
			FormSelect("Genre").Options(genres),
			FormInput("Year").Integer(),
			FormSwitch("InStock").Label("In stock"),
		)
	return Resource("Books").
		NavigationIcon(icons.BookOpen).
		Pages(
			ListPage(Table(booksDriver).Columns(
				TextColumn("Title").Sortable(),
				TextColumn("Author"),
				BadgeColumn("Genre"),
				TextColumn("Year").Sortable(),
			)),
			CreatePage(f),
			EditPage(f),
		)
}

func appWideTheme() {
	// #region app-wide
	asset.Register(
		asset.CSS("theme", appAssets, "assets/forest.css"),
	)
	// #endregion app-wide
}

func switchableThemes() {
	// #region switchable
	asset.Register(
		asset.CSS("forest", appAssets, "assets/forest.css").
			Theme("forest").
			DefaultTheme(),
		asset.CSS("ocean", appAssets, "assets/ocean.css").
			Theme("ocean"),
	)
	// #endregion switchable
}

func switchThemeAction() {
	_ = panel.NewHeaderAction("Ocean").
		Callback(func(ctx *ctxAction.Action) error {
			// #region switch-hx
			ctx.AppendHXTrigger("iridium:theme", map[string]string{
				"theme": "ocean", // "default" goes back to Iridium's own
			})
			// #endregion switch-hx
			return nil
		})
}

func noThemeSwitcher(mux *http.ServeMux) *panel.Panel {
	// #region hide-switcher
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		HideThemeSwitcher()
	// #endregion hide-switcher
}

var (
	_ = appWideTheme
	_ = switchableThemes
	_ = switchThemeAction
	_ = noThemeSwitcher
	_ = themeButtons
)
