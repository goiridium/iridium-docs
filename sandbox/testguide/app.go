package testguide

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	pagesmodel "github.com/goiridium/iridium-docs/sandbox/pages"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/context/ctxform"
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
			AfterStateUpdatedAs(func(year int, ctx *ctxform.Field[pagesmodel.Book]) (int, error) {
				if year > time.Now().Year() {
					ctx.Fail("That year hasn't happened yet.")
				}
				return year, nil
			}),
	)

	list := ListPage(table)
	create := CreatePage(form.Copy().Action(func(ctx *ctxform.FormSubmit[Book]) error {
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
		ctx.Redirect(url)
		return nil
	}))

	return Resource("Books").Pages(list, create, EditPage(form))
}

// #endregion resource

// #region app
// NewApp builds the whole app on a fresh mux. main serves it, and the tests
// call it too, with a test config (whose guard says who is signed in) and an
// in-memory driver.
func NewApp(cfg *config.IridiumConfig, books driver.IDriver[Book]) (http.Handler, error) {
	app, err := iridium.NewApp(cfg)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	admin := panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(NewBookResource(books)).
		AuthMiddleware(middleware.RequireUserAccount).
		Middleware(
			middleware.Recovery,
			middleware.SecurityHeaders,
			middleware.CSRF,
		).
		PanelMiddleware(middleware.Spa)

	app.RegisterPanels(admin).Initialize(mux)
	// Not served through app.Serve, so give each request the app here.
	return app.Middleware(mux), nil
}

// #endregion app

// runApp is what main does in a real app (shown on the page, never called).
func runApp(books driver.IDriver[Book]) error {
	// #region main
	cfg := config.New()
	cfg.AppEnv, _ = config.ParseEnv(os.Getenv("APP_ENV"))
	cfg.AppKey = os.Getenv("APP_KEY")
	cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")

	cfg.Guard = sessionguard.New(Users{}) // signs users in with a password
	app, err := NewApp(cfg, books)
	if err != nil {
		return err
	}
	return http.ListenAndServe(":8080", app)
	// #endregion main
}

var _ = runApp
