package pages

import (
	"fmt"
	"net/http"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

// Examples for v1/docs/resources/index.md. Each region is what the page
// shows, and the live example below it runs that exact code.

func init() {
	// The quick look on v1/docs/getting-started/index.md runs exactly the
	// definitions and resource shown there.
	demoPanel("intro-books", "books", func() []pages.IPanelItem {
		return []pages.IPanelItem{NewBookResource()}
	})
	demoPanel("resources-books", "books", func() []pages.IPanelItem {
		return []pages.IPanelItem{NewLinkedBookResource()}
	})
	demoPanel("resources-nav", "books", func() []pages.IPanelItem {
		return []pages.IPanelItem{navBooks(), navOutOfStock(), navPicks()}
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
		NavIcon(icons.BookOpen).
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
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(NewBookResource()).
		Middleware(middleware.Recovery, middleware.SecurityHeaders, middleware.CSRF).
		PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPages)
	// #endregion register
}

// #region linked
func NewLinkedBookResource() BookResource {
	f := GetBookForm(booksDriver)

	view := ViewPage(f).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[Book]) (string, error) {
			return ctx.Model.Title, nil
		})
	edit := EditPage(f).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[Book]) (string, error) {
			return "Edit " + ctx.Model.Title, nil
		})
	view.HeaderActions(
		RecordAction("Edit").
			Icon(icons.Pencil).
			Callback(func(ctx *ctxpanel.PanelPageRecord[Book]) error {
				// {id} comes from the current request: on /books/7/view
				// this is /books/7/edit.
				url, err := edit.URL(ctx.Request)
				if err != nil {
					return err
				}
				ctx.Redirect(url)
				return nil
			}),
	)

	// Clicking a row opens that book's view page.
	list := ListPage(GetBookTable(booksDriver).ClickRecordPage(view)).
		Title("Books")

	// Saving the create form returns to the list.
	create := CreatePage(f.Copy().Action(func(ctx *ctxform.FormSubmit[Book]) error {
		if _, err := ctx.Save(); err != nil {
			return err
		}
		url, err := list.URL(ctx.Request)
		if err != nil {
			return err
		}
		ctx.Redirect(url)
		return nil
	}))

	list.HeaderActions(
		Action("New book").
			Icon(icons.Plus).
			Callback(func(ctx *ctxpanel.PanelPage) error {
				url, err := create.URL(ctx.Request)
				if err != nil {
					return err
				}
				ctx.Redirect(url)
				return nil
			}),
	)

	return Resource("Books").
		NavIcon(icons.BookOpen).
		Pages(list, create, view, edit)
}

// #endregion linked

// #region nav
func navBooks() BookResource {
	return Resource("Books").
		NavGroup("Catalog").
		NavIcon(icons.BookOpen).
		NavOrder(1).
		NavTooltip("Every book in the shop").
		// Resolved each time the sidebar renders, so the count stays fresh.
		NavLabelFn(func(ctx *ctxpanel.PanelPage) (string, error) {
			page, err := booksDriver.Query(ctx.Request.Context(), driver.Query{Limit: 1})
			if err != nil {
				return "Books", nil
			}
			return fmt.Sprintf("Books (%d)", page.Total), nil
		}).
		Pages(ListPage(GetBookTable(booksDriver)))
}

func navOutOfStock() BookResource {
	return Resource("Out of stock").
		NavGroup("Catalog").
		NavIcon(icons.Archive).
		NavOrder(2).
		Pages(ListPage(GetBookTable(outOfStockDriver())))
}

func navPicks() BookResource {
	return Resource("Staff picks").
		Slug("picks"). // served at /picks/... instead of /staff-picks/...
		NavGroup("Featured").
		NavIcon(icons.Bookmark).
		Pages(ListPage(GetBookTable(booksDriver)))
}

// #endregion nav

// outOfStockDriver only sees the books that aren't in stock.
func outOfStockDriver() driver.IDriver[Book] {
	return slicedriver.New(&books, &booksMu).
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
