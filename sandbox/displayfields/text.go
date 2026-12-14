package displayfields

import "github.com/goiridium/iridium/core/context/ctxform"

func init() {
	demo("display-text-basic",
		// #region text-basic
		DisplayText("Name"),
		DisplayText("SKU"),
		// #endregion text-basic
	)

	demo("display-text-numeric",
		// #region text-numeric
		DisplayText("Stock").Numeric(),                  // 1,280
		DisplayText("Height").Prefix("~").Suffix(" cm"), // ~65 cm
		// #endregion text-numeric
	)

	demo("display-text-money",
		// #region text-money
		DisplayText("Price").Money("CAD"), // CA$34.50
		// #endregion text-money
	)

	demo("display-text-dates",
		// #region text-dates
		DisplayText("ListedAt").Label("Listed").Date(),           // 14 Mar 2026
		DisplayText("RestockedAt").Label("Restocked").DateTime(), // in the app's time zone
		// #endregion text-dates
	)

	demo("display-text-date-layout",
		// #region text-date-layout
		DisplayText("ListedAt").Label("Listed").Date("2006-01-02"),
		DisplayText("RestockedAt").Label("Restocked").DateTime("Mon 2 Jan, 3:04 PM"),
		// #endregion text-date-layout
	)

	demo("display-text-limit",
		// #region text-limit
		DisplayText("Description").
			Limit(60). // hover for the full text
			ColumnSpanFull(),
		// #endregion text-limit
	)

	demo("display-text-list",
		// #region text-list
		DisplayText("Tags"), // one per line
		DisplayText("PotColours").Label("Pot colours").Bulleted(),
		// #endregion text-list
	)

	demo("display-text-url",
		// #region text-url
		DisplayText("CareGuide").
			Label("Care guide").
			URLFn(func(value string, ctx *ctxform.Field[Plant]) (string, error) {
				return value, nil // the value is already an address
			}).
			OpenURLInNewTab(),
		DisplayText("Supplier.Name").
			Label("Supplier").
			URLFn(func(value string, ctx *ctxform.Field[Plant]) (string, error) {
				return "mailto:orders@example.com?subject=" + value, nil
			}),
		// #endregion text-url
	)

	demo("display-text-copyable",
		// #region text-copyable
		DisplayText("SKU").Copyable(), // click to copy
		DisplayText("Price").Money("CAD").Copyable(),
		// #endregion text-copyable
	)
}
