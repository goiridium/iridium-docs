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
			IconFn(func(value string, ctx *ctxform.Field[Plant]) *icon.Icon {
				switch value {
				case "bright":
					return icons.Sun
				case "medium":
					return icons.CloudSun
				}
				return nil // shows the value's text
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
			ToneFn(func(value string, ctx *ctxform.Field[Plant]) display.Tone {
				switch value {
				case "sold_out":
					return display.ToneDanger
				case "low_stock":
					return display.ToneWarning
				}
				return display.ToneSuccess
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
			StateArrFn(func(ctx *ctxform.Field[Plant]) []string {
				plant, err := ctx.GetModel()
				if err != nil {
					return nil
				}
				stars := make([]string, 5)
				for i := range stars {
					stars[i] = fmt.Sprint(i < plant.Rating) // "true" or "false"
				}
				return stars
			}).
			FormatFn(func(value string, ctx *ctxform.Field[Plant]) string {
				if value == "true" {
					return "Star" // what a screen reader hears
				}
				return "No star"
			}).
			Icon(icons.Star).
			ToneFn(func(value string, ctx *ctxform.Field[Plant]) display.Tone {
				if value == "true" {
					return display.ToneWarning
				}
				return display.ToneMuted
			}),
		// #endregion icon-rating
	)
}
