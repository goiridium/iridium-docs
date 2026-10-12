//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Signup
package validation

import "time"

// Signup is the model behind the examples for v1/docs/forms/validation.md.
// Add fields as examples need them, then rerun go generate.
type Signup struct {
	ID                   uint
	Name                 string
	Username             string
	Country              string
	PostalCode           string
	ContactBy            string
	Contact              string
	Age                  int
	Jobs                 string
	Website              string
	IsBusiness           bool
	VATNumber            string
	Email                string
	Phone                string
	PIN                  string
	Nickname             string
	Code                 string
	CodeBail             string
	Tags                 []string
	Terms                bool
	Taxed                bool
	Appointment          time.Time
	Price                string
	Pack                 string
	Year                 string
	Discount             string
	Server               string
	SKU                  string
	Metadata             string
	Coupon               string
	Handle               string
	Password             string
	PasswordConfirmation string
	MinGuests            int
	MaxGuests            int
}

func (m Signup) GetID() uint { return m.ID }
