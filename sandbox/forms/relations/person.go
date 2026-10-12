//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Person
package relations

// Person is the model behind v1/docs/forms/relationships.md and the
// relationship example of v1/docs/forms/index.md. The gorm tags are plain
// struct tags: the examples run without a database.

// #region models
type Person struct {
	ID   uint `gorm:"primaryKey"`
	Name string

	// Has one: the cars table holds the person_id
	Car Car

	// Belongs to: people.company_id points at a company
	CompanyID uint
	Company   Company

	// Has many: every appointment holds a person_id
	Appointments []Appointment

	// Many to many: joined through a person_languages table
	Languages []Language `gorm:"many2many:person_languages;"`
}

type Car struct {
	ID       uint `gorm:"primaryKey"`
	PersonID uint // foreign key
	Make     string
}

type Company struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

type Appointment struct {
	ID       uint `gorm:"primaryKey"`
	PersonID uint // foreign key
	Name     string
	At       string // e.g. "Tue 10:00"
}

type Language struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

// #endregion models
