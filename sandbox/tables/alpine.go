package tables

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/blocks/config"
)

// Examples for v1/docs/tables/alpine.md.

func init() {
	licorice :=
		// #region search-action
		Table(getDriver()).
			Columns(
				TextColumn("Name").Searchable(),
				TextColumn("Email").Searchable(),
			).
			HeaderActions(
				// Clicking this header action updates your search to be
				// 'grace' on the client.
				// Since our table component has a watch set for that variable
				// clicking will automatically perform that search for you!
				HeaderAction("find-grace").
					Label("Find Grace").
					Style(config.ButtonStyleGhost).
					Icon(icons.Search).
					Attributes(map[string]any{
						"@click": "search = search == '' ? 'grace' : ''",
					}),
			)
		// #endregion search-action
	demo("alpine-search-action", licorice)

	pages :=
		// #region per-page-action
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
			).
			PerPage([]uint{5, 10, 25}).
			HeaderActions(
				HeaderAction("show-all").
					Label("Show everyone").
					Attributes(map[string]any{
						"@click": "perPage = 25",
						"x-show": "perPage < 25",
					}),
			)
		// #endregion per-page-action
	demo("alpine-per-page-action", pages)
}
