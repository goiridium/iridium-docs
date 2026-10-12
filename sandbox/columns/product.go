//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Product
package columns

import "time"

// Product is the model behind the examples for v1/docs/tables/columns/.
// Add fields as examples need them, then rerun go generate.
type Product struct {
	ID          uint
	Name        string
	SKU         string
	Description string
	Category    string
	Status      string // "active", "draft" or "archived"
	Featured    bool
	Price       float64
	Stock       int
	Color       string // a hex colour, e.g. "#2563eb"
	Image       string // an image URL; here an inline SVG data: URI
	CreatedAt   time.Time
}

func (m Product) GetID() uint { return m.ID }
