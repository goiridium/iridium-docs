package pages

import (
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/panel"
)

// Examples for v1/docs/resources/index.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	// The quick look on v1/docs/getting-started/index.md runs exactly the
	// definitions and resource shown there.
	demoPanel("intro-books", "books/list", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{NewBookResource()}
	})
	demoPanel("resources-books", "books/list", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{NewLinkedBookResource()}
	})
	demoPanel("resources-nav", "books/list", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{navBooks(), navOutOfStock(), navPicks()}
	})
}

// #region definitions
// GetBookTable lists the books.
func GetBookTable(d driver.IDriver[Book]) *BookTable {
	return Table(d).
		Columns(
			TextColumn("Title").Sortable(),
			TextColumn("Author").Sortable(),
			BadgeColumn("Genre"),
			TextColumn("Year").Sortable(),
		)
}

// GetBookForm is shared by the create, view and edit pages.
func GetBookForm(d driver.IDriver[Book]) *BookForm {
	return Form(d).
		Schema(
			FormInput("Title").Required(),
			FormInput("Author").Required(),
			FormSelect("Genre").Options(genres),
			FormInput("Year").Integer(),
			FormSwitch("InStock").Label("In stock"),
		)
}

// #endregion definitions

// #region resource
func NewBookResource() BookResource {
	return Resource("Books").
		NavigationIcon(icons.BookOpen).
		Pages(
			ListPage(GetBookTable(booksDriver)),
			CreatePage(GetBookForm(booksDriver)),
			ViewPage(GetBookForm(booksDriver)),
			EditPage(GetBookForm(booksDriver)),
		)
}

// #endregion resource

// registerBooks is shown in the docs; the sandbox mounts its panels itself.
func registerBooks(mux *http.ServeMux) *panel.Panel {
	// #region register
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(NewBookResource())
	// #endregion register
}

// #region linked
func NewLinkedBookResource() BookResource {
	f := GetBookForm(booksDriver)

	view := ViewPage(f).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[Book]) string {
			return ctx.Model.Title
		})
	edit := EditPage(f).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[Book]) string {
			return "Edit " + ctx.Model.Title
		})
	view.HeaderActions(
		RecordAction("Edit").
			Icon(icons.Pencil).
			Callback(func(ctx *ctxPanel.PanelPageRecord[Book]) error {
				// {id} comes from the current request: on /books/7/view
				// this is /books/7/edit.
				url, err := edit.URL(ctx.Request)
				if err != nil {
					return err
				}
				ctx.HXRedirect(url)
				return nil
			}),
	)

	// Clicking a row opens that book's view page.
	list := ListPage(GetBookTable(booksDriver).ClickRecordPage(view)).
		Title("Books")

	// Saving the create form returns to the list.
	create := CreatePage(f.Copy().Action(func(ctx *ctxForm.FormSubmit[Book]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		url, err := list.URL(ctx.Request)
		if err != nil {
			return err
		}
		ctx.HXRedirect(url)
		return nil
	}))

	list.HeaderActions(
		Action("New book").
			Icon(icons.Plus).
			Callback(func(ctx *ctxPanel.PanelPage) error {
				url, err := create.URL(ctx.Request)
				if err != nil {
					return err
				}
				ctx.HXRedirect(url)
				return nil
			}),
	)

	return Resource("Books").
		NavigationIcon(icons.BookOpen).
		Pages(list, create, view, edit)
}

// #endregion linked

// #region nav
func navBooks() BookResource {
	return Resource("Books").
		NavigationGroup("Catalog").
		NavigationIcon(icons.BookOpen).
		NavigationOrder(1).
		NavigationTooltip("Every book in the shop").
		// Resolved each time the sidebar renders, so the count stays fresh.
		NavigationLabelFn(func(ctx *ctxPanel.PanelPage) string {
			page, err := booksDriver.Query(ctx.Request.Context(), driver.Query{Limit: 1})
			if err != nil {
				return "Books"
			}
			return fmt.Sprintf("Books (%d)", page.Total)
		}).
		Pages(ListPage(GetBookTable(booksDriver)))
}

func navOutOfStock() BookResource {
	return Resource("Out of stock").
		NavigationGroup("Catalog").
		NavigationIcon(icons.Archive).
		NavigationOrder(2).
		Pages(ListPage(GetBookTable(outOfStockDriver())))
}

func navPicks() BookResource {
	return Resource("Staff picks").
		Slug("picks"). // served at /picks/... instead of /staff-picks/...
		NavigationGroup("Featured").
		NavigationIcon(icons.Bookmark).
		Pages(ListPage(GetBookTable(booksDriver)))
}

// #endregion nav

// outOfStockDriver only sees the books that aren't in stock.
func outOfStockDriver() driver.IDriver[Book] {
	return slicedriver.NewSliceDriver(&books, &booksMu).
		WithGlobalQuery(func(get func(i int) *Book, n int) []int {
			var keep []int
			for i := 0; i < n; i++ {
				if !get(i).InStock {
					keep = append(keep, i)
				}
			}
			return keep
		})
}

var (
	_ = registerBooks
)

// NewBookResourceWithReport is shown in the docs only.
func NewBookResourceWithReport() BookResource {
	// #region custom-subpage
	return Resource("Books").
		Pages(
			ListPage(GetBookTable(booksDriver)),
			PanelCustomPage("Report").Content(readingReport()), // served at /books/report
		)
	// #endregion custom-subpage
}
