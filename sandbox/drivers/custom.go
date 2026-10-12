package drivers

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/drivers/data/custom.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	catalogue :=
		// #region catalogue-table
		Table(Catalogue{planets: seedPlanets()}).
			Columns(
				TextColumn("Name").Sortable().Searchable(),
				BadgeColumn("Kind"),
				TextColumn("Moons").Numeric().Sortable(),
			).
			Filters(
				SelectFilter("Kind").Options(kinds),
			)
		// #endregion catalogue-table
	demo("custom-driver-catalogue", catalogue)

	examples.Panel("custom-driver", "planets/list", func(mux *http.ServeMux, path string) *panel.Panel {
		return panel.NewPanel(mux).
			ID("custom-driver").
			Path(path).
			PanelItems(planetResource()).
			PanelMiddleware(middleware.Spa)
	})
}

func planetResource() PlanetResource {
	// #region resource
	d := NewMapDriver(seedPlanets()...)

	form := Form(d).Schema(
		FormInput("Name").Required(),
		FormSelect("Kind").Options(kinds).Required(),
		FormInput("Moons").Integer(),
	)
	edit := EditPage(form)

	planets := Resource("Planets").
		Pages(
			ListPage(
				Table(d).
					Columns(
						TextColumn("Name").Sortable().Searchable(),
						BadgeColumn("Kind").Sortable(),
						TextColumn("Moons").Numeric().Sortable(),
					).
					Filters(SelectFilter("Kind").Options(kinds)).
					ClickRecordPage(edit),
			),
			CreatePage(form),
			edit,
		)
	// #endregion resource
	return planets
}
