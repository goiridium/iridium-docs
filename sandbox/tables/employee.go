//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Employee
package tables

import "time"

// Employee is the model behind the examples for v1/docs/tables/index.md, data_source.md, live.md, alpine.md.
// Add fields as examples need them, then rerun go generate.
type Employee struct {
	ID        uint
	Name      string
	Email     string
	Status    string
	Active    bool
	Amount    int
	ManagerID uint
	CreatedAt time.Time
}

func (m Employee) GetID() uint { return m.ID }
