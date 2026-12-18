# Known gaps
What the plugin doesn't do yet, and what to do in the meantime.

## Picking related records
Iridium has no field that picks related records yet, such as a post's tags. `laraveldriver` saves many-to-many links, and a form edits them with a repeater or a multi-select: see [Many-to-many](./models.md#many-to-many).

## Event streams after a logout
An open event stream outlives a Laravel logout until it reconnects. The next page request is signed out as expected.

## The relay is the database only
[`RelayDatabase`](./live-updates.md#across-processes) is the only relay. A Redis relay can follow when an app needs lower latency.

On MySQL and MariaDB it can't carry a message over 64 KB: it drops and reports it, and the other servers' browsers reload what they show.

## Long lists of failed jobs
Laravel's store reads its failed jobs all at once, so the [failed jobs page](./queues.md#keep-the-list-short) does too. Schedule `queue:flush` to keep the list short.

## Workflow runs can't be searched or sorted
Laravel lists runs by status and workflow only, the newest first. The [workflow runs page](./queues.md#workflow-runs) shows up to 1,000 that match.
