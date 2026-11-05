//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Plant -source=displayfields/plant.go
package displayfields

import (
	"time"

	"github.com/iridiumgo/iridium/core/collections"
)

// #region model
type Plant struct {
	ID          uint
	Name        string
	SKU         string
	Status      string // "in_stock", "low_stock" or "sold_out"
	Light       string // "low", "medium" or "bright"
	Price       float64
	Stock       int
	Height      int // cm
	ListedAt    time.Time
	RestockedAt time.Time
	Description string
	CareGuide   string
	Tags        []string
	PetSafe     bool
	Indoor      bool
	Rating      int
	Photo       string
	Gallery     []string
	PotColour   string
	PotColours  []string
	Specs       []collections.Pair[string, string] `gorm:"serializer:json"`
	Sizes       []PlantSize                        `gorm:"serializer:json"`

	SupplierID *uint
	Supplier   *Supplier
}

type PlantSize struct {
	Name    string
	Height  int
	Price   float64
	InStock bool
}

type Supplier struct {
	ID      uint
	Name    string
	Country string
}

// #endregion model
