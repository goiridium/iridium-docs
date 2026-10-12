//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Profile
package layouts

// Profile is the model behind the examples for v1/docs/forms/components/layouts/.
// Add fields as examples need them, then rerun go generate.
type Profile struct {
	ID          uint
	Name        string
	FirstName   string
	LastName    string
	Email       string
	Phone       string
	Website     string
	Company     string
	JobTitle    string
	Street      string
	City        string
	Province    string
	PostalCode  string
	Country     string
	Bio         string
	Language    string
	DarkMode    bool
	Newsletter  bool
	ShowAddress bool
}

func (m Profile) GetID() uint { return m.ID }
