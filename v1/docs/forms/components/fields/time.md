# Time
The time component lets your users pick dates and times on your form.

:::info
The time picker wraps the popular [flatpickr.js](https://flatpickr.js.org/), so it can do (almost) everything flatpickr can. See [Custom Config](#custom-config).
:::

### Common Methods
For a list of common field component methods, see [here](./index.md).


## Getting Started
Add a time component to your form like so:

<<< @/sandbox/morefields/time.go#basic{go}

<IridiumDemo id="time-basic" :min-height="380" />

Back it with a `time.Time` field on your model, or, if it can be empty, a `*time.Time` or a `sql.NullTime`. [Multiple](#multiple) and [Range](#range) pickers use a `[]time.Time` (or `[]*time.Time`).

:::info Notes on Time in Iridium
Every selection in your time component posts a full date and time, whatever mode you've put your picker in:
* A date picker posts midnight of the chosen day.
* A [time only](#hide-calendar-time-only) picker posts the chosen time on January 1st of year 1.

The browser posts that value as a wall clock, without a timezone, in this format:
```go
const DateTimeLocalMilli = "2006-01-02T15:04:05.000"
```
Iridium reads it and hands you a proper `time.Time` on your model, or through `ctx.GetAs[time.Time]("Appointment")` in your callbacks, so you rarely need to parse it yourself.
What that `time.Time` holds depends on what your picker shows:
* **A date** (the default). A calendar date, with no time of day and no timezone. Your model gets midnight UTC of the chosen day (`2026-03-01 00:00:00 +0000 UTC`),
  whatever your app's or the field's [timezone](#timezone), so a `DATE` column round-trips unchanged. Read it with `t.UTC().Date()`: west of UTC, midnight UTC is
  still the day before in your local zone.
* **A date and a time** ([ShowTime](#show-time)). An instant: your user picks a wall clock in the field's [timezone](#timezone), and your model gets that instant.
* **A time of day** ([HideCalendar](#hide-calendar-time-only)). A clock with no date, see [below](#hide-calendar-time-only).

A stored value the field doesn't show exactly (a date-only field given a full timestamp, say) is shown as the date or clock it holds, and saved back unchanged
unless your user changes it.
:::

### Clearing a date
A box that holds a date has a × that empties it, unless the field is required, disabled or read-only. <kbd>Backspace</kbd> and <kbd>Delete</kbd> do the same, except in a box your users can [type in](#allow-input), where they edit the text.
A [range](#range) or [multiple](#multiple) picker loses all of its dates at once.

An emptied field is saved as `nil` in a `*time.Time` and `NULL` in a `sql.NullTime`. A plain `time.Time` can't be empty: it gets Go's zero time.

## Single
Allow your users to select a single date:

<<< @/sandbox/morefields/time.go#single{go}

**This is the default setting**

## Multiple
Allow your users to select multiple dates:

<<< @/sandbox/morefields/time.go#multiple{go}

<IridiumDemo id="time-multiple" :min-height="380" />

`Multiple()` makes the field hold several values, so your model field must be a slice, and your callbacks read them with the `As` builders and a `[]time.Time`.

## Range
Allow your users to select a range of dates:

<<< @/sandbox/morefields/time.go#range{go}

<IridiumDemo id="time-range" :min-height="380" />

Like `Multiple()`, `Range()` is read as a `[]time.Time`. You'll receive the start and end of the range as its two elements.

:::warning
You can only pick one of `Single()`, `Multiple()` or `Range()` per field. Calling a second one panics when your form is built.
:::


## Show Time
By default the picker only selects a date. You can let your users pick a time along with their date:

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
Your model still gets a date with your time: January 1st, year 0, in UTC, whatever the field's [timezone](#timezone). Year 0 rather than Go's zero date (year 1) keeps midnight
distinct from an empty value.

A time only value is a wall clock: Iridium keeps the hour and minute exactly as your user picked them, and never converts it between timezones. Use only its clock
(`t.Clock()`) in your own code, and build a time you compare it with in UTC too (`time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC)`).

A stored time is read in UTC as well, whatever zone your database's driver hands it back in, so 08:00 stays 08:00. Read it the same way in your own code: `t.UTC().Clock()`.
:::

## Timezone
Iridium reads and displays your time component's values in your application's timezone, the `TimeZone` of your [global config](../../../getting-started/global_config.md#time-zone) (which defaults to `time.Local`, your server's zone).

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
You can specify the format flatpickr displays your user's selection in, using a format string:

::: code-group
<<< @/sandbox/morefields/time.go#display-format{go} [static]
<<< @/sandbox/morefields/time.go#display-format-fn{go} [callback]
:::

<IridiumDemo id="time-display-format" :min-height="380" />

This display format is the [flatpickr format](https://flatpickr.js.org/formatting/), not a Go format. It only changes what your user sees; what's posted to your server is always the format from [above](#getting-started).

Without one, a date is shown as `2026-06-15`, and a time as the picker's clock has it: `2:30 PM`, or `14:30` with [Time24Hr](#time24hr).

## Time24Hr
A picker's clock has AM and PM by default, and its box shows the time the same way. `Time24Hr` gives both 24 hours:

::: code-group
<<< @/sandbox/morefields/time.go#time-24hr{go} [static]
<<< @/sandbox/morefields/time.go#time-24hr-fn{go} [callback]
:::

<IridiumDemo id="time-24hr" :min-height="420" />

To show 24 hours in the box alone, set its [format](#display-format): `DisplayFormat("H:i")`, or `DisplayFormat("Y-m-d H:i")` with a date. What's posted and saved is the same in every case.

## Show Seconds
You can let users pick seconds too:

::: code-group
<<< @/sandbox/morefields/time.go#show-seconds{go} [static]
<<< @/sandbox/morefields/time.go#show-seconds-fn{go} [callback]
:::

<IridiumDemo id="time-show-seconds" :min-height="200" />

## Hour & Minute Increments
You can set the steps the hour and minute selectors move in:

::: code-group
<<< @/sandbox/morefields/time.go#increments{go} [static]
<<< @/sandbox/morefields/time.go#increments-fn{go} [callback]
:::

<IridiumDemo id="time-increments" :min-height="200" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): the hour/minute must be a multiple of the increment.*

## Default Hour & Minute
You can set the hour and minute your time selector starts on:

::: code-group
<<< @/sandbox/morefields/time.go#default-time{go} [static]
<<< @/sandbox/morefields/time.go#default-time-fn{go} [callback]
:::

<IridiumDemo id="time-default-time" :min-height="420" />

## Week Numbers
You can show week numbers in your calendar, under a heading in your user's language ("Wk", "Sem", ...):

::: code-group
<<< @/sandbox/morefields/time.go#week-numbers{go} [static]
<<< @/sandbox/morefields/time.go#week-numbers-fn{go} [callback]
:::

<IridiumDemo id="time-week-numbers" :min-height="380" />

## Allow Input
You can let your users type their dates directly into the input box:

::: code-group
<<< @/sandbox/morefields/time.go#allow-input{go} [static]
<<< @/sandbox/morefields/time.go#allow-input-fn{go} [callback]
:::

<IridiumDemo id="time-allow-input" :min-height="380" />

What's typed must match your [display format](#display-format), but a time can be typed either way (`2:30 PM` or `14:30`). See flatpickr's [allowInput](https://flatpickr.js.org/options/).

The picker reads a typed date when the user presses Enter or leaves the box, and a live field sends it then. An emptied box clears the field. Text that isn't one of the field's dates stays in the box, and a message under the field says what's wrong:

* For a date that doesn't exist (`31/02/2026`), or one in another format (`06/15/2026` in a box that shows the day first), it gives an example in your display format: *Type a date like 15/12/2026*.
* For a date outside the [bounds](#min-max-date), it gives the bound: *Must be before or equal to 20/06/2026*. For one that isn't among the [allowed days](#whitelist-dates): *This date isn't available. Choose another.*

The form isn't saved until your user corrects the date, picks one, or empties the box. To word the example's message yourself, set `validation.datetime` in the field's [validation messages](../../validation.md#custom-messages).

Until then your callbacks don't see that text: `AfterStateUpdated` doesn't run for it, and another field's `GetRaw` reads the field as empty.

## Native Mobile
By default, Iridium always uses the flatpickr picker, even on mobile devices. You can let mobile browsers use their own native date picker instead:

::: code-group
<<< @/sandbox/morefields/time.go#native-mobile{go} [static]
<<< @/sandbox/morefields/time.go#native-mobile-fn{go} [callback]
:::

This is the inverse of flatpickr's [disableMobile](https://flatpickr.js.org/mobile-support/) option. The phone's own input takes the field's label,
error and description, and stays in place through live updates.

## Min & Max Date
You can set the earliest and latest dates selectable in your calendar:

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

With `ShowTime`, the picker also limits the times on the bound's day: `MinDate(time.Now())` offers today from the current minute on. A time only picker's clock stops at the bounds, and a typed time has to be between them.

Bounds from `MinDateFn` and `MaxDateFn` can follow another field: when a live update changes them, the calendar takes the new ones. A stored date
outside the bounds is still shown, and the calendar opens on the nearest month with a day that can be chosen. The server's rule applies to it when
the form is saved.

## Whitelist Dates
You can restrict your calendar to a set of allowed dates:

::: code-group
<<< @/sandbox/morefields/time.go#whitelist-dates{go} [static]
<<< @/sandbox/morefields/time.go#whitelist-dates-fn{go} [callback]
:::

<IridiumDemo id="time-whitelist-dates" :min-height="380" />

*[Has implicit rule](../../validation.md#which-methods-have-implicit-rules): only the days are compared, so the time of day you pass doesn't matter.*

## Icons
The time component shows a calendar icon before its input by default. You can swap it out, or add one after the input:

::: code-group
<<< @/sandbox/morefields/time.go#icons{go} [static]
<<< @/sandbox/morefields/time.go#icons-fn{go} [callback]
:::

<IridiumDemo id="time-icons" />

For a list of available icons, see the [icons section](../../../customization/icons.md).

## Custom Config
You can pass your own [flatpickr options](https://flatpickr.js.org/options/) to take full control over your component's configuration:

::: code-group
<<< @/sandbox/morefields/time.go#custom-config{go} [static]
<<< @/sandbox/morefields/time.go#custom-config-fn{go} [callback]
:::

<IridiumDemo id="time-custom-config" :min-height="380" />

Your options are merged into the ones Iridium generates. Where they conflict, your options win, except for `disableMobile` (use [NativeMobile](#native-mobile)) and `dateFormat` when you've also set a [DisplayFormat](#display-format).

When a live update changes the options `CustomConfigFn` returns, the picker is built again with them. An `inline` calendar and an `altInput` stay in
place through live updates, and the `altInput` takes the field's label and keys.

:::warning
Options passed this way are client-side only. Unlike [MinDate](#min-max-date) and friends, Iridium doesn't add a server-side rule for them, so make sure to add the appropriate [rules](../../validation.md) (like `DateAfter`, `DateBeforeOrEqual`, ...).
:::
