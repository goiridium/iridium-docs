package layouts

import (
	"strings"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/layouts/tabs.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormTabs("settings").
			Schema(
				FormTab("location").
					Title("Location").
					Schema(
						FormInput("City"),
						FormInput("Country"),
					),
				FormTab("preferences").
					Title("Preferences").
					Schema(
						FormSwitch("DarkMode"),
						FormSelect("Language").
							OptionsUnordered(map[string]string{"en": "English", "fr": "French"}),
					),
			)
		// #endregion basic
	demo("tabs-basic", basic)

	aside :=
		// #region aside
		FormTabs("settings").
			Aside().
			Schema(
				FormTab("profile").Title("Profile").Schema(
					FormInput("Name"),
					FormTextArea("Bio"),
				),
				FormTab("contact").Title("Contact").Schema(
					FormInput("Email"),
					FormInput("Phone"),
				),
				FormTab("company").Title("Company").Schema(
					FormInput("Company"),
					FormInput("JobTitle"),
				),
			)
		// #endregion aside
	demo("tabs-aside", aside)

	label :=
		// #region label
		FormTabs("settings").
			Label("Settings").
			Schema(
				FormTab("location").Title("Location").Schema(FormInput("City")),
				FormTab("preferences").Title("Preferences").Schema(FormSwitch("DarkMode")),
			)
		// #endregion label
	demo("tabs-label", label)

	tabIcons :=
		// #region icons
		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					PrefixIcon(icons.User).
					Schema(FormInput("Name")),
				FormTab("notifications").
					Title("Notifications").
					PrefixIcon(icons.Bell).
					PostfixIcon(icons.Star).
					Schema(FormSwitch("Newsletter")),
			)
		// #endregion icons
	demo("tabs-icons", tabIcons)

	badges :=
		// #region badges
		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					PrefixText("New").
					Schema(FormInput("Name")),
				FormTab("notifications").
					Title("Notifications").
					PostfixText("3").
					Schema(FormSwitch("Newsletter")),
			)
		// #endregion badges
	demo("tabs-badges", badges)

	disabled :=
		// #region disabled
		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					Schema(FormInput("Name")),
				FormTab("billing").
					Title("Billing").
					Disabled().
					Schema(FormInput("Company")),
			)
		// #endregion disabled
	demo("tabs-disabled", disabled)

	hidden :=
		// #region hidden
		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					Schema(FormInput("Name")),
				FormTab("billing").
					Title("Billing").
					Hidden(). // no tab button, no content
					Schema(FormInput("Company")),
			)
		// #endregion hidden
	demo("tabs-hidden", hidden)

	defaultTab :=
		// #region default-tab
		FormTabs("settings").
			DefaultTab("contact").
			Schema(
				FormTab("profile").
					Title("Profile").
					Schema(FormInput("Name")),
				FormTab("contact").
					Title("Contact").
					Schema(FormInput("Email")),
			)
		// #endregion default-tab
	demo("tabs-default-tab", defaultTab)

	shortcut :=
		// #region shortcut
		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					Shortcut("1").
					Schema(FormInput("Name")),
				FormTab("contact").
					Title("Contact").
					Shortcut("2").
					Schema(FormInput("Email")),
			)
		// #endregion shortcut
	demo("tabs-shortcut", shortcut)

	columns :=
		// #region columns
		FormTabs("settings").
			Schema(
				FormTab("contact").
					Title("Contact").
					SchemaColumnsFixed(2).
					Schema(
						FormInput("Email"),
						FormInput("Phone"),
						FormInput("Website").ColumnSpanFull(),
					),
				FormTab("address").
					Title("Address").
					SchemaColumnsFixed(3).
					Schema(
						FormInput("City"),
						FormInput("Province"),
						FormInput("PostalCode"),
					),
			)
		// #endregion columns
	demo("tabs-columns", columns)

	validation :=
		// #region validation
		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					Schema(FormInput("Name")),
				FormTab("contact").
					Title("Contact").
					Schema(FormInput("Email").Email().Required()),
			)
		// #endregion validation
	demo("tabs-validation", validation)

	demo("tabs-reactivity",
		// #region reactivity
		FormInput("Name").
			Live().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Profile]) (string, error) {
				// From the root form: into "settings", then into "profile"
				ctx.Set("./settings/profile/FirstName", strings.Split(state, " ")[0])
				return state, nil
			}),

		FormTabs("settings").
			Schema(
				FormTab("profile").
					Title("Profile").
					Schema(
						FormInput("FirstName"),
					),
				FormTab("company").
					Title("Company").
					Schema(
						FormInput("Company").
							Live().
							AfterStateUpdated(func(state string, ctx *ctxform.Field[Profile]) (string, error) {
								// From inside "company": up into "settings", then into "profile"
								first, _ := ctx.GetAs[string]("../profile/FirstName")
								ctx.Set("JobTitle", first+" works at "+state)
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
func tabsCallbacks() {
	// #region schema
	FormTabs("settings").
		Schema(
			FormTab("tab-1").
				Schema(
				// Place any form component for your first tab here,
				// and yes, that could be another set of tabs!
				),
			FormTab("tab-2").
				Schema(
				// Your second tab
				),
		)
	// #endregion schema

	// #region aside-fn
	FormTabs("settings").
		AsideFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return false, nil
		})
	// #endregion aside-fn

	// #region title
	// static
	FormTab("profile").
		Title("Profile")

	// callback
	FormTab("profile").
		TitleFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			if model, err := ctx.GetModel(); err == nil && model.Name != "" {
				return model.Name + "'s profile", nil
			}
			return "Profile", nil
		})
	// #endregion title

	// #region prefix-icon-fn
	FormTab("profile").
		PrefixIconFn(func(ctx *ctxform.Field[Profile]) (*icon.Icon, error) {
			return icons.Atom, nil
		})
	// #endregion prefix-icon-fn

	// #region postfix-icon-fn
	FormTab("profile").
		PostfixIconFn(func(ctx *ctxform.Field[Profile]) (*icon.Icon, error) {
			return icons.Atom, nil
		})
	// #endregion postfix-icon-fn

	// #region prefix-text-fn
	FormTab("profile").
		PrefixTextFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			return "35", nil
		})
	// #endregion prefix-text-fn

	// #region postfix-text-fn
	FormTab("notifications").
		PostfixTextFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			return "35", nil
		})
	// #endregion postfix-text-fn

	// #region disabled-fn
	FormTab("billing").
		DisabledFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			// only enable billing once the record exists
			model, err := ctx.GetModel()
			return err != nil || model.ID == 0, nil
		})
	// #endregion disabled-fn

	// #region hidden-fn
	FormTab("billing").
		HiddenFn(func(ctx *ctxform.Field[Profile]) (bool, error) {
			return true, nil
		})
	// #endregion hidden-fn

	// #region default-tab-fn
	FormTabs("settings").
		DefaultTabFn(func(ctx *ctxform.Field[Profile]) (string, error) {
			return "contact", nil
		})
	// #endregion default-tab-fn

	// #region shortcut-fn
	FormTab("profile").
		ShortcutFn(func(ctx *ctxform.Field[Profile]) (*shortcuts.Shortcut, error) {
			return shortcuts.NewShortcut("1"), nil
		})
	// #endregion shortcut-fn
}

var _ = tabsCallbacks
