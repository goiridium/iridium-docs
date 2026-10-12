package filters

import "github.com/iridiumgo/iridium/core/driver"

// Examples for v1/docs/tables/filters/switch.md.

func init() {
	intro :=
		// #region intro
		SwitchFilter("Active").AboveTable()
		// #endregion intro
	show("filter-switch-intro", nil, intro)

	{
		f :=
			// #region checkbox
			SwitchFilter("Active").
				Checkbox().
				AboveTable()
			// #endregion checkbox
		show("filter-switch-checkbox", nil, f)
	}

	// #region custom
	tickets := getDriver().
		WithFilter("Inactive", func(t *Ticket, f driver.Filter) bool {
			return !t.Active
		})

	inactive := SwitchFilter("Inactive").
		Label("Inactive only").
		AboveTable()
	// #endregion custom
	show("filter-switch-custom", tickets, inactive)

	{
		f :=
			// #region default
			SwitchFilter("Active").
				DefaultValue("true").
				AboveTable()
			// #endregion default
		show("filter-switch-default", nil, f)
	}
}
