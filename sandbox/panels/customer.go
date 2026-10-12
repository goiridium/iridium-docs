//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Customer
package panels

// Customer is the model behind the resources the panels on
// v1/docs/panels/ show. Add fields as examples need them, then rerun
// go generate.
type Customer struct {
	ID      uint
	Name    string
	Email   string
	Company string
	Plan    string
}

func (m Customer) GetID() uint { return m.ID }
