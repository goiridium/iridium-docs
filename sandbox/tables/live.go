package tables

import (
	"math/rand/v2"
	"sync"
	"time"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/network/sse"
)

// Examples for v1/docs/tables/live.md, and the polling example of index.md.
// Both list sales, which a background job keeps changing.

var (
	sales   = seed()
	salesMu sync.RWMutex
)

// tickerDriver returns a driver over sales.
func tickerDriver() driver.IDriver[Employee] {
	return slicedriver.New(&sales, &salesMu)
}

func init() {
	live :=
		// #region live
		Table(tickerDriver()).
			ID("sales-feed"). // the id the server refreshes the table by
			Live().
			Columns(
				TextColumn("Name"),
				TextColumn("Amount").Label("Sales").Numeric().Sortable(),
			)
		// #endregion live
	demo("live-sales", live)

	go recordSales()
}

// #region job
// recordSales is a background job. Each time a sale comes in,
// it tells every open "sales-feed" table to refresh itself.
func recordSales() {
	for {
		time.Sleep(2 * time.Second) // waiting for customers

		salesMu.Lock()
		i := rand.IntN(len(sales))
		sales[i].Amount += 25 * (1 + rand.IntN(8))
		salesMu.Unlock()

		sse.GlobalBroker.UpdateByFEID("sales-feed")
	}
}

// #endregion job

func liveExamples() {
	// #region prefix
	// Every copy gets its own id: "sales-1a2b3c4d", "sales-5e6f7a8b", ...
	Table(tickerDriver()).
		IDPrefix("sales").
		Live()
	// #endregion prefix

	// #region update-prefix
	sse.GlobalBroker.UpdateByFEIDPrefix("sales")
	// #endregion update-prefix

	// #region for-panel
	// Only tables open in the panel at /admin refresh
	sse.GlobalBroker.ForPanel("/admin").UpdateByFEID("sales-feed")
	// #endregion for-panel

	// #region live-fn
	Table(tickerDriver()).
		ID("sales-feed").
		LiveFn(func(ctx *ctxdriver.Table) (bool, error) {
			return ctx.TableRequest.Search == "", nil // not while searching
		})
	// #endregion live-fn

	// #region live-pulse
	Table(tickerDriver()).
		ID("sales-feed").
		Live().
		LivePulse(false)
	// #endregion live-pulse
}

var _ = liveExamples
