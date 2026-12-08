package displayfields

func init() {
	demo("display-color-basic",
		// #region color-basic
		DisplayColor("PotColour").Label("Pot"),
		DisplayColor("PotColours").Label("Available pots"), // a swatch per colour
		// #endregion color-basic
	)

	demo("display-color-hide-text",
		// #region color-hide-text
		DisplayColor("PotColours").
			Label("Available pots").
			HideText(), // the colour is still in each swatch's tooltip
		// #endregion color-hide-text
	)

	demo("display-color-copyable",
		// #region color-copyable
		DisplayColor("PotColour").
			Label("Pot").
			Copyable(), // click to copy "#c2410c"
		// #endregion color-copyable
	)
}
