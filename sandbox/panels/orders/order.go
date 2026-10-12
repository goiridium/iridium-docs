//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Order
package orders

// Order is a second model, so the example panels can list more than one
// resource (the generated aliases allow one model per package).
type Order struct {
	ID       uint
	Number   string
	Customer string
	Status   string
	Total    int
}

func (m Order) GetID() uint { return m.ID }
