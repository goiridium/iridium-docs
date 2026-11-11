package panels

import (
	"context"
	"fmt"
	"html"
	"io"
	"sync"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/resource"
)

// customers is the in-memory data behind every Customers resource on these
// pages. It lives in the reader's browser, so changes last until a reload.
var (
	customers   = seedCustomers()
	customersMu sync.RWMutex
)

func seedCustomers() []Customer {
	names := []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Linus Torvalds", "Margaret Hamilton",
		"Dennis Ritchie", "Barbara Liskov", "Ken Thompson", "Radia Perlman", "Rob Pike"}
	companies := []string{"Analytical Engines", "Bletchley Park", "Navy Labs", "Kernel Co", "Apollo Guidance"}
	plans := []string{"Free", "Team", "Enterprise"}
	out := make([]Customer, len(names))
	for i, n := range names {
		out[i] = Customer{
			ID:      uint(i + 1),
			Name:    n,
			Email:   fmt.Sprintf("customer%d@example.com", i+1),
			Company: companies[i%len(companies)],
			Plan:    plans[i%len(plans)],
		}
	}
	return out
}

func customerDriver() driver.IDriver[Customer] {
	return slicedriver.NewSliceDriver(&customers, &customersMu)
}

// NewCustomerResource is the Customers resource the example panels register.
// See v1/docs/resources/ for how resources are built.
func NewCustomerResource() *resource.BaseResource[Customer] {
	form := Form(customerDriver()).Schema(
		FormInput("Name").Required(),
		FormInput("Email").Email(),
		FormInput("Company"),
		FormSelect("Plan").Options([]Pair{{Key: "Free", Value: "Free"}, {Key: "Team", Value: "Team"}, {Key: "Enterprise", Value: "Enterprise"}}),
	)
	return Resource("Customers").
		NavigationIcon(icons.Users).
		Pages(
			ListPage(Table(customerDriver()).Columns(
				TextColumn("Name"),
				TextColumn("Email"),
				TextColumn("Company"),
				BadgeColumn("Plan"),
			)).Title("Customers").Description("Everyone who buys from us."),
			CreatePage(form),
			EditPage(form),
		)
}

// note is the content of the small custom pages on these panels: a heading
// and a line of text. A real app would use a templ component.
func note(title, body string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := fmt.Fprintf(w, `<div class="rounded-lg border p-6 space-y-2"><h2 class="text-lg font-semibold">%s</h2><p class="text-muted-foreground">%s</p></div>`,
			html.EscapeString(title), html.EscapeString(body))
		return err
	})
}
