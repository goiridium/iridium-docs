package filters

import (
	"slices"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

// Examples for v1/docs/tables/filters/select.md.

func init() {
	intro :=
		// #region intro
		SelectFilter("Status").
			Options([]collections.Pair[string, string]{
				{Key: "active", Value: "Active"},
				{Key: "pending", Value: "Pending"},
				{Key: "archived", Value: "Archived"},
			}).
			AboveTable()
		// #endregion intro
	show("filter-select-intro", nil, intro)

	unordered :=
		// #region options-unordered
		SelectFilter("Priority").
			OptionsUnordered(map[string]string{
				"low":    "Low",
				"medium": "Medium",
				"high":   "High",
			}).
			AboveTable()
		// #endregion options-unordered
	show("filter-select-options-unordered", nil, unordered)

	optionsFn :=
		// #region options-fn
		SelectFilter("Priority").
			OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
				// Offer only the priorities some ticket actually has.
				rowsMu.RLock()
				defer rowsMu.RUnlock()
				var options []collections.Pair[string, string]
				for _, p := range []string{"urgent", "high", "medium", "low"} {
					if slices.ContainsFunc(rows, func(t Ticket) bool { return t.Priority == p }) {
						options = append(options, collections.Pair[string, string]{Key: p, Value: p})
					}
				}
				return options, nil
			}).
			AboveTable()
		// #endregion options-fn
	show("filter-select-options-fn", nil, optionsFn)

	{
		f :=
			// #region searchable
			SelectFilter("Status").
				Options(statuses).
				Placeholder("Pick a status...").
				Searchable().
				NoResults("No status by that name").
				AboveTable()
			// #endregion searchable
		show("filter-select-searchable", nil, f)
	}

	{
		f :=
			// #region nullable
			SelectFilter("Status").
				Options(statuses).
				Nullable().
				AboveTable()
			// #endregion nullable
		show("filter-select-nullable", nil, f)
	}

	{
		f :=
			// #region multiple
			SelectFilter("Status").
				Options(statuses).
				Multiple().
				AboveTable()
			// #endregion multiple
		show("filter-select-multiple", nil, f)
	}

	{
		f :=
			// #region single-line
			SelectFilter("Status").
				Options(statuses).
				Multiple().
				SingleLine().
				AboveTable()
			// #endregion single-line
		show("filter-select-single-line", nil, f)
	}

	{
		f :=
			// #region disabled-options
			SelectFilter("Status").
				Options(statuses).
				DisabledOptions([]string{"archived"}).
				AboveTable()
			// #endregion disabled-options
		show("filter-select-disabled-options", nil, f)
	}

	{
		f :=
			// #region icons
			SelectFilter("Priority").
				Options(priorities).
				PrefixIcon(icons.Flag).
				AboveTable()
			// #endregion icons
		show("filter-select-icons", nil, f)
	}

	scrollable :=
		// #region scrollable
		SelectFilter("Status").
			Options(statuses).
			Scrollable()
		// #endregion scrollable
	_ = scrollable

	noScroll :=
		// #region no-scroll
		SelectFilter("Status").
			Options(statuses).
			NoScroll()
		// #endregion no-scroll
	_ = noScroll
}
