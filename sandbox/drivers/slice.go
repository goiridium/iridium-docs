package drivers

import (
	"strings"
	"sync"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
)

// Examples for v1/docs/drivers/data/arrays.md (the slice driver). Each region
// is what the page shows, and the live example below it runs that exact code.

// #region new
var (
	planets   = seedPlanets() // []Planet
	planetsMu sync.RWMutex
)

var planetDriver = slicedriver.NewSliceDriver(&planets, &planetsMu)

// #endregion new

// planetColumns is the table every slice example shows.
func planetTable(d driver.IDriver[Planet]) *PlanetTable {
	return Table(d).
		Columns(
			TextColumn("Name").Sortable().Searchable(),
			BadgeColumn("Kind").Sortable(),
			TextColumn("Moons").Numeric().Sortable(),
		)
}

func init() {
	basic :=
		// #region basic
		Table(planetDriver).
			Columns(
				TextColumn("Name").Sortable().Searchable(),
				BadgeColumn("Kind").Sortable(),
				TextColumn("Moons").Numeric().Sortable(),
			).
			Filters(
				SelectFilter("Kind").Options(kinds),
			)
		// #endregion basic
	demo("slice-driver-basic", basic)

	// Each example below gets its own copy of the planets.
	{
		planets := seedPlanets()
		// #region global-query
		withoutDwarfs := slicedriver.NewSliceDriver(&planets, nil).
			WithGlobalQuery(func(get func(i int) *Planet, n int) []int {
				visible := make([]int, 0, n)
				for i := 0; i < n; i++ {
					if get(i).Kind != "Dwarf" {
						visible = append(visible, i)
					}
				}
				return visible
			})
		// #endregion global-query
		demo("slice-driver-global-query", planetTable(withoutDwarfs))
	}

	{
		planets := seedPlanets()
		// #region filter
		d := slicedriver.NewSliceDriver(&planets, nil).
			// "HasMoons" isn't a field of Planet: the filter decides what it means.
			WithFilter("HasMoons", func(p *Planet, f driver.Filter) bool {
				return p.Moons > 0
			})

		withFilter := Table(d).
			Columns(
				TextColumn("Name"),
				TextColumn("Moons").Numeric(),
			).
			Filters(
				SwitchFilter("HasMoons").Label("Has moons").AboveTable(),
			)
		// #endregion filter
		demo("slice-driver-filter", withFilter)
	}

	{
		planets := seedPlanets()
		// #region search
		d := slicedriver.NewSliceDriver(&planets, nil).
			// Match names that start with the search, rather than contain it.
			WithSearch("Name", func(p *Planet, s driver.Search) bool {
				return strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(s.Value))
			})
		// #endregion search
		demo("slice-driver-search", planetTable(d))
	}

	{
		planets := seedPlanets()
		// #region sort
		order := map[string]int{"Rocky": 1, "Gas giant": 2, "Ice giant": 3, "Dwarf": 4}

		d := slicedriver.NewSliceDriver(&planets, nil).
			// Sort kinds from the Sun outwards, not alphabetically.
			WithSort("Kind", func(a, b *Planet, s driver.Sort) bool {
				if s.Direction.Desc() {
					return order[a.Kind] > order[b.Kind]
				}
				return order[a.Kind] < order[b.Kind]
			})
		// #endregion sort
		demo("slice-driver-sort", planetTable(d))
	}
}

// Snippets that are shown but not served.
func sliceSnippets() {
	// #region ptr
	var moons []*Planet
	var moonsMu sync.RWMutex

	ptrDriver := slicedriver.NewPtrSliceDriver(&moons, &moonsMu)
	// #endregion ptr
	_ = ptrDriver

	// #region outside
	// Reading the slice outside the driver? Take the same lock.
	planetsMu.RLock()
	count := len(planets)
	planetsMu.RUnlock()
	// #endregion outside
	_ = count
}
