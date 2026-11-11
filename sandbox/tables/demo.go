package tables

import (
	"fmt"
	"sync"
	"time"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// rows is the in-memory data every example in this package lists. It lives
// in the reader's browser, so changes last until the page is reloaded.
var (
	rows   = seed()
	rowsMu sync.RWMutex
)

func seed() []Employee {
	statuses := []string{"active", "pending", "archived"}
	names := []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Linus Torvalds", "Margaret Hamilton",
		"Dennis Ritchie", "Barbara Liskov", "Ken Thompson", "Radia Perlman", "Rob Pike", "Frances Allen", "John McCarthy"}
	start := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	out := make([]Employee, len(names))
	for i, n := range names {
		out[i] = Employee{
			ID:        uint(i + 1),
			Name:      n,
			Email:     fmt.Sprintf("user%d@example.com", i+1),
			Status:    statuses[i%len(statuses)],
			Active:    i%3 != 2,
			Amount:    (i + 1) * 125,
			ManagerID: uint(i%3 + 1),
			CreatedAt: start.AddDate(0, 0, i*9),
		}
	}
	return out
}

// getDriver returns a driver over rows.
func getDriver() driver.IDriver[Employee] {
	return slicedriver.NewSliceDriver(&rows, &rowsMu)
}

// demo serves t as the docs example <slug>.
func demo(slug string, t *EmployeeTable) {
	examples.Table(slug, t)
}
