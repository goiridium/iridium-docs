package relations

import (
	"strconv"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/formstate"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Examples for v1/docs/forms/relationships.md. There's no database in the
// browser, so the live examples load a Person with FillModel; the driver
// snippets at the bottom are compiled but never served.

// ada is the person the live examples start from, as a driver would load her.
func ada(ctx *ctxform.FormSubmit[Person]) (*Person, error) {
	return &Person{
		Name:    "Ada",
		Car:     Car{Make: "Volvo"},
		Company: Company{Name: "Analytical Engines Ltd"},
		Appointments: []Appointment{
			{Name: "Dentist", At: "Tue 10:00"},
			{Name: "Haircut", At: "Fri 15:30"},
		},
		Languages: []Language{{Name: "English"}, {Name: "French"}},
	}, nil
}

// demo serves fields as the docs example <slug>, filled with ada.
func demo(slug string, fields ...field.IFormFieldResolvable[Person]) {
	examples.Form(slug, Form().FillModel(ada).Schema(fields...))
}

func init() {
	demo("relationships-intro",
		// #region intro
		FormInput("Name"),     // Name of the person
		FormInput("Car.Make"), // Make of their car
		// #endregion intro
	)

	demo("relationships-belongs-to",
		// #region belongs-to
		FormInput("Name"),
		FormInput("Company.Name").
			Label("Company").
			ReadOnly(),
		// #endregion belongs-to
	)

	demo("relationships-has-many",
		// #region has-many
		// The first appointment's name
		FormInput("Appointments[0].Name").
			Label("Next appointment"),
		// The second appointment's name
		FormInput("Appointments[1].Name").
			Label("The one after"),
		// #endregion has-many
	)

	demo("relationships-repeater",
		// #region repeater
		// One row per appointment. The repeater's name asks the
		// driver to load Appointments with the person
		FormRepeater("Appointments").
			Schema(
				FormInput("Name"),
				FormInput("At"),
			),
		// #endregion repeater
	)

	demo("relationships-many-to-many",
		// #region many-to-many
		FormInput("Languages[0].Name").
			Label("First language").
			ReadOnly(),
		// #endregion many-to-many
	)
}

// The snippets below need a database, so they're compiled but never served.

func withDriver(personDriver driver.IDriver[Person]) []*PersonForm {
	explicit :=
		// #region explicit
		Form(personDriver).
			Schema(
				FormSelect("CompanyID").
					Label("Company").
					OptionsFn(companyOptions).
					// "CompanyID" doesn't mention Company, so ask for it explicitly
					Relationship(field.Relationship{Name: "Company"}).
					DescriptionFn(func(ctx *ctxform.Field[Person]) (string, error) {
						person, err := ctx.Record()
						if err != nil || person == nil {
							return "", nil
						}
						return "Currently works at " + person.Company.Name, nil
					}),
			)
		// #endregion explicit

	pick :=
		// #region pick-languages
		Form(personDriver).
			Schema(
				FormInput("Name"),
				// Orphaned: Person has no LanguageIDs field
				FormSelect("LanguageIDs").
					Label("Languages").
					Multiple().
					OptionsFn(languageOptions).
					// Load person.Languages for FillState below
					Relationship(field.Relationship{Name: "Languages"}),
			).
			FillState(func(ctx *ctxform.FormSubmit[Person]) error {
				// Tick the languages the person already speaks
				person, err := ctx.Record()
				if err != nil || person == nil {
					return err
				}
				ids := make([]string, 0, len(person.Languages))
				for _, language := range person.Languages {
					ids = append(ids, strconv.FormatUint(uint64(language.ID), 10))
				}
				return ctx.SetStateValue("LanguageIDs", formstate.Present(ids...))
			}).
			Action(func(ctx *ctxform.FormSubmit[Person]) error {
				// Read the picks before saving
				ids, _ := ctx.State().Get("LanguageIDs")
				person, err := ctx.Save() // saves Name
				if err != nil {
					return err
				}
				// e.g. db.Model(person).Association("Languages").Replace(...)
				return replaceLanguages(person, ids.Values())
			})
		// #endregion pick-languages

	return []*PersonForm{explicit, pick}
}

func languageOptions(ctx *ctxform.Field[Person]) ([]Pair, error) {
	return []Pair{{Key: "1", Value: "English"}, {Key: "2", Value: "French"}}, nil
}

func companyOptions(ctx *ctxform.Field[Person]) ([]Pair, error) {
	return []Pair{{Key: "1", Value: "Analytical Engines Ltd"}}, nil
}

func replaceLanguages(*Person, []string) error { return nil }
