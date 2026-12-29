package displayfields

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/display"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

func statusVariant(value string, ctx *ctxform.Field[Plant]) (display.BadgeVariant, error) {
	switch value {
	case "sold_out":
		return display.BadgeDestructive, nil
	case "low_stock":
		return display.BadgeSecondary, nil
	}
	return display.BadgePrimary, nil
}

func init() {
	// #region options
	// The options the form's Status select offers too
	statuses := []Pair{
		{Key: "in_stock", Value: "In stock"},
		{Key: "low_stock", Value: "Low stock"},
		{Key: "sold_out", Value: "Sold out"},
	}

	DisplayBadge("Status").Options(statuses) // "low_stock" shows as "Low stock"
	// #endregion options

	view :=
		// #region view
		Form().
			Schema(
				FormCard("Plant").
					SchemaColumnsFixed(3).
					Schema(
						DisplayImage("Photo").Label("").Alt("Monstera").Size("xl").ColumnSpanFull(),
						DisplayText("Name"),
						DisplayText("SKU").Copyable(),
						DisplayBadge("Status").Options(statuses).VariantFn(statusVariant),
						DisplayText("Price").Money("CAD"),
						DisplayText("Stock").Numeric().Suffix(" in stock"),
						DisplayIcon("PetSafe").Label("Pet safe"),
						DisplayBadge("Tags").Variant(display.BadgeOutline),
						DisplayColor("PotColour").Label("Pot"),
						DisplayText("ListedAt").Label("Listed").Date(),
					),
				DisplayKeyValue("Specs").Label("Specifications"),
			)
		// #endregion view
	examples.View("display-view", view.FillModel(monstera))

	mixed :=
		// #region mixed
		Form().
			Schema(
				DisplayBadge("Status").Options(statuses).VariantFn(statusVariant),
				DisplayText("SKU").Inline(),
				FormInput("Name"),
				FormInput("Price"),
			)
		// #endregion mixed
	examples.Form("display-mixed", mixed.FillModel(func(ctx *ctxform.FormSubmit[Plant]) (*Plant, error) {
		return &Plant{ID: 42, Name: "Monstera deliciosa", SKU: "PLT-0042", Status: "low_stock", Price: 34.5}, nil
	}))

	demo("display-related",
		// #region related
		// Plant.Supplier is a *Supplier; GORM loads it with the record
		DisplayText("Supplier.Name").Label("Supplier"),
		DisplayText("Supplier.Country").Label("Ships from"),
		// #endregion related
	)

	demo("display-state",
		// #region state
		DisplayText("StockValue").
			Label("Stock value").
			Money("CAD").
			StateFn(func(ctx *ctxform.Field[Plant]) (string, error) {
				plant, err := ctx.GetModel()
				if err != nil {
					return "", nil
				}
				return fmt.Sprint(plant.Price * float64(plant.Stock)), nil
			}),
		DisplayBadge("Flags").
			StateArrFn(func(ctx *ctxform.Field[Plant]) ([]string, error) {
				plant, err := ctx.GetModel()
				if err != nil {
					return nil, nil
				}
				var flags []string
				if plant.Indoor {
					flags = append(flags, "Indoor")
				}
				if !plant.PetSafe {
					flags = append(flags, "Keep away from pets")
				}
				return flags, nil
			}),
		// #endregion state
	)

	demo("display-format",
		// #region format
		DisplayBadge("Status").
			FormatFn(func(value string, ctx *ctxform.Field[Plant]) (string, error) {
				return strings.ReplaceAll(value, "_", " "), nil // "low_stock" reads "low stock"
			}),
		DisplayText("Height").
			FormatFn(func(value string, ctx *ctxform.Field[Plant]) (string, error) {
				cm, err := strconv.Atoi(value)
				return fmt.Sprintf("%.2f m", float64(cm)/100), err // "65" reads "0.65 m"
			}),
		// #endregion format
	)

	placeholder :=
		// #region placeholder
		Form().
			SchemaColumnsFixed(2).
			Schema(
				DisplayText("Name"),
				DisplayText("Description").Placeholder("No description yet"),
				DisplayBadge("Tags").Placeholder("Untagged"),
				DisplayText("Supplier.Name").Label("Supplier").Placeholder("No supplier"),
				DisplayText("SKU"), // no placeholder: shows nothing
			)
		// #endregion placeholder
	examples.View("display-placeholder", placeholder.FillModel(seedling))

	demo("display-common",
		// #region common
		DisplayText("Height").
			Suffix(" cm").
			Tooltip("Measured from the top of the pot").
			Description("Plants are measured as they ship"),
		DisplayText("SKU").
			Label("Stock code").
			Inline(), // label beside the value
		DisplayText("Indoor").
			VisibleFn(func(ctx *ctxform.Field[Plant]) (bool, error) {
				return false, nil // leave out what a user may not see
			}),
		// #endregion common
	)
}
