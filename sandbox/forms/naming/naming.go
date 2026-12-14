package naming

import "github.com/goiridium/iridium/core/context/ctxform"

// Examples for the "Naming Components" section of v1/docs/forms/index.md.

func init() {
	demo("forms-binding",
		// #region binding
		FormInput("Name"), // <- Correct, this will bind.
		FormInput("name"), // <- Will not bind.
		FormInput("age"),  // <- Will not bind. Private field.
		// #endregion binding
	)

	demo("forms-slice-binding",
		// #region slice
		FormSwitch("EnabledServices[0]").Label("Email"), // Binds to the first slice element
		FormSwitch("EnabledServices[1]").Label("SMS"),   // Binds to the second slice element
		FormSwitch("EnabledServices[2]").Label("Push"),  // Binds to the third slice element
		// #endregion slice
	)

	demo("forms-array-binding",
		// #region array
		FormSwitch("Channels[0]"), // Binds to the first array element
		FormSwitch("Channels[1]"), // Binds to the second array element
		FormSwitch("Channels[2]"), // Binds to the third array element
		FormSwitch("Channels[3]"), // Silently dropped...
		// #endregion array
	)

	demo("forms-orphaned",
		// #region orphaned
		// Orphaned: Settings has no Over25 field, so it's never saved
		FormSwitch("Over25").
			Live(),
		// Saved to Settings.Age
		FormInput("Age").
			Integer().
			MinValueFn(func(ctx *ctxform.Field[Settings]) (float64, error) {
				// ...but the switch still decides what Age accepts
				if over25, _ := ctx.GetAs[bool]("Over25"); over25 {
					return 25, nil
				}
				return 0, nil
			}),
		// #endregion orphaned
	)
}

// brackets is the unsupported HTML style shown on the page. It's compiled,
// never served.
func brackets() []*SettingsForm {
	f :=
		// #region brackets
		Form().
			Schema(
				FormSwitch("EnabledServices[]"), // Should be element 1
				FormSwitch("EnabledServices[]"), // ...
				FormSwitch("EnabledServices[]"),
			)
		// #endregion brackets
	return []*SettingsForm{f}
}
