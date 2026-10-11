//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Person
package reactivity

// Person is the model behind the reactivity examples in the docs.
type Person struct {
	ID                 uint
	Name               string
	FirstName          string
	LastName           string
	Honorifics         string
	Age                int
	CanDrink           bool
	Statues            []string
	AutoSelectManagers bool
	Job                string
	Description        string
	JobType            string
	Salary             string
	HourlyRate         string
	HoursPerWeek       string
	City               string
	File               string
	Log                string
	UpperCase          bool
	Content            string
	Folder             string
	Files              string
	Make               string
	Models             []string
	Jobs               []string
}

func (p Person) GetID() uint { return p.ID }
