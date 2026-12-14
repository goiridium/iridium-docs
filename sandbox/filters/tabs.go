package filters

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
)

// Examples for v1/docs/tables/filters/tabs.md.

func init() {
	intro :=
		// #region intro
		TabFilter("Status").
			Tabs([]collections.Pair[string, string]{
				{Key: "active", Value: "Active"},
				{Key: "pending", Value: "Pending"},
				{Key: "archived", Value: "Archived"},
			}).
			AboveTable()
		// #endregion intro
	show("filter-tabs-intro", nil, intro)

	{
		f :=
			// #region default-tab
			TabFilter("Status").
				Tabs(statuses).
				DefaultTab("pending").
				AboveTable()
			// #endregion default-tab
		show("filter-tabs-default", nil, f)
	}

	{
		f :=
			// #region required
			TabFilter("Status").
				Tabs(statuses).
				DefaultTab("active").
				Required().
				AboveTable()
			// #endregion required
		show("filter-tabs-required", nil, f)
	}

	// #region sticky
	tickets := getDriver().
		WithFilter("Status", func(t *Ticket, f driver.Filter) bool {
			return f.Get() == "all" || t.Status == f.Get()
		})

	status := TabFilter("Status").
		Tabs([]collections.Pair[string, string]{
			{Key: "all", Value: "All"},
			{Key: "active", Value: "Active"},
			{Key: "pending", Value: "Pending"},
			{Key: "archived", Value: "Archived"},
		}).
		DefaultTab("all").
		Sticky().
		AboveTable()
	// #endregion sticky
	show("filter-tabs-sticky", tickets, status)

	{
		f :=
			// #region multiple
			TabFilter("Priority").
				Tabs(priorities).
				Multiple().
				AboveTable()
			// #endregion multiple
		show("filter-tabs-multiple", nil, f)
	}

	{
		f :=
			// #region tabs-fn
			TabFilter("Status").
				TabsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
					// Count the tickets in each status.
					rowsMu.RLock()
					defer rowsMu.RUnlock()
					counts := map[string]int{}
					for _, t := range rows {
						counts[t.Status]++
					}
					tabs := make([]collections.Pair[string, string], 0, len(statuses))
					for _, s := range statuses {
						label := fmt.Sprintf("%s (%d)", s.Value, counts[s.Key])
						tabs = append(tabs, collections.Pair[string, string]{Key: s.Key, Value: label})
					}
					return tabs, nil
				}).
				AboveTable()
			// #endregion tabs-fn
		show("filter-tabs-fn", nil, f)
	}

	statusMap := collections.NewOrderedMapFromPairs(statuses)
	ordered :=
		// #region tabs-ordered-map
		TabFilter("Status").
			Tabs(statusMap.Items())
		// #endregion tabs-ordered-map
	_ = ordered

	{
		f :=
			// #region shortcuts
			TabFilter("Status").
				Tabs(statuses).
				TabsShortcuts(map[string]string{
					"active":   "Alt+1",
					"pending":  "Alt+2",
					"archived": "Alt+3",
				}).
				AboveTable()
			// #endregion shortcuts
		show("filter-tabs-shortcuts", nil, f)
	}

	{
		f :=
			// #region label
			TabFilter("Status").
				Tabs(statuses).
				Label("Ticket status").
				Description("Only show tickets in this state").
				Tooltip("Click the selected tab again to clear it").
				AboveTable()
			// #endregion label
		show("filter-tabs-label", nil, f)
	}

	{
		f :=
			// #region disabled
			TabFilter("Status").
				Tabs(statuses).
				DefaultTab("active").
				Disabled().
				AboveTable()
			// #endregion disabled
		show("filter-tabs-disabled", nil, f)
	}

	strip :=
		// #region strip-attributes
		TabFilter("Status").
			Tabs(statuses).
			Attributes(map[string]any{"data-testid": "status-tabs"}) // on the tab strip
		// #endregion strip-attributes
	_ = strip

	{
		f :=
			// #region attributes
			TabFilter("Status").
				Tabs(statuses).
				TabsAttributes(map[string]templ.Attributes{
					"archived": {"title": "Tickets nobody works on any more"},
				}).
				AboveTable()
			// #endregion attributes
		show("filter-tabs-attributes", nil, f)
	}
}
