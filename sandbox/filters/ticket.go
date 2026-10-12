//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Ticket
package filters

import "time"

// Ticket is the model behind the examples for v1/docs/tables/filters/.
// Add fields as examples need them, then rerun go generate.
type Ticket struct {
	ID        uint
	Name      string
	Email     string
	Status    string
	Priority  string
	Active    bool
	Amount    int
	CreatedAt time.Time
}

func (m Ticket) GetID() uint { return m.ID }
