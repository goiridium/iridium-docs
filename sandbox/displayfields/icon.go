package displayfields

import (
	"fmt"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/display"
)

func init() {
	demo("display-icon-bool",
		// #region icon-bool
		DisplayIcon("Indoor"),                    // true: a green check
		DisplayIcon("PetSafe").Label("Pet safe"), // false: a red cross
		// #endregion icon-bool
	)

	demo("display-icon-icon",
		// #region icon-icon
		DisplayIcon("Light").
			IconFn(func(value string, ctx *ctxform.Field[Plant]) (*icon.Icon, error) {
				switch value {
				case "bright":
					return icons.Sun, nil
				case "medium":
					return icons.CloudSun, nil
				}
				return nil, nil // shows the value's text
			}),
		DisplayIcon("Indoor").
			Label("Ships boxed").
			Icon(icons.Package),
		// #endregion icon-icon
	)

	demo("display-icon-tone",
		// #region icon-tone
		DisplayIcon("Light").
			Icon(icons.Sun).
			Tone(display.ToneWarning),
		DisplayIcon("Status").
			Icon(icons.Truck).
			ToneFn(func(value string, ctx *ctxform.Field[Plant]) (display.Tone, error) {
				switch value {
				case "sold_out":
					return display.ToneDanger, nil
				case "low_stock":
					return display.ToneWarning, nil
				}
				return display.ToneSuccess, nil
			}),
		// #endregion icon-tone
	)

	demo("display-icon-size",
		// #region icon-size
		DisplayIcon("Indoor").Size("sm"),
		DisplayIcon("PetSafe").Label("Pet safe").Size("xl"),
		// #endregion icon-size
	)

	demo("display-icon-rating",
		// #region icon-rating
		DisplayIcon("Rating").
			StateArrFn(func(ctx *ctxform.Field[Plant]) ([]string, error) {
				plant, err := ctx.GetModel()
				if err != nil {
					return nil, nil
				}
				stars := make([]string, 5)
				for i := range stars {
					stars[i] = fmt.Sprint(i < plant.Rating) // "true" or "false"
				}
				return stars, nil
			}).
			FormatFn(func(value string, ctx *ctxform.Field[Plant]) (string, error) {
				if value == "true" {
					return "Star", nil // what a screen reader hears
				}
				return "No star", nil
			}).
			Icon(icons.Star).
			ToneFn(func(value string, ctx *ctxform.Field[Plant]) (display.Tone, error) {
				if value == "true" {
					return display.ToneWarning, nil
				}
				return display.ToneMuted, nil
			}),
		// #endregion icon-rating
	)
}
