package tables

import (
	"fmt"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/network/request"
)

// Examples for v1/docs/tables/index.md. Each region is what the page shows,
// and the live example below it runs that exact code.

// #region create
func EmployeeTableDefinition() *EmployeeTable {
	return Table() // A new table, with no driver yet
}

// #endregion create

func init() {
	overview :=
		// #region overview
		Table(getDriver()).
			Title("Employees").
			Columns(
				TextColumn("Name").Sortable().Searchable(),
				TextColumn("Email").Searchable().Toggleable(),
				BadgeColumn("Status").Sortable(),
				TextColumn("Amount").Label("Sales").Numeric().Sortable(),
			).
			Filters(
				SelectFilter("Status").Options([]Pair{
					{Key: "active", Value: "Active"},
					{Key: "pending", Value: "Pending"},
					{Key: "archived", Value: "Archived"},
				}),
			).
			RowActions(
				RowAction("greet").
					Icon(icons.Hand).
					Callback(func(ctx *ctxtable.TableRowAction[Employee]) error {
						notification.New("Hello, " + ctx.Model.Name).Send(ctx)
						return nil
					}),
			).
			BulkActions(
				BulkAction("count").
					Label("Count selected").
					Callback(func(ctx *ctxtable.TableBulkAction[Employee]) error {
						notification.New(fmt.Sprintf("%d rows selected", len(ctx.Models))).Send(ctx)
						return nil
					}),
			)
		// #endregion overview
	demo("tables-overview", overview)

	columns :=
		// #region columns
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
				BadgeColumn("Status"),
				//...
			)
		// #endregion columns
	demo("tables-columns", columns)

	title :=
		// #region title
		Table(getDriver()).
			Title("Employees").
			TitleDescription("Everyone on the payroll").
			TitleIcon(icons.Users).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
			)
		// #endregion title
	demo("tables-title", title)

	search :=
		// #region search
		Table(getDriver()).
			Columns(
				TextColumn("Name").Searchable(),
				TextColumn("Email").Searchable(),
				BadgeColumn("Status"), // not searched
			).
			SearchDebounce(300 * time.Millisecond) // wait 300ms after the last keystroke
		// #endregion search
	demo("tables-search", search)

	sorting :=
		// #region sorting
		Table(getDriver()).
			Columns(
				TextColumn("Name").Sortable(),
				BadgeColumn("Status").Sortable(),
				TextColumn("Amount").Label("Sales").Numeric().Sortable(),
			)
		// #endregion sorting
	demo("tables-sorting", sorting)

	singleSort :=
		// #region single-sort
		Table(getDriver()).
			Columns(
				TextColumn("Name").Sortable(),
				BadgeColumn("Status").Sortable(),
				TextColumn("Amount").Label("Sales").Numeric().Sortable(),
			).
			MultiSort(false).          // a new sort replaces the old one
			ActiveSortingLabels(false) // no "sorted by" chips
		// #endregion single-sort
	demo("tables-single-sort", singleSort)

	defaultSort :=
		// #region default-sort
		Table(getDriver()).
			Columns(
				TextColumn("Name").Sortable(),
				BadgeColumn("Status").Sortable(),
				TextColumn("Amount").Label("Sales").Numeric().Sortable(),
			).
			// Biggest sales first, until the user sorts by a column
			DefaultSort("Amount", driver.Descending)
		// #endregion default-sort
	demo("tables-default-sort", defaultSort)

	layout :=
		// #region column-layout
		Table(getDriver()).
			Columns(
				TextColumn("Name").Resizable(),
				TextColumn("Email").Toggleable().Resizable(),
				BadgeColumn("Status").Toggleable(),
				TextColumn("Amount").Label("Sales").HiddenByDefault(),
			).
			Reorderable() // drag column headers left and right
		// #endregion column-layout
	demo("tables-column-layout", layout)

	perPage :=
		// #region per-page
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
			).
			PerPage(5, 10, 25) // 5 rows by default
		// #endregion per-page
	demo("tables-per-page", perPage)

	simple :=
		// #region pagination-style
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
			).
			PerPage(4, 8).
			PaginationStyle(config.PaginationStyleSimple) // only previous / next
		// #endregion pagination-style
	demo("tables-pagination-simple", simple)

	infinite :=
		// #region infinite
		Table(crowdDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
				BadgeColumn("Status"),
			).
			PerPage(10). // then fetch 10 rows at a time
			InfiniteScroll().
			InfiniteScrollingBottomBar() // show the record count below the table
		// #endregion infinite
	demo("tables-infinite", infinite)

	empty :=
		// #region empty
		Table(emptyDriver()).
			Columns(
				TextColumn("Name").Searchable(),
				TextColumn("Email"),
			).
			EmptyMessage("Nobody here yet.")
		// #endregion empty
	demo("tables-empty", empty)

	compact :=
		// #region density
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Email"),
				BadgeColumn("Status"),
			).
			Compact() // or Mini(), or Density(config.TableDensityCompact)
		// #endregion density
	demo("tables-density", compact)

	click :=
		// #region click
		Table(getDriver()).
			Columns(
				TextColumn("Name").Searchable(),
				TextColumn("Email"),
			).
			Click(func(ctx *ctxtable.TableRowAction[Employee]) error {
				notification.New("You clicked " + ctx.Model.Name).Send(ctx)
				return nil
			})
		// #endregion click
	demo("tables-click", click)

	rowColor :=
		// #region row-color
		Table(getDriver()).
			Columns(
				TextColumn("Name"),
				BadgeColumn("Status"),
			).
			RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[Employee]) (string, error) {
				if ctx.Model != nil && ctx.Model.Status == "archived" {
					return "#fde68a", nil // text colour is picked for contrast
				}
				return "", nil
			})
		// #endregion row-color
	demo("tables-row-color", rowColor)

	hooks :=
		// #region view-hooks
		Table(getDriver()).
			Columns(
				TextColumn("Name").Searchable(),
				TextColumn("Email"),
			).
			ViewHook(table.HookToolbarEnd, templ.Raw(`<span class="text-sm opacity-70">Synced nightly</span>`)).
			ViewHookFn(table.HookFooterCentre, func(ctx *ctxdriver.Column) (templ.Component, error) {
				return templ.Raw(fmt.Sprintf("<span>Page %d</span>", ctx.TableRequest.Page)), nil
			})
		// #endregion view-hooks
	demo("tables-view-hooks", hooks)

	polling :=
		// #region poll-ms
		Table(tickerDriver()).
			Columns(
				TextColumn("Name"),
				TextColumn("Amount").Label("Sales").Numeric(),
			).
			PollInterval(1000 * time.Millisecond) // refresh every second
		// #endregion poll-ms
	demo("tables-polling", polling)
}

// crowd is a longer list, for scrolling through.
var (
	crowd   = crowdSeed()
	crowdMu sync.RWMutex
)

func crowdSeed() []Employee {
	var out []Employee
	for i := range 8 {
		for _, e := range seed() {
			e.ID += uint(i * 12)
			e.Email = fmt.Sprintf("user%d@example.com", e.ID)
			out = append(out, e)
		}
	}
	return out
}

func crowdDriver() driver.IDriver[Employee] {
	return slicedriver.New(&crowd, &crowdMu)
}

// emptyDriver lists a slice with no rows.
func emptyDriver() driver.IDriver[Employee] {
	var none []Employee
	return slicedriver.New(&none, &sync.RWMutex{})
}

// The snippets below compile but aren't live examples: they navigate away,
// need a real panel page, or only differ from a live example in a detail.

func clickURLExamples() {
	_ =
		// #region click-url
		// static
		Table(getDriver()).
			ClickURL("/admin") // every row visits the dashboard when clicked
	// #endregion click-url

	_ =
		// #region click-url-fn
		// callback
		Table(getDriver()).
			ClickURLFn(func(ctx *ctxdriver.TableRow[Employee]) (string, error) {
				// Visit the employee's page on click
				return fmt.Sprintf("/admin/employees/%d/view", ctx.Model.ID), nil
			})
	// #endregion click-url-fn

	// #region click-record-page
	viewPage := ViewPage(Form())

	Table(getDriver()).
		ClickRecordPage(viewPage) // e.g. /admin/employees/{id}/view
	// #endregion click-record-page

	// #region click-to-select
	Table(getDriver()).
		ClickToSelect().
		DoubleClick(func(ctx *ctxtable.TableRowAction[Employee]) error {
			ctx.Redirect(fmt.Sprintf("/admin/employees/%d/edit", ctx.Model.ID))
			return nil
		})
	// #endregion click-to-select

	// #region click-hidden-fn
	Table(getDriver()).
		Click(func(ctx *ctxtable.TableRowAction[Employee]) error {
			ctx.Redirect(fmt.Sprintf("/admin/employees/%d/edit", ctx.Model.ID))
			return nil
		}).
		// Inactive employees can't be opened by a click
		ClickHiddenFn(func(ctx *ctxtable.TableRowAction[Employee]) (bool, error) {
			return !ctx.Model.Active, nil
		})
	// #endregion click-hidden-fn
}

func driverExamples(d driver.IDriver[Employee]) {
	// #region driver
	Table(d) // a driver up front

	Table().Driver(d) // or later on
	// #endregion driver

	// #region driver-fn
	Table().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Employee], error) {
			// Runs on every table request: pick the data source for this one
			return getDriver(), nil
		})
	// #endregion driver-fn
}

func pollExamples() {
	// #region poll
	// static
	Table(getDriver()).
		Poll() // polls every 4 seconds (table.DefaultPollRateMs)

	// static with rate
	Table(getDriver()).
		PollInterval(500 * time.Millisecond) // polls every 500ms

	// callbacks
	Table(getDriver()).
		PollFn(func(ctx *ctxdriver.Table) (bool, error) {
			return ctx.TableRequest.Search == "", nil // only poll while not searching
		})

	Table(getDriver()).
		PollIntervalFn(func(ctx *ctxdriver.Table) (time.Duration, error) {
			return 5 * time.Second, nil
		})
	// #endregion poll
}

func positionExamples() {
	// #region bulk-action-position
	// static
	Table(getDriver()).
		BulkActionPosition(config.BulkActionsHeader). // Place in header - default
		BulkActionPosition(config.BulkActionsFooter). // Place in footer
		BulkActionPosition(config.BulkActionsHidden)  // Hide

	// callback
	Table(getDriver()).
		BulkActionPositionFn(func(ctx *ctxdriver.Table) (config.BulkActionsPosition, error) {
			return config.BulkActionsHeader, nil
		})
	// #endregion bulk-action-position

	// #region active-filter-position
	// static
	Table(getDriver()).
		ActiveFilterPosition(config.ActiveFilterHeader). // Place in header - default
		ActiveFilterPosition(config.ActiveFilterFooter). // Place in footer
		ActiveFilterPosition(config.ActiveFilterHidden)  // Hide

	// callback
	Table(getDriver()).
		ActiveFilterPositionFn(func(ctx *ctxdriver.Table) (config.ActiveFilterPosition, error) {
			return config.ActiveFilterHeader, nil
		})
	// #endregion active-filter-position
}

func actionExamples() {
	// #region filters
	Table(getDriver()).
		Filters(
			TextFilter("Name"),
			SwitchFilter("Active"),
			//...
		)
	// #endregion filters

	// #region header-actions
	Table(getDriver()).
		HeaderActions(
			HeaderAction("export"),
			//...
		)
	// #endregion header-actions

	// #region row-actions
	Table(getDriver()).
		RowActions(
			RowAction("delete"),
			RowAction("duplicate"),
			//...
		)
	// #endregion row-actions

	// #region bulk-actions
	Table(getDriver()).
		BulkActions(
			BulkAction("delete_all"),
			BulkAction("run_report"),
		)
	// #endregion bulk-actions

	// #region grouped-actions
	Table(getDriver()).
		GroupedActions(
			GroupedActions().MenuActions(
				MenuAction("edit"),
				MenuAction("archive"),
			),
		).
		GroupedActionLeft().    // next to the checkbox instead of the right edge
		RightClickContextMenu() // right-clicking a row opens the menu too
	// #endregion grouped-actions
}

// stateStore stands in for wherever you keep per-user settings.
var stateStore = map[string]request.TableRequest{}

func persistExamples() {
	// #region persist
	Table(getDriver()).
		ID("employees"). // a stable id to save the state under
		Persist()
	// #endregion persist

	// #region persist-server
	Table(getDriver()).
		ID("employees").
		Persist().
		LoadTableStateUsing(func(ctx *ctxdriver.Table, feID string) (*request.TableRequest, error) {
			state, ok := stateStore[feID] // e.g. keyed by user + feID in your database
			if !ok {
				return nil, nil // nothing saved: use the table's defaults
			}
			return &state, nil
		}).
		SaveTableStateUsing(func(ctx *ctxdriver.Table, feID string, state request.TableRequest) error {
			stateStore[feID] = state
			return nil
		})
	// #endregion persist-server

	// #region attributes
	Table(getDriver()).
		Attributes(templ.Attributes{"data-testid": "employees"}).
		RowAttributesFn(func(ctx *ctxtable.TableRowAction[Employee]) (templ.Attributes, error) {
			if ctx.Model != nil && !ctx.Model.Active {
				// "class" replaces the default, so keep ir-table-row
				return templ.Attributes{"class": "ir-table-row opacity-50"}, nil
			}
			return nil, nil
		})
	// #endregion attributes
}

var (
	_ = clickURLExamples
	_ = driverExamples
	_ = pollExamples
	_ = positionExamples
	_ = actionExamples
	_ = persistExamples
)
