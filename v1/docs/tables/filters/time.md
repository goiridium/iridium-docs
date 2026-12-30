# Time Filter
A time filter allows you to select a date and/or time to filter your table by.

### Common Methods
For a list of common filter methods, see [here](./index.md).

:::tip
The examples on this page use `AboveTable()` so the filter sits in plain sight. See [Position](./index.md#position).
:::

## Getting Started
A time filter needs a query of its own: the drivers' default match refuses to compare a time field
(see [How a filter matches](./index.md#how-a-filter-matches)). The filter sends the picked date as text, written
in the picker's date format (`2006-01-02` by default), so your query decides what "matching" a date means:

<<< @/sandbox/filters/time.go#intro{go}

<IridiumDemo id="filter-time-intro" :min-height="420" />

The picker shows the filter's current value, whether your user picked it, it came from the page's URL (a reload, a shared link), or from a
[default value](./index.md#default-value).

## Single
Allow your users to select a single date with `Single()`. **This is the default setting.**

## Range
Allow your users to select a range of dates with `Range()`. Once both days are picked, the filter sends them as its two values. Closing the picker after only one day sends a range of that day, both values set to it.
Read them with the filter's `Range()`, which returns the first and last day (the same day twice for a range of one day, as a link may give):

<<< @/sandbox/filters/time.go#range{go}

<IridiumDemo id="filter-time-range" :min-height="420" />

Clearing the picker removes the filter. `Range()` reports `false` when the filter holds no days. It also reads the older `2006-01-02 to 2006-01-09` form, so links made before
ranges were sent as two values keep working.

## Multiple
Allow your users to select multiple dates with `Multiple()`. Each picked date is one of the filter's values:

<<< @/sandbox/filters/time.go#multiple{go}

<IridiumDemo id="filter-time-multiple" :min-height="420" />

## Mode
You can use one of our configuration constants (`config.ModeSingle`, `config.ModeRange`, `config.ModeMultiple`, from
`github.com/goiridium/iridium/core/field/fields/config`) to set the mode as well:

<<< @/sandbox/filters/time.go#mode{go}

These mode constants are based on [flatpickr](https://flatpickr.js.org/)'s modes.

## Show Time
`ShowTime` lets your users pick a time as well as a date. The box, and the chip in the *Active filters* bar, show the time on the picker's clock: *2:30 PM*,
or *14:30* with `Time24Hr`. Your query receives `2006-01-02 15:04` either way:

<<< @/sandbox/filters/time.go#show-time{go}

<IridiumDemo id="filter-time-show-time" :min-height="460" />

:::info
The picked time is the time your user sees on their clock: the value carries no time zone. Above, `time.Parse` reads it as UTC.
:::

## Display Format
`DisplayFormat` sets the [flatpickr format](https://flatpickr.js.org/formatting/) (not a Go layout) of the picked date.
That is also the format your query receives:

<<< @/sandbox/filters/time.go#display-format{go}

<IridiumDemo id="filter-time-display-format" :min-height="420" />

## Hide Calendar / Time Only
`HideCalendar` turns the filter into a *time only* selector. Its value is written as `15:04` (`15:04:05` with [ShowSeconds](#show-seconds)):

<<< @/sandbox/filters/time.go#hide-calendar{go}

## Hour & Minute Increment
You can specify the hour and minute increments of the time selector like so:

<<< @/sandbox/filters/time.go#increments{go}

## Show Seconds
You can let the time selector include seconds like so:

<<< @/sandbox/filters/time.go#show-seconds{go}

## Default Hour & Minute
You can specify the hour and minute the time selector starts on like so:

<<< @/sandbox/filters/time.go#default-hour{go}

## Week Numbers
You can display week numbers in your calendar like so:

<<< @/sandbox/filters/time.go#week-numbers{go}

## Native Mobile
By default, phones get the same picker as everyone else. `NativeMobile` uses the phone's own date picker instead
(flatpickr's `disableMobile` option, turned off). See more [here](https://flatpickr.js.org/mobile-support/).

<<< @/sandbox/filters/time.go#native-mobile{go}

## Allow Input
`AllowInput` lets your users type their dates directly into the input box. See more [here](https://flatpickr.js.org/options/).
Text that isn't one of the filter's dates stays in the box, with [a message](../../forms/components/fields/time.md#allow-input) that says what's wrong, and the table keeps the dates it had.

<<< @/sandbox/filters/time.go#allow-input{go}

## Min & Max Date
You can specify the earliest and latest dates your users can pick like so:

::: code-group
<<< @/sandbox/filters/time.go#min-max{go} [static]
<<< @/sandbox/filters/time.go#min-max-fn{go} [callback]
:::

<IridiumDemo id="filter-time-min-max" :min-height="420" />

A static bound like `time.Now()` is computed once, when your table is built. `MinDateFn` and `MaxDateFn` work it out on each request instead, so
"today" stays today in a long-running server. A `nil` result leaves that end of the picker open. A static `MinDate` or `MaxDate` called after its
callback replaces it (and the other way round).

:::warning Friendly Reminder
This, like every other method that configures flatpickr, only applies in the browser. To make sure users can't
filter by particular dates, check them in your driver query.
:::

## Whitelist Dates
`WhitelistDates` only lets your users pick the dates you list. `WhitelistDatesFn` lists them on each request, for example the days your data
has entries for (an empty list allows every date):

::: code-group
<<< @/sandbox/filters/time.go#whitelist{go} [static]
<<< @/sandbox/filters/time.go#whitelist-fn{go} [callback]
:::

## Custom Config
You can pass your own [flatpickr](https://flatpickr.js.org/options/) options to take full control over your picker's configuration.
They're applied over the options Iridium sets, except for `disableMobile` (see [Native Mobile](#native-mobile)) and the
[Display Format](#display-format), which always win. Mind that a `dateFormat` of your own changes the value your query receives:

<<< @/sandbox/filters/time.go#custom-config{go}

## Prefix & Postfix Icons
A time filter shows a calendar icon before its input. You can swap it with `PrefixIcon`, and add one after with `PostfixIcon`:

<<< @/sandbox/filters/time.go#icons{go}
