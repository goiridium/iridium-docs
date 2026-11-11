package testguide

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

// The app the tests in this package run against. Nothing here runs in the
// docs sandbox: these are ordinary functions, called only from the tests.

// #region logic
var ErrDuplicateTitle = errors.New("we already have a book with that title")

// AddBook is the business logic behind the create form: tidy the book up,
// refuse a duplicate title, then store it. It only needs a driver, so a test
// can call it without a form or a request.
func AddBook(ctx context.Context, d driver.IDriver[Book], b *Book) (*Book, error) {
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)

	page, err := d.Query(ctx, driver.Query{
		Filters: []driver.Filter{{Name: "Title", Values: []string{b.Title}}},
		Limit:   1,
	})
	if err != nil {
		return nil, err
	}
	if page.Total > 0 {
		return nil, ErrDuplicateTitle
	}

	saved, err := d.Create(ctx, b)
	if err != nil {
		return nil, err
	}
	return saved[0], nil
}

// #endregion logic

// #region resource
func NewBookResource(d driver.IDriver[Book]) BookResource {
	table := Table(d).Columns(
		TextColumn("Title").Sortable(),
		TextColumn("Author"),
		TextColumn("Year"),
	)

	form := Form(d).Schema(
		FormInput("Title").Required(),
		FormInput("Author").Required(),
		FormInput("Year").Integer().
			Live().
			AfterStateUpdated(func(year int, ctx FieldContext) (int, error) {
				if year > time.Now().Year() {
					ctx.Fail("That year hasn't happened yet.")
				}
				return year, nil
			}),
	)

	list := ListPage(table)
	create := CreatePage(form.Copy().Action(func(ctx *ctxForm.FormSubmit[Book]) error {
		b, err := ctx.FormModel()
		if err != nil {
			return err
		}
		if _, err := AddBook(ctx.Request.Context(), ctx.Driver, b); err != nil {
			return ctx.Halt(err.Error()) // shown to the user as a toast
		}
		url, err := list.URL(ctx.Request)
		if err != nil {
			return err
		}
		ctx.HXRedirect(url)
		return nil
	}))

	return Resource("Books").Pages(list, create, EditPage(form))
}

// #endregion resource

// #region app
// NewApp builds the whole app on a fresh mux. main serves it, and the tests
// call it too, with a test config and an in-memory driver.
func NewApp(cfg *config.IridiumConfig, books driver.IDriver[Book]) http.Handler {
	mux := http.NewServeMux()
	admin := panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(NewBookResource(books)).
		Middleware(
			middleware.RecoveryMiddleware,
			middleware.SecurityHeaders,
			middleware.CSRFMiddleware,
		).
		PanelMiddleware(middleware.Spa)

	iridium.NewIridiumApp(cfg).
		RegisterPanels(admin).
		Initialize(mux)
	return mux
}

// #endregion app

// runApp is what main does in a real app (shown on the page, never called).
func runApp(books driver.IDriver[Book]) error {
	// #region main
	cfg := config.NewIridiumConfig()
	cfg.AppEnv = os.Getenv("APP_ENV")
	cfg.AppKey = os.Getenv("APP_KEY")
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

	return http.ListenAndServe(":8080", NewApp(cfg, books))
	// #endregion main
}

var _ = runApp
