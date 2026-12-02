package filters

import (
	"strings"
	"time"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/driver"
)

// Examples for v1/docs/tables/filters/text.md.

func init() {
	intro :=
		// #region intro
		TextFilter("Name").AboveTable()
		// #endregion intro
	show("filter-text-intro", nil, intro)

	// #region contains
	tickets := getDriver().
		WithFilter("Name", func(t *Ticket, f driver.Filter) bool {
			return strings.Contains(strings.ToLower(t.Name), strings.ToLower(f.Get()))
		})
	// #endregion contains
	show("filter-text-contains", tickets, TextFilter("Name").AboveTable())

	{
		f :=
			// #region number
			TextFilter("Amount").
				Number().
				NumericStep(125).
				MinValue(0).
				AboveTable()
			// #endregion number
		show("filter-text-number", nil, f)
	}

	mode :=
		// #region mode
		TextFilter("Amount").
			ModeNumeric()
		// #endregion mode
	_ = mode

	integer :=
		// #region integer
		TextFilter("Amount").
			Integer(). // whole numbers: a number input stepping by 1
			MinValue(0).
			MaxValue(5000)
		// #endregion integer
	_ = integer

	float :=
		// #region float
		TextFilter("Price").
			Float() // a number input that accepts decimals
		// #endregion float
	_ = float

	length :=
		// #region length
		TextFilter("Code").
			MinLength(3).
			MaxLength(8)
		// Or both at once: .Length(6)
		// #endregion length
	_ = length

	{
		f :=
			// #region placeholder
			TextFilter("Name").
				Placeholder("Search names...").
				AboveTable()
			// #endregion placeholder
		show("filter-text-placeholder", tickets, f) // the partial-match driver above
	}

	{
		f :=
			// #region icons
			TextFilter("Email").
				Email().
				PrefixIcon(icons.Mail).
				PostfixIcon(icons.AtSign).
				AboveTable()
			// #endregion icons
		show("filter-text-icons", nil, f)
	}

	{
		f :=
			// #region debounce
			TextFilter("Name").
				Debounce(100 * time.Millisecond).
				AboveTable()
			// #endregion debounce
		show("filter-text-debounce", tickets, f) // the partial-match driver above
	}

	{
		f :=
			// #region clearable
			TextFilter("Name").
				Clearable(false). // no clear (X) button
				AboveTable()
			// #endregion clearable
		show("filter-text-clearable", tickets, f) // the partial-match driver above
	}

	autocomplete :=
		// #region autocomplete
		TextFilter("Email").
			Autocomplete()
		// #endregion autocomplete
	_ = autocomplete
}
