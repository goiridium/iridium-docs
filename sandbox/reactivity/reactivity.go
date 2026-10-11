package reactivity

import (
	"embed"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

// Examples for v1/docs/forms/reactivity.md. Each region is what the page
// shows, and the live example below it runs that exact code.

//go:embed logs
var logFiles embed.FS

func init() {
	uppercase :=
		// #region uppercase
		// Will run `AfterStateUpdated` if a user changes the `Name`
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				return strings.ToUpper(state), nil
			})
		// #endregion uppercase
	demo("reactivity-uppercase", uppercase)

	demo("reactivity-validation",
		// #region validation
		FormSelect("File").
			Live().
			Required().
			OptionsFn(func(ctx FieldContext) []Pair {
				files, err := logFiles.ReadDir("logs")
				if err != nil {
					return nil
				}
				options := make([]Pair, 0, len(files))
				for _, file := range files {
					if !file.IsDir() {
						options = append(options, Pair{Key: file.Name(), Value: file.Name()})
					}
				}
				return options
			}).
			// Iridium ALWAYS makes sure `state` passes whatever rules are attached to this FormSelect
			// before running this function. It just straight up skips it if it doesnt.
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				if state == "" {
					return "", nil
				}
				content, err := logFiles.ReadFile("logs/" + state)
				if err != nil {
					return "", nil
				}
				Set(ctx, "Log", string(content))
				return state, nil
			}),
		FormTextArea("Log").
			Resizable().
			ReadOnly().
			HiddenFn(func(ctx FieldContext) bool {
				val, err := Get[string](ctx, "File")
				return err != nil || val == ""
			}),
		// #endregion validation
	)

	casting :=
		// #region casting
		// - With Type Casting -
		// Defining the form input as an integer will cause the
		// callback to receive an `int` instead of a `string`
		FormInput("Age").
			Integer().
			Live().
			DefaultValue(1). // Accepts an int here
			AfterStateUpdated(func(state int, ctx FieldContext) (int, error) {
				return state + 1, nil // Nice!
			})
		// #endregion casting
	demo("reactivity-casting", casting)

	demo("reactivity-set",
		// #region set
		// Here, when a user enters their name into the "Name" field,
		// it will automatically grab their last name and set the "LastName" field
		FormInput("Name").
			Live(). // <- Live indicates this field should trigger a request to the server when interacted with.
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				names := strings.Split(state, " ")
				if len(names) < 2 {
					return state, nil
				}

				Set[string](ctx, "LastName", names[1])
				return state, nil
			}),
		FormInput("LastName").
			ReadOnly(),
		// #endregion set
	)

	demo("reactivity-set-int",
		// #region set-int
		FormInput("Age").
			Integer(),

		FormSwitch("CanDrink").
			Live().
			AfterStateUpdated(func(state bool, ctx FieldContext) (bool, error) {
				if state {
					Set[int](ctx, "Age", 18)
				}
				return state, nil
			}),
		// #endregion set-int
	)

	demo("reactivity-set-array",
		// #region set-array
		FormSelect("Statues").
			Multiple(). // Multiple changes `Statues` type from `string` to `[]string`
			OptionsUnordered(map[string]string{"joe": "Joe", "miranda": "Miranda", "larry": "Larry"}),

		FormSwitch("AutoSelectManagers").
			Live().
			AfterStateUpdated(func(state bool, ctx FieldContext) (bool, error) {
				if state {
					Set[[]string](ctx, "Statues", []string{"joe", "miranda"})
				}
				return state, nil
			}),
		// #endregion set-array
	)

	// #region get
	honorifics := map[string]string{
		"mr": "Mr", "mrs": "Mrs", "trh": "The Right Honourable",
	}

	honorific := FormSelect("Honorifics").
		OptionsUnordered(honorifics)

	// We'll automatically prepend the user's chosen honorific to their name!
	name := FormInput("Name").
		Live().
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			val, err := Get[string](ctx, "Honorifics")
			if err != nil {
				return state, err
			}

			honor, ok := honorifics[val]
			if !ok || strings.HasPrefix(state, honor+" ") {
				return state, nil
			}

			return honor + " " + state, nil
		})
	// #endregion get
	demo("reactivity-get", honorific, name)

	// #region callbacks
	jobs := map[string]string{
		"full_time": "Full Time", "part_time": "Part Time",
	}

	job := FormSelect("Job").
		Live().
		OptionsUnordered(jobs)

	// Label will be "Description for Full Time jobs"
	// or "Description for Part Time jobs" depending on the user's selection.
	// No selection means a label of "Description"
	description := FormTextArea("Description").
		LabelFn(func(ctx FieldContext) string {
			val, err := Get[string](ctx, "Job")
			if err != nil {
				return "Description"
			}

			text, ok := jobs[val]
			if !ok {
				return "Description"
			}

			return fmt.Sprintf("Description for %s jobs", text)
		})
	// #endregion callbacks
	demo("reactivity-callbacks", job, description)

	demo("reactivity-path-inward",
		// #region path-inward
		// If a user updates "Name", it will grab their last name and set the "LastName" field
		// inside the "Details" grid. Note the pathing
		FormInput("Name").
			Live().
			AfterStateUpdated(func(value string, ctx FieldContext) (string, error) {
				names := strings.Split(value, " ")
				if len(names) < 2 {
					return value, nil // Do nothing if no space between names
				}
				Set(ctx, "./Details/LastName", names[1])
				return value, nil
			}),

		FormGrid("Details").
			Schema(
				// Automatically set whenever a user types in the "Name" field
				FormInput("LastName"),
			),
		// #endregion path-inward
	)

	demo("reactivity-path-outward",
		// #region path-outward
		// We'll have a user enter their age,
		// then toggle a `CanDrink` switch for them
		FormGrid("Details").
			Schema(
				FormInput("Age").
					Live().
					Integer(). // Mark this as a integer
					AfterStateUpdated(func(value int, ctx FieldContext) (int, error) {
						over17 := value > 17
						Set(ctx, "../CanDrink", over17)
						return value, nil
					}),
			),
		FormSwitch("CanDrink"),
		// #endregion path-outward
	)

	demo("reactivity-path-relative",
		// #region path-relative
		// We'll have a user enter their age,
		// then toggle a `CanDrink` switch for them
		FormGrid("Details").
			Schema(
				FormInput("Age").
					Live().
					Integer(). // Mark this as a number input
					AfterStateUpdated(func(value int, ctx FieldContext) (int, error) {
						over17 := value > 17

						// Note! -> Can directly reference the `CanDrink` field here.
						// A good heuristic is layout schemas are considered like directories!
						Set(ctx, "CanDrink", over17)
						return value, nil
					}),
				FormSwitch("CanDrink"),
			),
		// #endregion path-relative
	)

	demo("reactivity-chains",
		// #region chains
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				Set(ctx, "City", "Toronto")
				return state, nil
			}),
		FormInput("City").
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				// This `AfterStateUpdated` method was fired when you changed the
				// value of this field in `AfterStateUpdated` method inside
				// of the name field. `state` is now "Toronto", and upper-casing
				// it here shows you this hook ran.
				return strings.ToUpper(state), nil
			}),
		// #endregion chains
	)

	trigger :=
		// #region live-trigger
		FormInput("Name").
			Live().
			Attributes(templ.Attributes{"hx-trigger": "blur"})
		// #endregion live-trigger
	demo("reactivity-live-trigger", trigger)

	validation :=
		// #region live-validation
		// Entering a name that doesn't end in "Smith" will trigger a validation error
		// on the "Name" field as the user types.
		FormInput("Name").
			Live().
			EndsWith("Smith")
		// #endregion live-validation
	demo("reactivity-live-validation", validation)

	demo("reactivity-rerender",
		// #region rerender
		// Will display a different form grid based on the selected option.
		// The `Live` call here will re-evaluate
		// the `VisibleFn` function on each render.
		FormSelect("JobType").
			Live().
			OptionsUnordered(map[string]string{
				"full_time": "Full Time", "part_time": "Part Time",
			}),

		// Only show if JobType is "full_time"
		FormGrid("FullTimeInfo").
			VisibleFn(func(ctx FieldContext) bool {
				val, err := Get[string](ctx, "JobType")
				if err != nil {
					return false
				}
				return val == "full_time"
			}).
			Schema(
				FormInput("Salary").Number(),
			),

		// Only show if JobType is "part_time"
		FormGrid("PartTimeInfo").
			VisibleFn(func(ctx FieldContext) bool {
				val, err := Get[string](ctx, "JobType")
				if err != nil {
					return false
				}
				return val == "part_time"
			}).
			Schema(
				FormInput("HourlyRate").Number(),
				FormInput("HoursPerWeek").Number(),
			),
		// #endregion rerender
	)
}

// The examples that only illustrate an API. They aren't served, but they
// compile with everything above so they can't drift.
func reactivityExamples(ctx FieldContext) {
	// #region no-casting
	// Age should be an integer here. Lets see an example without Iridium's type casting.

	// - No Type Casting -
	// Default type for a FormInput is `string`,
	// hence `string` is passed to the callback and accepted as a default value
	FormInput("Age").
		DefaultValue("1"). // Requires a string here - which is not ideal for an int
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			age, err := strconv.Atoi(state)
			if err != nil {
				return state, err
			}
			return strconv.Itoa(age + 1), nil // Messy...
			// Why is all this casting necessary? it's just an int!
		})
	// #endregion no-casting

	// #region order
	// ❌Not Recommended
	// Your `Integer` method was called after your `AfterStateUpdated` method,
	// which prevents Iridium from correctly casting the value to an `int`
	// This still works, but now you have to cast it yourself.
	FormInput("Age").
		DefaultValue("1"). // Requires a string here - which is not ideal.
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			age, _ := strconv.Atoi(state)
			return strconv.Itoa(age + 1), nil // Messy...
		}).
		Integer() // Should be before AfterStateUpdated & DefaultValue

	// Correct ✅
	FormInput("Age").
		Integer().
		DefaultValue(1). // Accepts an int here
		AfterStateUpdated(func(state int, ctx FieldContext) (int, error) {
			return state + 1, nil // Nice!
		})
	// #endregion order

	// #region set-types
	// Explicit
	Set[string](ctx, "LastName", "Smith")                                                     // Accepts a string
	Set[int](ctx, "Age", 25)                                                                  // Accepts an int
	Set[[]time.Time](ctx, "DaysOff", []time.Time{time.Now(), time.Now().Add(24 * time.Hour)}) // Accepts []time.Time

	// Example of inferred type
	Set(ctx, "Statues", []bool{true, false, true})
	// #endregion set-types

	// #region get-raw
	GetRaw[string](ctx, "Name")
	// #endregion get-raw

	// #region why-validate
	FormSelect("Folder").
		OptionsUnordered(map[string]string{"folderA": "Folder A", "folderB": "Folder B"})

	FormFileUpload("Files").
		PathFn(func(ctx FieldContext) string {
			path, err := Get[string](ctx, "Folder")
			if err != nil {
				return "folderA"
			}
			return path
		})
	// #endregion why-validate

	// #region ctx-set
	// Will run `AfterStateUpdated` if a user changes the `Name`
	FormInput("Name").
		Live().
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			// get the first & last names
			names := strings.Split(state, " ")
			// set the "FirstName" field to the first name
			ctx.Set("FirstName", names[0])
			return state, nil
		})

	// The value of `FirstName` is updated via
	// the `ctx.Set` function inside name's AfterStateUpdated callback
	FormInput("FirstName").
		Label("First Name")
	// #endregion ctx-set

	// #region ctx-set-arr
	// Will automatically select all the models for a particular
	// car make, when the make is typed in
	FormInput("Make").
		Live().
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			// Example method
			ids := GetModelIdsByCarMake(state)

			ctx.SetArr("Models", ids)
			return state, nil
		})

	// This field contains all the models
	FormSelect("Models").
		Multiple()
	// #endregion ctx-set-arr

	// #region ctx-get
	FormSwitch("UpperCase").
		Label("Upper case all content?")

	FormTextArea("Content").
		Live().
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			if upper, _ := ctx.Get("UpperCase"); upper == "true" {
				return strings.ToUpper(state), nil
			}
			return state, nil
		})
	// #endregion ctx-get

	// #region ctx-get-arr
	// This form field could have many values
	FormSelect("Jobs").
		Multiple()

	// We'll always make the first line of content be a list of the jobs selected.
	FormTextArea("Content").
		Live().
		AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
			jobs, _ := ctx.GetArr("Jobs")

			if len(jobs) > 0 {
				state = "Write up on the following jobs: " + strings.Join(jobs, ", ") + "\n" + state
			}
			return state, nil
		})
	// #endregion ctx-get-arr
}

var _ = reactivityExamples

// GetModelIdsByCarMake stands in for a lookup in your own data.
func GetModelIdsByCarMake(make string) []string {
	return map[string][]string{"honda": {"civic", "accord"}, "toyota": {"corolla", "camry"}}[strings.ToLower(make)]
}
