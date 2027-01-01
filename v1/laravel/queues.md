# Failed jobs and workflow runs
Laravel manages failed queue jobs and workflow runs from the command line, with `queue:failed`, `queue:retry`, `workflow:list` and the like. The plugin has an admin page for each, so the people who run your app can handle them from a panel. Both are optional, and an app that doesn't add one doesn't compile it.

Add either to a panel:

```go
import (
	"github.com/goiridium/iridium-laravel/resources/failed_job_resource"
	"github.com/goiridium/iridium-laravel/resources/workflow_run_resource"
)

PanelItems(
	failed_job_resource.New(policies.ManageQueues()).NavGroup("System"),
	workflow_run_resource.New(policies.ManageQueues(),
		// The workflow filter's choices.
		workflow_run_resource.Workflows(workflows.All...)).
		NavGroup("System"),
)
```

## Who can use them
`New` takes the [Laravel ability](./authorization.md) that lets a user in, and panics without one. The same ability covers seeing a page and acting on what it lists. Every page and action checks it: anyone else gets a 403, and no sidebar entry.

```go
// policies/queue.go

// ManageQueues lets admins manage the failed jobs and the workflow runs.
func ManageQueues() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !user.IsAdmin {
			return auth.Deny("Only admins manage the queues.")
		}
		return nil
	}
}
```

### Personal data
Job payloads, and what a workflow was started with and returned, can hold personal data. The pages leave them out unless you name a second ability for who may read them:

```go
failed_job_resource.New(policies.ManageQueues(),
	failed_job_resource.ShowPayload(policies.ReadPayloads()))

workflow_run_resource.New(policies.ManageQueues(),
	workflow_run_resource.ShowData(policies.ReadPayloads()))
```

:::warning
Errors and a run's attributes always show. They can hold personal data too, depending on what your code puts in them.
:::

## Failed jobs
The table lists the jobs the queue gave up on, the latest first, and searches their names, errors and queues. Click a job for its page, with the whole error.

| Action | On | Does |
|---|---|---|
| Retry | A row, the selected rows, the job's page | Puts the job back on the queue it failed on |
| Delete | A row, the selected rows, the job's page | Forgets the job. Asks first |
| Delete all | The table | Deletes every failed job, including the ones a search hides. Asks first |

### When a job can't be retried
The page refuses these retries and says why, rather than lose the job or run it twice:

* **Someone else is retrying it.** A lock in Laravel's cache lets one retry through. Servers must share a cache store for it to cover them all.
* **Its batch was cancelled.** A worker would drop the job without running it. Laravel cancels a batch when one of its jobs fails, unless you dispatched it with `AllowFailures`.
* **It's a unique job**, and another one is waiting or running.
* **Its queue connection is gone** from the app's configuration.

### Keep the list short
Laravel's store reads its failed jobs all at once, so the page does too. Schedule `queue:flush` to drop the old ones:

```go
// commands/schedule.go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("queue:flush --hours=48").Daily()
}
```

### Refresh as jobs fail
`Live` refreshes the open table when a job fails. Add it to the app's listeners:

```go
// listeners/listeners.go
var All = slices.Concat(
	[]laravel.Listener{laravel.Listen(HandleExample)},
	failed_job_resource.Live(),
)
```

Jobs fail in queue workers, so this takes [`RelayDatabase()`](./live-updates.md#across-processes) on the plugin.

## Workflow runs
The table lists the runs of your app's workflows, the newest first. It refreshes every 10 seconds, and loads more as you scroll, up to the newest 1,000 that match its filters. One filter is the status. `Workflows(workflows.All...)` adds the other, the workflow. Laravel can't count, search or sort runs, so the table can't either.

Click a run for its page. It shows each step with its tries, how long it took and any error, and when a sleeping run wakes.

| Action | On | Does |
|---|---|---|
| Retry | A failed run | Continues it from the step that failed |
| Cancel | An unfinished run | Lets the step it's running finish, and starts no other. Asks first, and takes an optional reason, which the run's page shows |

A cancelled run can't be retried. Neither can a failed run started with Laravel's `PurgeWhenFinished`, since its data is gone.

### The tables
Laravel keeps runs in its `database` store, whose tables come from a migration:

```go
func createWorkflowTables(ctx context.Context) error {
	return workflow.CreateTables(ctx)
}
```
