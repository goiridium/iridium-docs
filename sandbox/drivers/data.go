package drivers

import (
	"github.com/iridiumgo/iridium/core/collections"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// seedPlanets is the data the examples on these pages start from. Every
// example gets its own copy, so editing one doesn't change another.
func seedPlanets() []Planet {
	return []Planet{
		{ID: 1, Name: "Mercury", Kind: "Rocky", Moons: 0},
		{ID: 2, Name: "Venus", Kind: "Rocky", Moons: 0},
		{ID: 3, Name: "Earth", Kind: "Rocky", Moons: 1},
		{ID: 4, Name: "Mars", Kind: "Rocky", Moons: 2},
		{ID: 5, Name: "Jupiter", Kind: "Gas giant", Moons: 95},
		{ID: 6, Name: "Saturn", Kind: "Gas giant", Moons: 146},
		{ID: 7, Name: "Uranus", Kind: "Ice giant", Moons: 28},
		{ID: 8, Name: "Neptune", Kind: "Ice giant", Moons: 16},
		{ID: 9, Name: "Pluto", Kind: "Dwarf", Moons: 5},
		{ID: 10, Name: "Ceres", Kind: "Dwarf", Moons: 0},
		{ID: 11, Name: "Eris", Kind: "Dwarf", Moons: 1},
		{ID: 12, Name: "Haumea", Kind: "Dwarf", Moons: 2},
	}
}

var kinds = []collections.Pair[string, string]{
	{Key: "Rocky", Value: "Rocky"},
	{Key: "Gas giant", Value: "Gas giant"},
	{Key: "Ice giant", Value: "Ice giant"},
	{Key: "Dwarf", Value: "Dwarf"},
}

// demo serves t as the docs example <slug>.
func demo(slug string, t *PlanetTable) {
	examples.Table(slug, t)
}
