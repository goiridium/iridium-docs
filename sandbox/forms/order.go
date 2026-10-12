//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Order
package forms

// Order is the model behind most examples of v1/docs/forms/index.md.
// The other examples on those pages live in the subpackages next to this
// one (naming, process, relations, report), one model each.

// #region model
// Order is the model our form operates over
type Order struct {
	ID       uint
	Customer string
	Email    string
	Quantity int
	Paid     bool
}

// #endregion model

func (m Order) GetID() uint { return m.ID }
