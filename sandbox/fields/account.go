//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Account
package fields

// Account is the model behind every form field example in the docs.
type Account struct {
	ID       uint
	Name     string
	Username string
	Email    string
	Website  string
	Password string
	Phone    string
	Birthday string
	Quantity int
	Seats    int
	Budget   int
	Search   string
	Bio      string
	Code     string
	City     string
	Cities   []string
	Country  string
	Plan     string
	Tags     []string
	Notes    string
	Active   bool
	Terms    bool
	Volume   float64
	Price    float64
	Drink    string
	Drinks   []string
	Color    string
	Accent   string
}

func (a Account) GetID() uint { return a.ID }
