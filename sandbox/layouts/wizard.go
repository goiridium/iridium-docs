package layouts

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
)

// Examples for v1/docs/forms/components/layouts/wizard.md. Each region is
// what the page shows, and the live example below it runs that exact code.

// The alias generator doesn't emit FormWizard/WizardStep yet (they're
// commented out in cmd/alias/templates/form.go, "Coming after V1"), so we
// declare them here.
// If a future `go generate` adds them to profile_iridium.go, delete these.

// #region aliases
// FormWizard is a multi-step form layout.
func FormWizard(name string) *wizard.WizardResolvable[Profile] {
	return wizard.NewWizardResolvable[Profile](name)
}

// WizardStep is one step inside a FormWizard.
func WizardStep(name string) *wizard.WizardStepResolvable[Profile] {
	return wizard.NewWizardStepResolvable[Profile](name)
}

// #endregion aliases

// wizardDemo serves fields as the docs example <slug>.
func wizardDemo(slug string, fields ...field.IFormFieldResolvable[Profile]) {
	demo(slug, fields...)
}

func init() {
	basic :=
		// #region basic
		FormWizard("signup").
			Schema(
				WizardStep("account").
					Label("Account").
					Schema(
						FormInput("Name"),
						FormInput("Email").Email(),
					),
				WizardStep("address").
					Label("Address").
					Schema(
						FormInput("City"),
						FormInput("Country"),
					),
				WizardStep("preferences").
					Label("Preferences").
					Schema(
						FormSelect("Language").
							OptionsUnordered(map[string]string{"en": "English", "fr": "French"}),
						FormSwitch("Newsletter"),
					),
			)
		// #endregion basic
	wizardDemo("wizard-basic", basic)

	stepIcons :=
		// #region icons
		FormWizard("signup").
			Schema(
				WizardStep("account").
					Label("Account").
					Description("Who you are").
					Icon(icons.User).
					Schema(FormInput("Name")),
				WizardStep("address").
					Label("Address").
					Description("Where we ship to").
					Icon(icons.MapPin).
					Schema(FormInput("City")),
				WizardStep("confirm").
					Label("Confirm").
					Description("Check and finish").
					Icon(icons.Check).
					Schema(FormSwitch("Newsletter")),
			)
		// #endregion icons
	wizardDemo("wizard-icons", stepIcons)

	skippable :=
		// #region skippable
		FormWizard("signup").
			Skippable().
			Schema(
				WizardStep("account").
					Label("Account").
					Schema(FormInput("Name")),
				WizardStep("address").
					Label("Address").
					Schema(FormInput("City")),
				WizardStep("preferences").
					Label("Preferences").
					Schema(FormSwitch("Newsletter")),
			)
		// #endregion skippable
	wizardDemo("wizard-skippable", skippable)

	buttonLabels :=
		// #region button-labels
		FormWizard("signup").
			BackLabel("Previous").
			NextLabel("Continue").
			SubmitLabel("Create account").
			Schema(
				WizardStep("account").
					Label("Account").
					Schema(FormInput("Name")),
				WizardStep("contact").
					Label("Contact").
					Schema(FormInput("Email")),
			)
		// #endregion button-labels
	wizardDemo("wizard-button-labels", buttonLabels)

	demoForm("wizard-form-submit-label",
		// #region form-submit-label
		Form().
			SubmitLabel("Create account"). // the wizard's Submit uses it too
			Schema(
				FormWizard("signup").
					Schema(
						WizardStep("account").
							Label("Account").
							Schema(FormInput("Name")),
						WizardStep("contact").
							Label("Contact").
							Schema(FormInput("Email")),
					),
			),
		// #endregion form-submit-label
	)

	validation :=
		// #region validation
		FormWizard("signup").
			Schema(
				WizardStep("account").
					Label("Account").
					Schema(
						FormInput("Name").Required(),
						FormInput("Email").Email().Required(),
					),
				WizardStep("company").
					Label("Company").
					Schema(FormInput("Company")),
				WizardStep("confirm").
					Label("Confirm").
					Schema(FormSwitch("Newsletter")),
			)
		// #endregion validation
	wizardDemo("wizard-validation", validation)

	wizardDemo("wizard-hidden-fn",
		// #region hidden-fn
		FormWizard("signup").
			Schema(
				WizardStep("account").
					Label("Account").
					Schema(
						FormInput("Name"),
						FormSwitch("ShowAddress").
							Label("Ship to me").
							Live(),
					),
				WizardStep("address").
					Label("Address").
					HiddenFn(func(ctx FieldContext) bool {
						// a step sits in "signup", so start there: into "account"
						show, err := Get[bool](ctx, "account/ShowAddress")
						return err != nil || !show
					}).
					Schema(
						FormInput("Street"),
						FormInput("City"),
					),
				WizardStep("confirm").
					Label("Confirm").
					Schema(FormSwitch("Newsletter")),
			),
		// #endregion hidden-fn
	)

	disabled :=
		// #region disabled
		FormWizard("signup").
			Schema(
				WizardStep("account").
					Label("Account").
					Schema(FormInput("Name")),
				WizardStep("company").
					Label("Company").
					Disabled(). // its marker stays, but Next and Back pass over it
					Schema(FormInput("Company")),
				WizardStep("confirm").
					Label("Confirm").
					Schema(FormSwitch("Newsletter")),
			)
		// #endregion disabled
	wizardDemo("wizard-disabled", disabled)

	columns :=
		// #region columns
		FormWizard("signup").
			Schema(
				WizardStep("contact").
					Label("Contact").
					Schema(
						FormGrid("contact-grid").
							SchemaColumnsFixed(2).
							Schema(
								FormInput("Email"),
								FormInput("Phone"),
								FormInput("Website").ColumnSpanFull(),
							),
					),
				WizardStep("address").
					Label("Address").
					Schema(
						FormGrid("address-grid").
							SchemaColumnsFixed(3).
							Schema(
								FormInput("City"),
								FormInput("Province"),
								FormInput("PostalCode"),
							),
					),
			)
		// #endregion columns
	wizardDemo("wizard-columns", columns)

	attributes :=
		// #region attributes
		FormWizard("signup").
			Attributes(templ.Attributes{"data-flow": "signup"}). // on the wizard's container
			Schema(
				WizardStep("account").
					Label("Account").
					Attributes(templ.Attributes{ // on the step's content
						"style": "outline: 2px dashed var(--color-primary-500); outline-offset: 4px;",
					}).
					Schema(FormInput("Name")),
				WizardStep("contact").
					Label("Contact").
					Schema(FormInput("Email")),
			)
		// #endregion attributes
	wizardDemo("wizard-attributes", attributes)

	wizardDemo("wizard-reactivity",
		// #region reactivity
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
				// From the root form: into "signup", then into "profile"
				Set(ctx, "./signup/profile/FirstName", strings.Split(state, " ")[0])
				return state, nil
			}),

		FormWizard("signup").
			Schema(
				WizardStep("profile").
					Label("Profile").
					Schema(
						FormInput("FirstName"),
					),
				WizardStep("company").
					Label("Company").
					Schema(
						FormInput("Company").
							Live().
							AfterStateUpdated(func(state string, ctx FieldContext) (string, error) {
								// From inside "company": up into "signup", then into "profile"
								first, _ := Get[string](ctx, "../profile/FirstName")
								Set(ctx, "JobTitle", first+" works at "+state)
								return state, nil
							}),
						FormInput("JobTitle"),
					),
			),
		// #endregion reactivity
	)
}

// The callback forms. They aren't served, but they compile with everything
// above so they can't drift.
func wizardCallbacks() {
	// #region schema
	FormWizard("signup").
		Schema(
			WizardStep("step-1").
				Schema(
				// Place any form component for your first step here
				),
			WizardStep("step-2").
				Schema(
				// Your second step
				),
		)
	// #endregion schema

	// #region label
	// static
	WizardStep("account").
		Label("Account")

	// callback
	WizardStep("account").
		LabelFn(func(ctx FieldContext) string {
			if model, err := ctx.GetModel(); err == nil && model.ID != 0 {
				return "Your account"
			}
			return "Create an account"
		})
	// #endregion label

	// #region description-fn
	WizardStep("account").
		DescriptionFn(func(ctx FieldContext) string {
			return "Who you are"
		})
	// #endregion description-fn

	// #region icon-fn
	WizardStep("account").
		IconFn(func(ctx FieldContext) *icon.Icon {
			return icons.User
		})
	// #endregion icon-fn

	// #region skippable-fn
	FormWizard("signup").
		SkippableFn(func(ctx FieldContext) bool {
			// let people editing an existing record jump around
			model, err := ctx.GetModel()
			return err == nil && model.ID != 0
		})
	// #endregion skippable-fn

	// #region button-labels-fn
	FormWizard("signup").
		BackLabelFn(func(ctx FieldContext) string {
			return "Previous"
		}).
		NextLabelFn(func(ctx FieldContext) string {
			return "Continue"
		}).
		SubmitLabelFn(func(ctx FieldContext) string {
			if model, err := ctx.GetModel(); err == nil && model.ID != 0 {
				return "Save changes"
			}
			return "Create account"
		})
	// #endregion button-labels-fn

	// #region hidden
	FormWizard("signup").
		Schema(
			WizardStep("account").
				Label("Account").
				Schema(FormInput("Name")),
			WizardStep("billing").
				Label("Billing").
				Hidden(). // no marker, no content
				Schema(FormInput("Company")),
			WizardStep("confirm").
				Label("Confirm").
				Schema(FormSwitch("Newsletter")),
		)
	// #endregion hidden

	// #region disabled-fn
	WizardStep("company").
		DisabledFn(func(ctx FieldContext) bool {
			return true
		})
	// #endregion disabled-fn
}

var _ = wizardCallbacks
