//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Invoice
package tableactions

import "time"

// Invoice is the model behind the examples for v1/docs/tables/actions/.
// Add fields as examples need them, then rerun go generate.
type Invoice struct {
	ID        uint
	Name      string
	Email     string
	Status    string
	Active    bool
	Amount    int
	CreatedAt time.Time
}

func (m Invoice) GetID() uint { return m.ID }
