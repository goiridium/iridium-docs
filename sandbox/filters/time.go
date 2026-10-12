package filters

import (
	"slices"
	"strings"
	"time"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/components/config"
)

// Examples for v1/docs/tables/filters/time.md. The driver queries are what
// make these filters work: the default filter refuses time fields.

func init() {
	// #region intro
	tickets := getDriver().
		WithFilter("CreatedAt", func(t *Ticket, f driver.Filter) bool {
			// f.Get() is the picked day, written as 2006-01-02.
			return t.CreatedAt.Format(time.DateOnly) == f.Get()
		})

	createdOn := TimeFilter("CreatedAt").
		Label("Created on").
		AboveTable()
	// #endregion intro
	show("filter-time-intro", tickets, createdOn)

	// #region range
	inRange := getDriver().
		WithFilter("CreatedAt", func(t *Ticket, f driver.Filter) bool {
			// A range arrives as "2006-01-02 to 2006-01-09".
			from, to, found := strings.Cut(f.Get(), " to ")
			if !found {
				to = from // a single day, e.g. from a link
			}
			day := t.CreatedAt.Format(time.DateOnly)
			return day >= from && day <= to
		})

	createdBetween := TimeFilter("CreatedAt").
		Range().
		AboveTable()
	// #endregion range
	show("filter-time-range", inRange, createdBetween)

	// #region multiple
	onAnyDay := getDriver().
		WithFilter("CreatedAt", func(t *Ticket, f driver.Filter) bool {
			// Every picked day is one value.
			return slices.Contains(f.GetAll(), t.CreatedAt.Format(time.DateOnly))
		})

	createdOnAny := TimeFilter("CreatedAt").
		Multiple().
		AboveTable()
	// #endregion multiple
	show("filter-time-multiple", onAnyDay, createdOnAny)

	mode :=
		// #region mode
		TimeFilter("CreatedAt").
			Mode(config.ModeRange)
		// #endregion mode
	_ = mode

	// #region show-time
	after := getDriver().
		WithFilter("CreatedAt", func(t *Ticket, f driver.Filter) bool {
			// With ShowTime the value is written as 2006-01-02 15:04.
			picked, err := time.Parse("2006-01-02 15:04", f.Get())
			return err == nil && t.CreatedAt.After(picked)
		})

	createdAfter := TimeFilter("CreatedAt").
		Label("Created after").
		ShowTime().
		Time24Hr().
		AboveTable()
	// #endregion show-time
	show("filter-time-show-time", after, createdAfter)

	// #region display-format
	dotted := getDriver().
		WithFilter("CreatedAt", func(t *Ticket, f driver.Filter) bool {
			// The value is written in the display format.
			return t.CreatedAt.Format("02.01.2006") == f.Get()
		})

	createdOnDotted := TimeFilter("CreatedAt").
		DisplayFormat("d.m.Y").
		AboveTable()
	// #endregion display-format
	show("filter-time-display-format", dotted, createdOnDotted)

	hideCalendar :=
		// #region hide-calendar
		TimeFilter("StartsAt").
			HideCalendar().
			Time24Hr()
		// #endregion hide-calendar
	_ = hideCalendar

	increments :=
		// #region increments
		TimeFilter("StartsAt").
			ShowTime().
			HourIncrement(2).
			MinuteIncrement(15)
		// #endregion increments
	_ = increments

	seconds :=
		// #region show-seconds
		TimeFilter("StartsAt").
			ShowTime().
			ShowSeconds()
		// #endregion show-seconds
	_ = seconds

	defaults :=
		// #region default-hour
		TimeFilter("StartsAt").
			ShowTime().
			DefaultHour(9).
			DefaultMinute(30)
		// #endregion default-hour
	_ = defaults

	weekNumbers :=
		// #region week-numbers
		TimeFilter("CreatedAt").
			WeekNumbers()
		// #endregion week-numbers
	_ = weekNumbers

	nativeMobile :=
		// #region native-mobile
		TimeFilter("CreatedAt").
			NativeMobile()
		// #endregion native-mobile
	_ = nativeMobile

	allowInput :=
		// #region allow-input
		TimeFilter("CreatedAt").
			AllowInput()
		// #endregion allow-input
	_ = allowInput

	{
		f :=
			// #region min-max
			TimeFilter("CreatedAt").
				MinDate(time.Now().AddDate(0, 0, -14)). // nothing older than two weeks
				MaxDate(time.Now()).                    // nothing in the future
				AboveTable()
			// #endregion min-max
		show("filter-time-min-max", tickets, f)
	}

	{
		f :=
			// #region min-max-fn
			TimeFilter("CreatedAt").
				MinDateFn(func(ctx *ctxDriver.Column) *time.Time {
					twoWeeksAgo := time.Now().AddDate(0, 0, -14)
					return &twoWeeksAgo
				}).
				MaxDateFn(func(ctx *ctxDriver.Column) *time.Time {
					now := time.Now() // today, on every request
					return &now
				}).
				AboveTable()
			// #endregion min-max-fn
		_ = f
	}

	whitelist :=
		// #region whitelist
		TimeFilter("CreatedAt").
			WhitelistDates(
				time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			)
		// #endregion whitelist
	_ = whitelist

	{
		// #region whitelist-fn
		onDaysWithTickets := TimeFilter("CreatedAt").
			WhitelistDatesFn(func(ctx *ctxDriver.Column) []time.Time {
				// Only the days that have tickets, looked up per request
				rowsMu.RLock()
				defer rowsMu.RUnlock()
				days := make([]time.Time, 0, len(rows))
				for _, t := range rows {
					days = append(days, t.CreatedAt)
				}
				return days
			})
		// #endregion whitelist-fn
		_ = onDaysWithTickets
	}

	customConfig :=
		// #region custom-config
		TimeFilter("CreatedAt").
			CustomConfig(map[string]any{
				"showMonths": 2,
			})
		// #endregion custom-config
	_ = customConfig

	icon :=
		// #region icons
		TimeFilter("CreatedAt").
			PrefixIcon(icons.Clock)
		// #endregion icons
	_ = icon
}
