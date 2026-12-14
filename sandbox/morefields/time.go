package morefields

import (
	"time"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// Examples for v1/docs/forms/components/fields/time.md. Each region is what
// the page shows, and the live example below it runs that exact code.

func init() {
	basic :=
		// #region basic
		FormTime("Appointment")
		// #endregion basic
	demo("time-basic", basic)

	multiple :=
		// #region multiple
		FormTime("Dates").
			Multiple() // model field: Dates []time.Time
		// #endregion multiple
	demo("time-multiple", multiple)

	rangePicker :=
		// #region range
		FormTime("Stay").
			Range() // model field: Stay []time.Time
		// #endregion range
	demo("time-range", rangePicker)

	showTime :=
		// #region show-time
		FormTime("Appointment").
			ShowTime()
		// #endregion show-time
	demo("time-show-time", showTime)

	timeOnly :=
		// #region hide-calendar
		FormTime("StartTime").
			HideCalendar()
		// #endregion hide-calendar
	demo("time-hide-calendar", timeOnly)

	location :=
		// #region location
		FormTime("Appointment").
			ShowTime().
			Location(time.FixedZone("UTC+9", 9*60*60))
		// #endregion location
	demo("time-location", location)

	displayFormat :=
		// #region display-format
		FormTime("Appointment").
			DisplayFormat("l, F j, Y")
		// #endregion display-format
	demo("time-display-format", displayFormat)

	time24 :=
		// #region time-24hr
		FormTime("Appointment").
			ShowTime().
			Time24Hr()
		// #endregion time-24hr
	demo("time-24hr", time24)

	seconds :=
		// #region show-seconds
		FormTime("StartTime").
			HideCalendar().
			ShowSeconds()
		// #endregion show-seconds
	demo("time-show-seconds", seconds)

	increments :=
		// #region increments
		FormTime("StartTime").
			HideCalendar().
			HourIncrement(2).
			MinuteIncrement(15)
		// #endregion increments
	demo("time-increments", increments)

	defaults :=
		// #region default-time
		FormTime("Appointment").
			ShowTime().
			DefaultHour(9).
			DefaultMinute(30)
		// #endregion default-time
	demo("time-default-time", defaults)

	weekNumbers :=
		// #region week-numbers
		FormTime("Appointment").
			WeekNumbers()
		// #endregion week-numbers
	demo("time-week-numbers", weekNumbers)

	allowInput :=
		// #region allow-input
		FormTime("Appointment").
			AllowInput()
		// #endregion allow-input
	demo("time-allow-input", allowInput)

	// #region min-max
	minMax := FormTime("Appointment").
		MinDate(time.Now()).                  // nothing in the past
		MaxDate(time.Now().AddDate(0, 0, 14)) // up to two weeks out
	// #endregion min-max
	demo("time-min-max", minMax)

	// #region whitelist-dates
	nextMonday := time.Now().AddDate(0, 0, (8-int(time.Now().Weekday()))%7)
	whitelist := FormTime("Appointment").
		WhitelistDates(
			nextMonday,
			nextMonday.AddDate(0, 0, 7),
			nextMonday.AddDate(0, 0, 14),
		)
	// #endregion whitelist-dates
	demo("time-whitelist-dates", whitelist)

	icon :=
		// #region icons
		FormTime("Appointment").
			PrefixIcon(icons.CalendarHeart).
			PostfixIcon(icons.Clock)
		// #endregion icons
	demo("time-icons", icon)

	custom :=
		// #region custom-config
		FormTime("Appointment").
			CustomConfig(map[string]any{
				"shorthandCurrentMonth": true,
				"showMonths":            2,
			})
		// #endregion custom-config
	demo("time-custom-config", custom)
}

// The callback forms and the options that don't change what you see. They
// aren't served, but they compile with everything above so they can't drift.
func timeCallbacks() {
	// #region single
	FormTime("Appointment").
		Single()
	// #endregion single

	// #region timezone
	FormTime("Appointment").
		ShowTime().
		Timezone("America/Toronto")
	// #endregion timezone

	// #region location-fn
	FormTime("Appointment").
		ShowTime().
		LocationFn(func(ctx *ctxform.Field[Booking]) (*time.Location, error) {
			// e.g. the signed-in user's zone
			return time.UTC, nil
		})
	// #endregion location-fn

	// #region show-time-fn
	FormTime("Appointment").
		ShowTimeFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion show-time-fn

	// #region hide-calendar-fn
	FormTime("StartTime").
		HideCalendarFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion hide-calendar-fn

	// #region display-format-fn
	FormTime("Appointment").
		DisplayFormatFn(func(ctx *ctxform.Field[Booking]) (string, error) {
			return "Y-m-d", nil
		})
	// #endregion display-format-fn

	// #region time-24hr-fn
	FormTime("Appointment").
		ShowTime().
		Time24HrFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion time-24hr-fn

	// #region show-seconds-fn
	FormTime("StartTime").
		HideCalendar().
		ShowSecondsFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion show-seconds-fn

	// #region increments-fn
	FormTime("StartTime").
		HideCalendar().
		HourIncrementFn(func(ctx *ctxform.Field[Booking]) (uint, error) {
			return 2, nil
		}).
		MinuteIncrementFn(func(ctx *ctxform.Field[Booking]) (uint, error) {
			return 15, nil
		})
	// #endregion increments-fn

	// #region default-time-fn
	FormTime("Appointment").
		ShowTime().
		DefaultHourFn(func(ctx *ctxform.Field[Booking]) (uint, error) {
			return 9, nil
		}).
		DefaultMinuteFn(func(ctx *ctxform.Field[Booking]) (uint, error) {
			return 30, nil
		})
	// #endregion default-time-fn

	// #region week-numbers-fn
	FormTime("Appointment").
		WeekNumbersFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion week-numbers-fn

	// #region allow-input-fn
	FormTime("Appointment").
		AllowInputFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion allow-input-fn

	// #region native-mobile
	FormTime("Appointment").
		NativeMobile()
	// #endregion native-mobile

	// #region native-mobile-fn
	FormTime("Appointment").
		NativeMobileFn(func(ctx *ctxform.Field[Booking]) (bool, error) {
			return true, nil
		})
	// #endregion native-mobile-fn

	// #region min-max-fn
	FormTime("Appointment").
		MinDateFn(func(ctx *ctxform.Field[Booking]) (*time.Time, error) {
			now := time.Now()
			return &now, nil
		}).
		MaxDateFn(func(ctx *ctxform.Field[Booking]) (*time.Time, error) {
			return nil, nil // no upper bound
		})
	// #endregion min-max-fn

	// #region whitelist-dates-fn
	FormTime("Appointment").
		WhitelistDatesFn(func(ctx *ctxform.Field[Booking]) ([]time.Time, error) {
			return []time.Time{time.Now().AddDate(0, 0, 1)}, nil
		})
	// #endregion whitelist-dates-fn

	// #region icons-fn
	FormTime("Appointment").
		PrefixIconFn(func(ctx *ctxform.Field[Booking]) (*icon.Icon, error) {
			return icons.CalendarHeart, nil
		}).
		PostfixIconFn(func(ctx *ctxform.Field[Booking]) (*icon.Icon, error) {
			return nil, nil // no icon
		})
	// #endregion icons-fn

	// #region custom-config-fn
	FormTime("Appointment").
		CustomConfigFn(func(ctx *ctxform.Field[Booking]) (map[string]any, error) {
			return map[string]any{
				"shorthandCurrentMonth": true,
			}, nil
		})
	// #endregion custom-config-fn
}
