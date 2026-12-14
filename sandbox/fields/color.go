package fields

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/fields/color.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormColorPicker("Color")
		// #endregion basic
	demo("color-basic", basic)

	defaultValue :=
		// #region default-value
		FormColorPicker("Color").
			DefaultValue("#2563eb")
		// #endregion default-value
	demo("color-default-value", defaultValue)

	palette :=
		// #region in
		FormColorPicker("Color").
			Description("Red, amber, green or blue: #ef4444, #f59e0b, #22c55e or #3b82f6.").
			In("#ef4444", "#f59e0b", "#22c55e", "#3b82f6")
		// #endregion in
	demo("color-in", palette)

	readOnly :=
		// #region read-only
		FormColorPicker("Color").
			DefaultValue("#2563eb").
			ReadOnly()
		// #endregion read-only
	demo("color-read-only", readOnly)

	demo("color-live",
		// #region live
		FormColorPicker("Color").
			DefaultValue("#2563eb").
			Live().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[Account]) (string, error) {
				// HexColor already checked state is #rrggbb (or empty).
				rgb, err := strconv.ParseUint(strings.TrimPrefix(state, "#"), 16, 32)
				if err != nil {
					return state, nil // empty: leave Accent alone
				}
				// Give Accent the opposite colour: #2563eb becomes #da9a14.
				return state, ctx.Set("Accent", fmt.Sprintf("#%06x", 0xffffff^rgb))
			}),
		FormColorPicker("Accent"),
		// #endregion live
	)
}

// The callback forms and the snippets without a live example. They aren't
// served, but they compile with everything above so they can't drift.
func colorCallbacks() {
	// #region default-value-fn
	FormColorPicker("Color").
		DefaultValueFn(func(ctx *ctxform.Field[Account]) (string, error) {
			return "#2563eb", nil
		})
	// #endregion default-value-fn

	// #region in-fn
	FormColorPicker("Color").
		InFn(func(ctx *ctxform.Field[Account]) (allowed []string, run bool, _ error) {
			return []string{"#ef4444", "#22c55e"}, true, nil
		})
	// #endregion in-fn

	// #region alpha
	FormColorPicker("Color").
		NoImplicitRules(). // the value is no longer #rrggbb
		Attributes(templ.Attributes{
			"alpha":      true,
			"colorspace": "display-p3",
		})
	// #endregion alpha
}

var _ = colorCallbacks
