package filters

import (
	"fmt"
	"sync"
	"time"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/filter"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// rows is the in-memory data every example in this package lists. It lives
// in the reader's browser, so changes last until the page is reloaded.
var (
	rows   = seed()
	rowsMu sync.RWMutex
)

func seed() []Ticket {
	statuses := []string{"active", "pending", "archived"}
	priorities := []string{"high", "low", "medium", "low"}
	names := []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Linus Torvalds", "Margaret Hamilton",
		"Dennis Ritchie", "Barbara Liskov", "Ken Thompson", "Radia Perlman", "Rob Pike", "Frances Allen", "John McCarthy"}
	// Tickets are spread over the last five weeks, so the date pickers of the
	// time filter examples open on a month that has some.
	today := time.Now().UTC().Truncate(24 * time.Hour)
	out := make([]Ticket, len(names))
	for i, n := range names {
		out[i] = Ticket{
			ID:        uint(i + 1),
			Name:      n,
			Email:     fmt.Sprintf("user%d@example.com", i+1),
			Status:    statuses[i%len(statuses)],
			Priority:  priorities[i%len(priorities)],
			Active:    i%3 != 2,
			Amount:    (i + 1) * 125,
			CreatedAt: today.AddDate(0, 0, -1-i*3).Add(9 * time.Hour),
		}
	}
	return out
}

// getDriver returns a new slice driver over rows. Each call builds its own
// driver, so the WithFilter queries one example registers never leak into
// another example.
func getDriver() *slicedriver.SliceDriver[Ticket] {
	return slicedriver.NewSliceDriver(&rows, &rowsMu)
}

// demo serves t as the docs example <slug>.
func demo(slug string, t *TicketTable) {
	examples.Table(slug, t)
}

// columns are the columns every filter example lists.
func columns() []table.IColumnResolvable[Ticket] {
	return []table.IColumnResolvable[Ticket]{
		TextColumn("Name"),
		BadgeColumn("Status"),
		TextColumn("Priority"),
		TextColumn("Active"),
		TextColumn("Amount").Numeric(),
		TextColumn("CreatedAt").Label("Created").
			StateFn(func(_ string, ctx TableCellContext) string {
				return ctx.Model.CreatedAt.Format("2006-01-02")
			}),
	}
}

// show serves the filters on a table of tickets over d (a plain slice driver
// when d is nil) as the docs example <slug>.
func show(slug string, d driver.IDriver[Ticket], filters ...filter.ITableFilterResolvable[Ticket]) {
	if d == nil {
		d = getDriver()
	}
	demo(slug, Table(d).Columns(columns()...).Filters(filters...))
}
