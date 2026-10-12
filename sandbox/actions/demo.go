package actions

import (
	"sync"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/page/panel"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// rows is the in-memory data every example in this package lists. It lives
// in the reader's browser, so changes last until the page is reloaded.
var (
	rows   = seed()
	rowsMu sync.RWMutex
)

func seed() []Task {
	return []Task{
		{ID: 1, Title: "Write the release notes", Assignee: "Ada", Status: "todo"},
		{ID: 2, Title: "Fix the login redirect", Assignee: "Grace", Status: "doing"},
		{ID: 3, Title: "Review open pull requests", Assignee: "Linus", Status: "done"},
		{ID: 4, Title: "Plan the next sprint", Assignee: "Margaret", Status: "todo"},
		{ID: 5, Title: "Upgrade the CI runners", Assignee: "Ken", Status: "done"},
	}
}

// getDriver returns a driver over rows.
func getDriver() driver.IDriver[Task] {
	return slicedriver.NewSliceDriver(&rows, &rowsMu)
}

// tasks is the table every example page shows under its header actions.
func tasks() *TaskTable {
	return Table(getDriver()).
		Columns(
			TextColumn("Title"),
			TextColumn("Assignee"),
			BadgeColumn("Status"),
		)
}

// demo serves a "Tasks" page with the given header actions as the docs
// example <slug>.
func demo(slug string, headerActions ...actions.IActionResolvable[Task]) {
	examples.Add(slug, panel.NewPanelTablePage[Task](slug, slug, tasks()).
		Title("Tasks").
		HeaderActions(headerActions...))
}
