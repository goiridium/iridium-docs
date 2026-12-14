package columns

import (
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
)

// Examples for v1/docs/tables/columns/index.md, the methods every column
// shares. Each region is what the page shows, and the live example below it
// runs that exact code.

func init() {
	demo("columns-overview",
		// #region overview
		Table(getDriver()).
			Columns(
				ImageColumn("Image"),
				TextColumn("Name"),
				BadgeColumn("Status"),
				TextColumn("Price").Numeric(),
				TextColumn("Stock").Numeric(),
			),
		// #endregion overview
	)

	label :=
		// #region label
		TextColumn("Name").
			Label("Product")
		// #endregion label
	labelFn :=
		// #region label-fn
		TextColumn("Price").
			LabelFn(func(ctx *ctxdriver.Column) (string, error) {
				if ctx.Request.URL.Query().Get("currency") == "eur" {
					return "Price (EUR)", nil
				}
				return "Price (USD)", nil
			})
		// #endregion label-fn
	demo("columns-label", Table(getDriver()).Columns(label, labelFn))

	tooltip :=
		// #region tooltip
		TextColumn("SKU").
			Tooltip("Stock keeping unit, printed on the box")
		// #endregion tooltip
	cellTooltip :=
		// #region cell-tooltip
		TextColumn("Name").
			CellTooltipFn(func(ctx *ctxdriver.TableCell[Product]) (string, error) {
				return ctx.Model.Description, nil
			})
		// #endregion cell-tooltip
	demo("columns-tooltips", Table(getDriver()).Columns(cellTooltip, tooltip, TextColumn("Category")))

	demo("columns-sortable",
		Table(getDriver()).Columns(
			// #region sortable
			TextColumn("Name").
				Sortable(),
			// #endregion sortable
			TextColumn("Category").Sortable(),
			TextColumn("Price").Numeric().Sortable(),
			TextColumn("Stock").Numeric().Sortable(),
		),
	)

	_ =
		// #region sortable-fn
		TextColumn("Stock").
			SortableFn(func(ctx *ctxdriver.Column) (bool, error) {
				return ctx.Request.URL.Query().Get("view") != "compact", nil
			})
		// #endregion sortable-fn

	demo("columns-custom-sort",
		Table(customSortDriver()).Columns(
			TextColumn("Name"),
			BadgeColumn("Status").Sortable(),
		),
	)

	demo("columns-searchable",
		Table(getDriver()).Columns(
			// #region searchable
			TextColumn("Name").
				Searchable(),
			TextColumn("SKU").
				Searchable(),
			// #endregion searchable
			TextColumn("Category"),
		),
	)

	_ =
		// #region searchable-fn
		TextColumn("SKU").
			SearchableFn(func(ctx *ctxdriver.Column) (bool, error) {
				return ctx.Request.URL.Query().Get("view") == "warehouse", nil
			})
		// #endregion searchable-fn

	demo("columns-custom-search",
		Table(customSearchDriver()).Columns(
			TextColumn("Name").Searchable(),
			TextColumn("SKU").Searchable(),
		),
	)

	state :=
		// #region state
		TextColumn("Category").
			State("Hidden") // every cell in this column shows "Hidden"
		// #endregion state
	stateFn :=
		// #region state-fn
		TextColumn("Name").
			StateFn(func(value string, ctx *ctxdriver.TableCell[Product]) (string, error) {
				return strings.ToUpper(value), nil // always uppercase names
			})
		// #endregion state-fn
	demo("columns-state", Table(getDriver()).Columns(stateFn, state))

	demo("columns-toggleable",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			// #region toggleable
			TextColumn("Category").
				Toggleable(),
			TextColumn("SKU").
				HiddenByDefault(),
			// #endregion toggleable
			TextColumn("Price").Numeric().Toggleable(),
		),
	)

	demo("columns-resizable",
		Table(getDriver()).Columns(
			// #region resizable
			TextColumn("Name").
				Resizable(),
			// #endregion resizable
			// #region max-text-width
			TextColumn("Description").
				MaxTextWidth(240).
				Resizable(),
			// #endregion max-text-width
			TextColumn("Category"),
		),
	)

	demo("columns-click-to-copy",
		Table(getDriver()).Columns(
			TextColumn("Name"),
			// #region click-to-copy
			TextColumn("SKU").
				ClickToCopy(),
			// #endregion click-to-copy
			BadgeColumn("Category").ClickToCopy(),
		),
	)

	_ =
		// #region exclude
		TextColumn("Price").
			Exclude() // never rendered, sorted, searched or sent to the browser
		// #endregion exclude
	_ =
		// #region exclude-fn
		TextColumn("Price").
			ExcludeFn(func(ctx *ctxdriver.Column) (bool, error) {
				return ctx.Request.URL.Query().Get("view") == "public", nil
			})
		// #endregion exclude-fn
	_ =
		// #region include-fn
		TextColumn("Price").
			IncludeFn(func(ctx *ctxdriver.Column) (bool, error) {
				return ctx.Request.URL.Query().Get("view") == "admin", nil
			})
		// #endregion include-fn

	cellAttributes :=
		// #region cell-attributes
		TextColumn("Stock").
			Numeric().
			CellAttributesFn(func(ctx *ctxdriver.TableCell[Product]) (templ.Attributes, error) {
				if ctx.Model.Stock < 50 {
					return templ.Attributes{"style": "color: var(--ir-destructive, #dc2626); font-weight: 600"}, nil
				}
				return nil, nil
			})
		// #endregion cell-attributes
	componentAttributes :=
		// #region component-attributes
		BadgeColumn("Category").
			ComponentAttributes(templ.Attributes{
				"style": "text-transform: uppercase; letter-spacing: 0.05em",
			})
		// #endregion component-attributes
	demo("columns-attributes", Table(getDriver()).Columns(TextColumn("Name"), cellAttributes, componentAttributes))

	selectColumnExamples()

}

// customSortDriver sorts statuses by workflow order instead of alphabetically.
func customSortDriver() driver.IDriver[Product] {
	order := map[string]int{"draft": 0, "active": 1, "archived": 2}
	// #region custom-sort
	d := slicedriver.New(&rows, &rowsMu).
		WithSort("Status", func(a, b *Product, sort driver.Sort) bool {
			if sort.Direction == driver.Descending {
				return order[a.Status] > order[b.Status]
			}
			return order[a.Status] < order[b.Status]
		})
	// #endregion custom-sort
	return d
}

// customSearchDriver matches SKUs however they're typed: "1001", "sku1001"
// and "#1001" all find SKU-1001.
func customSearchDriver() driver.IDriver[Product] {
	// #region custom-search
	d := slicedriver.New(&rows, &rowsMu).
		WithSearch("SKU", func(p *Product, search driver.Search) bool {
			digits := strings.Map(func(r rune) rune {
				if unicode.IsDigit(r) {
					return r
				}
				return -1 // drop everything that isn't a digit
			}, search.Value)
			return digits != "" && strings.Contains(p.SKU, digits)
		})
	// #endregion custom-search
	return d
}

// selectColumnExamples serves the SelectColumn example (called from init).
func selectColumnExamples() {
	selectColumn :=
		// #region select
		SelectColumn("Status").
			Options([]Pair{
				{Key: "active", Value: "Active"},
				{Key: "draft", Value: "Draft"},
				{Key: "archived", Value: "Archived"},
			}).
			Required().
			AuthorizeUsing(func(ctx *ctxtable.InlineEdit[Product]) bool {
				return true // the default asks your "update" gate or policy
			}).
			UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[Product]) error {
				ctx.Model.Status = state
				_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
				return err
			})
		// #endregion select
	demo("columns-select", Table(getDriver()).Columns(TextColumn("Name"), selectColumn, BadgeColumn("Category")))

	{
		// #region select-field
		statusSelect := FormSelect("Status").
			Options([]Pair{
				{Key: "active", Value: "Active"},
				{Key: "draft", Value: "Draft"},
				{Key: "archived", Value: "Archived"},
			}).
			NotIn("archived")

		// the same select in your form...
		Form().Schema(statusSelect)

		// ...and in your table
		SelectColumn("Status").
			Field(statusSelect)
		// #endregion select-field
	}
}
