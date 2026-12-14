package filters

import (
	"strings"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
)

// Examples for v1/docs/tables/filters/index.md. Each region is what the page
// shows, and the live example below it runs that exact code.

// statuses and priorities are the options the examples on these pages offer.
var (
	statuses = []collections.Pair[string, string]{
		{Key: "active", Value: "Active"},
		{Key: "pending", Value: "Pending"},
		{Key: "archived", Value: "Archived"},
	}
	priorities = []collections.Pair[string, string]{
		{Key: "low", Value: "Low"},
		{Key: "medium", Value: "Medium"},
		{Key: "high", Value: "High"},
	}
)

func init() {
	gettingStarted :=
		// #region getting-started
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				BadgeColumn("Status"),
				TextColumn("Active"),
			).
			Filters(
				SelectFilter("Status").
					Options([]collections.Pair[string, string]{
						{Key: "active", Value: "Active"},
						{Key: "pending", Value: "Pending"},
						{Key: "archived", Value: "Archived"},
					}),
				SwitchFilter("Active"),
			)
		// #endregion getting-started
	demo("filters-getting-started", gettingStarted)

	// #region custom-query
	tickets := getDriver().
		// Match any part of the name, ignoring case.
		WithFilter("Name", func(t *Ticket, f driver.Filter) bool {
			return strings.Contains(strings.ToLower(t.Name), strings.ToLower(f.Get()))
		}).
		// A filter that names no field at all.
		WithFilter("Large", func(t *Ticket, f driver.Filter) bool {
			return t.Amount >= 1000
		})

	customQuery := Table(tickets).
		Columns(
			TextColumn("Name"),
			TextColumn("Amount"),
		).
		Filters(
			TextFilter("Name").AboveTable(),
			SwitchFilter("Large").Label("Large orders only").AboveTable(),
		)
	// #endregion custom-query
	demo("filters-custom-query", customQuery)

	show("filters-positions", nil,
		// #region positions
		// Above the table.
		TextFilter("Email").AboveTable(),
		// In the table's header, next to the search bar.
		SelectFilter("Status").Options(statuses).Pinned(),
		// In the filter popover.
		SwitchFilter("Active").InFilterModal(),
		// No position: in the filter popover too.
		SelectFilter("Priority").Options(priorities),
		// #endregion positions
	)

	{
		f :=
			// #region label
			SelectFilter("Status").
				Options(statuses).
				Label("Ticket status").
				Description("Only show tickets in this state").
				Tooltip("Picks one status at a time").
				AboveTable()
			// #endregion label
		show("filters-label", nil, f)
	}

	{
		f :=
			// #region inline
			SelectFilter("Status").
				Options(statuses).
				Inline().
				AboveTable()
			// #endregion inline
		show("filters-inline", nil, f)
	}

	{
		f :=
			// #region disabled
			SelectFilter("Status").
				Options(statuses).
				DefaultValue("active").
				Disabled().
				AboveTable()
			// #endregion disabled
		show("filters-disabled", nil, f)
	}

	hidden :=
		// #region hidden
		SelectFilter("Status").
			Options(statuses).
			Hidden()
		// #endregion hidden
	_ = hidden

	attributes :=
		// #region attributes
		TextFilter("Email").
			Attributes(map[string]any{
				"spellcheck":  "false",
				"data-testid": "email-filter",
			})
		// #endregion attributes
	_ = attributes

	{
		f :=
			// #region default-value
			SelectFilter("Status").
				Options(statuses).
				DefaultValue("pending").
				AboveTable()
			// #endregion default-value
		show("filters-default-value", nil, f)
	}

	defaultValueArr :=
		// #region default-value-arr
		SelectFilter("Status").
			Options(statuses).
			Multiple().
			DefaultValueArr([]string{"active", "pending"}).
			AboveTable()
		// #endregion default-value-arr
	show("filters-default-value-arr", nil, defaultValueArr)

	defaultValueFn :=
		// #region default-value-fn
		SelectFilter("Status").
			Options(statuses).
			DefaultValueFn(func(ctx *ctxdriver.Column) (string, error) {
				// Resolved on each request, e.g. from the signed-in user
				return "pending", nil
			})
		// #endregion default-value-fn
	_ = defaultValueFn

	show("filters-hide-from-active", nil,
		// #region hide-from-active
		SelectFilter("Status").
			Options(statuses).
			HideFromActiveFilters().
			AboveTable(),
		SelectFilter("Priority").
			Options(priorities).
			AboveTable(),
		// #endregion hide-from-active
	)
}
