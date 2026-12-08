package drivers

import (
	"context"
	"errors"
	"log"

	"github.com/goiridium/iridium/core/driver"
)

// Examples for v1/docs/drivers/data/index.md. They compile with the rest of
// the sandbox but aren't served.
func indexSnippets(ctx context.Context) {
	// #region use
	// Lists, searches, sorts and pages through the driver.
	table := Table(planetDriver)
	// Loads and saves one record through it.
	form := Form(planetDriver)
	// #endregion use
	_, _ = table, form

	// #region direct
	pluto, err := planetDriver.FindByID(ctx, "9")
	if errors.Is(err, driver.ErrNotFound) {
		log.Println("no planet 9")
	} else if err == nil {
		pluto.Moons++ // astronomers found another one
		if _, err := planetDriver.Update(ctx, pluto); err != nil {
			log.Println(err)
		}
	}

	page, err := planetDriver.Query(ctx, driver.Query{
		Filters: []driver.Filter{{Name: "Kind", Values: []string{"Gas giant", "Ice giant"}}},
		Sorts:   []driver.Sort{{Field: "Moons", Direction: driver.Descending}},
		Limit:   3,
	})
	// page.Models: Saturn, Jupiter, Uranus. page.Total: 4
	// #endregion direct
	_, _ = page, err
}
