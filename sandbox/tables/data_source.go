package tables

import (
	"errors"
	"sync"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/network/request"
)

// Examples for v1/docs/tables/data_source.md.

// Two offices, each with its own list of employees.
var (
	staff    = seed()
	toronto  = append([]Employee(nil), staff[:6]...)
	berlin   = append([]Employee(nil), staff[6:]...)
	officeMu sync.RWMutex
)

// #region offices
// The Office filter only picks a driver, so the drivers let every row through it.
func anyOffice(*Employee, driver.Filter) bool { return true }

var (
	torontoDriver = slicedriver.New(&toronto, &officeMu).WithFilter("Office", anyOffice)
	berlinDriver  = slicedriver.New(&berlin, &officeMu).WithFilter("Office", anyOffice)
)

// #endregion offices

func init() {
	offices :=
		// #region driver-fn
		Table().
			DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Employee], error) {
				if office, _ := ctx.TableRequest.FilterValue("Office"); office == "berlin" {
					return berlinDriver, nil
				}
				return torontoDriver, nil
			}).
			Filters(
				TabFilter("Office").Tabs([]Pair{
					{Key: "toronto", Value: "Toronto"},
					{Key: "berlin", Value: "Berlin"},
				}),
			).
			Columns(
				TextColumn("Name").Searchable(),
				TextColumn("Email"),
			)
		// #endregion driver-fn
	demo("data-source-driver-fn", offices)

	defaultSort :=
		// #region on-table-request
		Table(getDriver()).
			Columns(
				TextColumn("Name").Sortable(),
				TextColumn("Amount").Label("Sales").Numeric().Sortable(),
			).
			OnTableRequest(func(ctx *ctxdriver.Table, state request.TableRequest) request.TableRequest {
				if len(state.Sort) == 0 {
					// Best sellers first, until the user picks a sort
					state.Sort = []request.TableSort{{Column: "Amount", Direction: enum.SortDirectionDescending}}
				}
				return state
			})
		// #endregion on-table-request
	demo("data-source-on-table-request", defaultSort)
}

func scopedExamples() {
	// #region scoped
	Table().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Employee], error) {
			u, ok := ctx.User()
			if !ok {
				return nil, errors.New("not signed in")
			}
			// Managers only ever see their own reports. User IDs are text:
			// user.FormatID gives an integer key's.
			return slicedriver.New(&rows, &rowsMu).
				WithGlobalQuery(func(get func(i int) *Employee, n int) []int {
					var visible []int
					for i := 0; i < n; i++ {
						if user.FormatID(get(i).ManagerID) == u.GetID() {
							visible = append(visible, i)
						}
					}
					return visible
				}), nil
		})
	// #endregion scoped
}

var _ = scopedExamples
