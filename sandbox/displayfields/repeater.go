package displayfields

import (
	"github.com/iridiumgo/iridium/core/field/display"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

func init() {
	demo("display-repeater-basic",
		// #region repeater-basic
		DisplayRepeater("Sizes").
			Schema(
				// Each item's fields: PlantSize.Name, PlantSize.Price, ...
				DisplayText("Name"),
				DisplayText("Height").Suffix(" cm"),
				DisplayText("Price").Money("CAD"),
				DisplayIcon("InStock").Label("In stock"),
			).
			ColumnSpanFull(),
		// #endregion repeater-basic
	)

	demo("display-repeater-columns",
		// #region repeater-columns
		DisplayRepeater("Sizes").
			SchemaColumnsFixed(4). // each item's fields side by side
			Schema(
				DisplayBadge("Name").Variant(display.BadgeOutline),
				DisplayText("Height").Suffix(" cm"),
				DisplayText("Price").Money("CAD"),
				DisplayIcon("InStock").Label("In stock"),
			).
			ColumnSpanFull(),
		// #endregion repeater-columns
	)

	empty :=
		// #region repeater-placeholder
		Form().
			Schema(
				DisplayRepeater("Sizes").
					Placeholder("Only one size").
					Schema(DisplayText("Name")),
			)
		// #endregion repeater-placeholder
	examples.View("display-repeater-placeholder", empty.FillModel(seedling))
}
