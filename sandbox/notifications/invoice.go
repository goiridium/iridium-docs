//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Invoice -source=tableactions/invoice.go
package notifications

import (
	"sync"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"

	"github.com/goiridium/iridium-specs/sandbox/tableactions"
)

// Invoice is the model the examples' table lists; the notifications are
// sent from its header actions.
type Invoice = tableactions.Invoice

var (
	rows = []Invoice{
		{ID: 1, Name: "Ada Lovelace", Status: "pending", Amount: 125},
		{ID: 2, Name: "Grace Hopper", Status: "active", Amount: 250},
		{ID: 3, Name: "Alan Turing", Status: "archived", Amount: 375},
	}
	rowsMu sync.RWMutex
)

func getDriver() driver.IDriver[Invoice] {
	return slicedriver.NewSliceDriver(&rows, &rowsMu)
}
