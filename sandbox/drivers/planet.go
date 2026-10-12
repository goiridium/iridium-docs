//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Planet
package drivers

import "strconv"

// Planet is the model behind the examples for v1/docs/drivers/data/.
type Planet struct {
	ID    uint
	Name  string
	Kind  string // "Rocky", "Gas giant", "Ice giant" or "Dwarf"
	Moons int
}

// #region id-aware
// GetID and SetID make Planet a core.IDAware model: drivers read and write
// its ID through these methods instead of reflection.
func (p Planet) GetID() string {
	return strconv.FormatUint(uint64(p.ID), 10)
}

func (p *Planet) SetID(id string) {
	n, _ := strconv.ParseUint(id, 10, 64)
	p.ID = uint(n)
}

// #endregion id-aware
