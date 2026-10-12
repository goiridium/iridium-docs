package orders

import (
	"fmt"
	"sync"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/resource"
)

var (
	rows   = seed()
	rowsMu sync.RWMutex
)

func seed() []Order {
	customers := []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Linus Torvalds", "Margaret Hamilton"}
	statuses := []string{"paid", "pending", "refunded"}
	out := make([]Order, 12)
	for i := range out {
		out[i] = Order{
			ID:       uint(i + 1),
			Number:   fmt.Sprintf("#%04d", 1001+i),
			Customer: customers[i%len(customers)],
			Status:   statuses[i%len(statuses)],
			Total:    (i + 3) * 40,
		}
	}
	return out
}

// NewOrderResource is the Orders resource the example panels register.
func NewOrderResource() *resource.BaseResource[Order] {
	return Resource("Orders").
		NavigationIcon(icons.ShoppingCart).
		Pages(
			ListPage(Table(slicedriver.NewSliceDriver(&rows, &rowsMu)).Columns(
				TextColumn("Number"),
				TextColumn("Customer"),
				BadgeColumn("Status"),
				TextColumn("Total"),
			)).Title("Orders").Description("Every order placed."),
		)
}
