# Known gaps
What the plugin doesn't do yet, and what to do in the meantime.

## Picking related records
Iridium has no field that picks related records yet, such as a post's tags. `laraveldriver` saves many-to-many links, and a form edits them with a repeater or a multi-select: see [Many-to-many](./models.md#many-to-many).

## Laravel's date type
Iridium's tables and forms only know `time.Time`. A field of Laravel's `date.Date` shows blank, and saving one fails. Use `time.Time` in the model, for a `date` column too.

## Event streams after a logout
When a user logs out of the app, rather than from a panel's menu, the panel pages they left open in that browser keep their event streams. So they go on getting the user's toasts and live updates. The browser's next request to a panel is signed out as expected, and ends those streams a second later. They reconnect as whoever is signed in then.

Iridium's [check of its open streams](../docs/forms/sse.md#stream-limits), every minute, doesn't notice the logout: Laravel answers it with the user who opened the stream.

## Two-factor codes
The plugin has no page for entering a [two-factor code](./sign-in.md#two-factor-authentication). It uses your app's. [`Users`](./sign-in.md#iridium-sessions-for-laravel-users) can't ask for a code at all, so it refuses users who turned two-factor on.

## The relay is the database only
[`RelayDatabase`](./live-updates.md#across-processes) is the only relay. A Redis relay can follow when an app needs lower latency.

On MySQL and MariaDB it can't carry a message over 64 KB: it drops and reports it, and the other servers' browsers reload what they show.

## Long lists of failed jobs
Laravel's store reads its failed jobs all at once, so the [failed jobs page](./queues.md#keep-the-list-short) does too. Schedule `queue:flush` to keep the list short.

## Workflow runs can't be searched or sorted
Laravel lists runs by status and workflow only, the newest first. The [workflow runs page](./queues.md#workflow-runs) shows up to 1,000 that match.
