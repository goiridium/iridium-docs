package testguide

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/network/middleware"
)

// #region list
func TestBookList(t *testing.T) {
	books := []Book{{ID: 1, Title: "Dune", Author: "Frank Herbert", Year: 1965}}
	b := newBrowser(t, NewApp(testConfig(), slicedriver.New(&books, nil), signedInAs(editor)))

	res := b.get("/admin/books/list")
	if res.Code != http.StatusOK {
		t.Fatalf("status %d", res.Code)
	}
	for _, want := range []string{"Title", "Author", "Dune", "Frank Herbert"} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("the list doesn't show %q", want)
		}
	}
}

// #endregion list

// #region create
func TestCreateBook(t *testing.T) {
	books := []Book{{ID: 1, Title: "Dune", Author: "Frank Herbert", Year: 1965}}
	b := newBrowser(t, NewApp(testConfig(), slicedriver.New(&books, nil), signedInAs(editor)))

	res := b.submit("/admin/books/create", url.Values{
		"Title":  {"  The Hobbit "},
		"Author": {"J. R. R. Tolkien"},
		"Year":   {"1937"},
	})
	if res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	// ctx.Redirect answers with HX-Location: htmx swaps the list in.
	if got := res.Header.Get("HX-Location"); !strings.Contains(got, `"path":"/admin/books/list"`) {
		t.Errorf("HX-Location %q, want the list", got)
	}
	if len(books) != 2 || books[1].Title != "The Hobbit" || books[1].Year != 1937 {
		t.Fatalf("saved %+v", books)
	}
}

// #endregion create

// #region invalid
func TestCreateBookNeedsATitle(t *testing.T) {
	var books []Book
	b := newBrowser(t, NewApp(testConfig(), slicedriver.New(&books, nil), signedInAs(editor)))

	res := b.submit("/admin/books/create", url.Values{"Author": {"Anonymous"}})
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", res.Code)
	}
	if got := fieldError(res.Body, "Title"); got != "This field is required" {
		t.Errorf("Title error %q", got)
	}
	if len(books) != 0 {
		t.Errorf("saved %+v", books)
	}
}

// #endregion invalid

// #region live
func TestYearInTheFuture(t *testing.T) {
	var books []Book
	b := newBrowser(t, NewApp(testConfig(), slicedriver.New(&books, nil), signedInAs(editor)))

	res := b.live("/admin/books/create", "Year", "3000")
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", res.Code)
	}
	if got := fieldError(res.Body, "Year"); got != "That year hasn't happened yet." {
		t.Errorf("Year error %q", got)
	}
}

// #endregion live

// #region halt
func TestDuplicateTitleIsRefused(t *testing.T) {
	books := []Book{{ID: 1, Title: "Dune", Author: "Frank Herbert", Year: 1965}}
	b := newBrowser(t, NewApp(testConfig(), slicedriver.New(&books, nil), signedInAs(editor)))

	res := b.submit("/admin/books/create", url.Values{"Title": {"Dune"}, "Author": {"Someone"}})
	// ctx.Halt answers 422 too, marked with X-Iridium-Halt. Its message is a
	// toast, sent over the panel's SSE stream, so it isn't in this response:
	// AddBook's test checks it.
	if res.Code != http.StatusUnprocessableEntity || res.Header.Get("X-Iridium-Halt") != "true" || len(books) != 1 {
		t.Fatalf("status %d, halt %q, books %+v", res.Code, res.Header.Get("X-Iridium-Halt"), books)
	}
}

// #endregion halt

// #region signed-out
func TestSignedOutVisitorsGoToTheLoginPage(t *testing.T) {
	var books []Book
	app := NewApp(testConfig(), slicedriver.New(&books, nil), middleware.RequireUserAccount)

	res := httptest.NewRecorder()
	app.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/admin/books/list", nil))

	if res.Code < 300 || res.Code > 399 || res.Header().Get("Location") != "/admin/login" {
		t.Fatalf("got %d to %q, want a redirect to /admin/login", res.Code, res.Header().Get("Location"))
	}
}

// #endregion signed-out
