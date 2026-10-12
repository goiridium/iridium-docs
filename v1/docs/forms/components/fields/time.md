# Time
The time component allows your users to select dates & times on your form.

:::info
The time picker is not built inside Alpine.js. We simply wrap the popular [flatpickr.js](https://flatpickr.js.org/). This means your Date/Time picker can do (almost) everything flatpickr can, see [Custom Config](#custom-config).
:::

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Getting Started
You can create a time component apart of your form like so:

<<< @/sandbox/morefields/time.go#basic{go}

<IridiumDemo id="time-basic" :min-height="380" />

Back it with a `time.Time` (or `*time.Time`, if it can be empty) field on your model. [Multiple](#multiple) and [Range](#range) pickers use a `[]time.Time` (or `[]*time.Time`).

:::info Notes on Time in Iridium
Every selection in your Time component always posts a full date and time, whatever mode you've put your picker in:
* A date picker posts midnight of the chosen day.
* A [time only](#hide-calendar-time-only) picker posts the chosen time on January 1st of year 1 (Go's zero date).

The browser posts that value as a wall clock, without a timezone, in this format:
```go
const DateTimeLocalMilli = "2006-01-02T15:04:05.000"
```
Iridium reads it and hands you a proper `time.Time` on your model, or through `Get[time.Time](ctx, "Appointment")` in your callbacks, so you rarely need to parse it yourself.
What that `time.Time` holds depends on what your picker shows:
* **A date** (the default). A calendar date, with no time of day and no timezone. Your model gets midnight UTC of the chosen day (`2026-03-01 00:00:00 +0000 UTC`),
  whatever your app's or the field's [timezone](#timezone), so a `DATE` column round-trips unchanged. Read it with `t.UTC().Date()`: west of UTC, midnight UTC is
  still the day before in your local zone.
* **A date and a time** ([ShowTime](#show-time)). An instant: your user picks a wall clock in the field's [timezone](#timezone), and your model gets that instant.
* **A time of day** ([HideCalendar](#hide-calendar-time-only)). A clock with no date, see [below](#hide-calendar-time-only).

A stored value the field doesn't show exactly (a date-only field given a full timestamp, say) is shown as the date or clock it holds, and saved back unchanged
unless your user changes it.
:::


## Single
Allow your users to select a single date:

<<< @/sandbox/morefields/time.go#single{go}

**This is the default setting**

## Multiple
Allow your users to select multiple dates:

<<< @/sandbox/morefields/time.go#multiple{go}

<IridiumDemo id="time-multiple" :min-height="380" />

`Multiple()` changes the field's value type to `[]time.Time`, so your model field must be a slice.

## Range
Allow your users to select a range of dates:

<<< @/sandbox/morefields/time.go#range{go}

<IridiumDemo id="time-range" :min-height="380" />

Like `Multiple()`, `Range()` changes the value type to `[]time.Time`. You'll receive the start and end of the range as its two elements.

:::warning
You can only pick one of `Single()`, `Multiple()` or `Range()` per field. Calling a second one panics when your form is built.
:::


## Show Time
By default the picker only selects a date. You can let your users pick a time along with their date as so:

::: code-group
<<< @/sandbox/morefields/time.go#show-time{go} [static]
<<< @/sandbox/morefields/time.go#show-time-fn{go} [callback]
:::

<IridiumDemo id="time-show-time" :min-height="420" />

## Hide Calendar / Time Only
Hiding your calendar allows you to create a simple *Time Only* selector. You don't need `ShowTime()` as well, hiding the calendar turns the time selector on for you.

::: code-group
<<< @/sandbox/morefields/time.go#hide-calendar{go} [static]
<<< @/sandbox/morefields/time.go#hide-calendar-fn{go} [callback]
:::

<IridiumDemo id="time-hide-calendar" :min-height="200" />

:::tip
Iridium will still set a date for your time: January 1st, year 0, in the field's [timezone](#timezone). Year 0 rather than Go's zero date (year 1) keeps midnight
distinct from an empty value.

A time only value is a wall clock: Iridium keeps the hour and minute exactly as your user picked them, and never converts it between timezones. Use only its clock
(`t.Clock()`) in your own code. Year 0 predates timezones as we know them, so converting it (e.g. with `.UTC()`) will shift your clock by an odd amount.
:::

## Timezone
Iridium reads and displays your time component's values in your application's timezone, the `TimeZone` of your [global config](../../../getting-started/global_config.md) (which defaults to `time.Local`, your server's zone).

You can give a field its own timezone instead. Your user picks a wall clock in that zone, and your model receives that instant:

::: code-group
<<< @/sandbox/morefields/time.go#timezone{go} [IANA name]
<<< @/sandbox/morefields/time.go#location{go} [time.Location]
<<< @/sandbox/morefields/time.go#location-fn{go} [callback]
:::

<IridiumDemo id="time-location" :min-height="420" />

`Timezone` takes an [IANA](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones) name and panics when your form is built if the name is invalid (or your system has no timezone database, see [time/tzdata](https://pkg.go.dev/time/tzdata)). `Location` takes any `*time.Location`, including fixed offsets from `time.FixedZone`. The live example above uses a fixed `UTC+9` offset since it runs in your browser.

[Time only](#hide-calendar-time-only) fields keep their wall clock regardless of their timezone, and date only fields hold a calendar date that no timezone moves
(see [above](#getting-started)).

## Display Format
You can specify the format flatpickr displays your user's selection in, using a format string as so:

::: code-group
<<< @/sandbox/morefields/time.go#display-format{go} [static]
<<< @/sandbox/morefields/time.go#display-format-fn{go} [callback]
:::

<IridiumDemo id="time-display-format" :min-height="380" />

This display format is the [flatpickr format](https://flatpickr.js.org/formatting/), not a Go format. It only changes what your user sees; what's posted to your server is always the format from [above](#getting-started).

## Time24Hr
You can specify whether the time is displayed in a 24 hour format as so:

::: code-group
<<< @/sandbox/morefields/time.go#time-24hr{go} [static]
<<< @/sandbox/morefields/time.go#time-24hr-fn{go} [callback]
:::

<IridiumDemo id="time-24hr" :min-height="420" />

## Show Seconds
You can specify whether the time selector includes options for seconds as so:

::: code-group
<<< @/sandbox/morefields/time.go#show-seconds{go} [static]
<<< @/sandbox/morefields/time.go#show-seconds-fn{go} [callback]
:::

<IridiumDemo id="time-show-seconds" :min-height="200" />

## Hour & Minute Increments
You can specify the steps the hour and minute selectors move in as so:

::: code-group
<<< @/sandbox/morefields/time.go#increments{go} [static]
<<< @/sandbox/morefields/time.go#increments-fn{go} [callback]
:::

<IridiumDemo id="time-increments" :min-height="200" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): the hour/minute must be a multiple of the increment.*

## Default Hour & Minute
You can specify the hour and minute your time selector starts on as so:

::: code-group
<<< @/sandbox/morefields/time.go#default-time{go} [static]
<<< @/sandbox/morefields/time.go#default-time-fn{go} [callback]
:::

<IridiumDemo id="time-default-time" :min-height="420" />

## Week Numbers
You can specify whether to display week numbers in your calendar as so:

::: code-group
<<< @/sandbox/morefields/time.go#week-numbers{go} [static]
<<< @/sandbox/morefields/time.go#week-numbers-fn{go} [callback]
:::

<IridiumDemo id="time-week-numbers" :min-height="380" />

## Allow Input
You can let your users type their dates directly into the input box as so:

::: code-group
<<< @/sandbox/morefields/time.go#allow-input{go} [static]
<<< @/sandbox/morefields/time.go#allow-input-fn{go} [callback]
:::

<IridiumDemo id="time-allow-input" :min-height="380" />

What's typed must match your [display format](#display-format). See flatpickr's [allowInput](https://flatpickr.js.org/options/).

## Native Mobile
By default, Iridium always uses the flatpickr picker, even on mobile devices. You can let mobile browsers use their own native date picker instead as so:

::: code-group
<<< @/sandbox/morefields/time.go#native-mobile{go} [static]
<<< @/sandbox/morefields/time.go#native-mobile-fn{go} [callback]
:::

This is the inverse of flatpickr's [disableMobile](https://flatpickr.js.org/mobile-support/) option.

## Min & Max Date
You can specify the earliest and latest dates selectable in your calendar as so:

::: code-group
<<< @/sandbox/morefields/time.go#min-max{go} [static]
<<< @/sandbox/morefields/time.go#min-max-fn{go} [callback]
:::

<IridiumDemo id="time-min-max" :min-height="380" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): your bounds are enforced server-side as well.*

The bounds are compared the way the field holds its values: a date picker compares dates (so `MinDate(time.Now())` allows today, whatever the time), a
[time only](#hide-calendar-time-only) picker compares clocks, and a picker with [ShowTime](#show-time) compares instants in the field's [timezone](#timezone).

A bound like `time.Now()` above is computed once, when your form is built. Use `MinDateFn` and `MaxDateFn` for bounds that move with each request, like "today"
in a long-running server.

:::warning Bounds on date & time pickers
The calendar only greys out whole days. With `ShowTime`, your user can still pick an earlier time on the `MinDate` day (or a later one on the `MaxDate` day),
which then fails validation.
:::

## Whitelist Dates
You can restrict your calendar to a set of allowed dates as so:

::: code-group
<<< @/sandbox/morefields/time.go#whitelist-dates{go} [static]
<<< @/sandbox/morefields/time.go#whitelist-dates-fn{go} [callback]
:::

<IridiumDemo id="time-whitelist-dates" :min-height="380" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): only the days are compared, so the time of day you pass doesn't matter.*

## Icons
The time component shows a calendar icon before its input by default. You can swap it out, or add one after the input, as so:

::: code-group
<<< @/sandbox/morefields/time.go#icons{go} [static]
<<< @/sandbox/morefields/time.go#icons-fn{go} [callback]
:::

<IridiumDemo id="time-icons" />

For a list of available icons, please see our [icons section](../../../customization/icons.md).

## Custom Config
You can pass your own [flatpickr options](https://flatpickr.js.org/options/) to take full control over your component's configuration:

::: code-group
<<< @/sandbox/morefields/time.go#custom-config{go} [static]
<<< @/sandbox/morefields/time.go#custom-config-fn{go} [callback]
:::

<IridiumDemo id="time-custom-config" :min-height="380" />

Your options are merged into the ones Iridium generates. Where they conflict, your options win, except for `disableMobile` (use [NativeMobile](#native-mobile)) and `dateFormat` when you've also set a [DisplayFormat](#display-format).

:::warning Friendly Reminder
Options passed this way are client-side only! Unlike [MinDate](#min-max-date) and friends, Iridium doesn't add a server-side rule for them, so make sure to add the appropriate [rules](../../validation.md) (like `DateAfter`, `DateBeforeOrEqual`, ...)!
:::
