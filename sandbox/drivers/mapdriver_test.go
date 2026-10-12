package drivers

import (
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/drivertest"
)

// #region conformance
func TestMapDriver(t *testing.T) {
	drivertest.RunBehaviouralSuite(t, func(t *testing.T) driver.IDriver[drivertest.TestModel] {
		return NewMapDriver[drivertest.TestModel]() // a fresh, empty driver for each test
	})
}

// #endregion conformance

// The comment in the "direct" region of index.go.
func TestIndexQuery(t *testing.T) {
	page, err := planetDriver.Query(t.Context(), driver.Query{
		Filters: []driver.Filter{{Name: "Kind", Values: []string{"Gas giant", "Ice giant"}}},
		Sorts:   []driver.Sort{{Field: "Moons", Direction: driver.Descending}},
		Limit:   3,
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range page.Models {
		names = append(names, p.Name)
	}
	if got := strings.Join(names, ", "); got != "Saturn, Jupiter, Uranus" || page.Total != 4 {
		t.Fatalf("got %s (total %d)", got, page.Total)
	}
}
