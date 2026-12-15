package testguide

import (
	"bytes"
	"encoding/base64"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/driver/slicedriver"
)

// #region config
func testConfig() *config.IridiumConfig {
	cfg := config.New()
	cfg.AppEnv = config.EnvTest // a development value: Iridium's internal asserts panic
	cfg.EnableInternalLogging = false
	cfg.TimeZone = time.UTC
	// Fixed, made-up keys. They only have to be the right size.
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("e"), 32))
	return cfg
}

// #endregion config

// #region browser
// browser is just enough of a browser to test an Iridium app: it keeps the
// cookies, sends the CSRF token back, and submits forms the way htmx does.
type browser struct {
	t      *testing.T
	server *httptest.Server
	client *http.Client
	csrf   string
}

type response struct {
	Code   int
	Header http.Header
	Body   string
}

func newBrowser(t *testing.T, app http.Handler) *browser {
	t.Helper()
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &browser{t: t, server: server, client: &http.Client{Jar: jar}}
}

func (b *browser) do(method, path string, body url.Values, header http.Header) response {
	b.t.Helper()
	req, err := http.NewRequest(method, b.server.URL+path, strings.NewReader(body.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	for k, v := range header {
		req.Header[k] = v
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		req.Header.Set("X-CSRF-Token", b.csrf) // CSRF checks it
	}
	res, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	// CSRF sends the session's token on every response.
	if token := res.Header.Get("X-CSRF-Token"); token != "" {
		b.csrf = token
	}
	return response{Code: res.StatusCode, Header: res.Header, Body: string(data)}
}

func (b *browser) get(path string) response {
	b.t.Helper()
	return b.do(http.MethodGet, path, nil, nil)
}

// #endregion browser

// #region submit
// submit opens page, fills its form with what the page rendered, changes the
// fields in values, and posts it to the form's action route.
func (b *browser) submit(page string, values url.Values) response {
	b.t.Helper()
	f := b.openForm(page)
	return b.do(http.MethodPost, f.action, f.with(values),
		http.Header{"HX-Current-URL": {b.server.URL + page}})
}

// live opens page, changes one field the way a user would, and posts the form
// to its live route, naming the field that changed.
func (b *browser) live(page, field, value string) response {
	b.t.Helper()
	f := b.openForm(page)
	liveURL := strings.Replace(f.action, "/form/action", "/form/live", 1)
	return b.do(http.MethodPost, liveURL, f.with(url.Values{field: {value}}),
		http.Header{"HX-Current-URL": {b.server.URL + page}, "X-Iridium-Field": {field}})
}

// #endregion submit

// #region form
// renderedForm is the first Iridium form on a page: where it posts, and the
// values a browser would send for it, the sealed form state included.
type renderedForm struct {
	action string
	values url.Values
}

func (f renderedForm) with(changes url.Values) url.Values {
	values := url.Values{}
	for k, v := range f.values {
		values[k] = v
	}
	for k, v := range changes {
		values[k] = v
	}
	return values
}

var (
	formTag   = regexp.MustCompile(`(?s)<form [^>]*hx-post="([^"]*/form/action[^"]*)"[^>]*>(.*?)</form>`)
	inputTag  = regexp.MustCompile(`<input ([^>]*)>`)
	textarea  = regexp.MustCompile(`(?s)<textarea ([^>]*)>(.*?)</textarea>`)
	attribute = regexp.MustCompile(`([\w:@.-]+)="([^"]*)"`)
)

// openForm reads the form the way a browser would: the values of its inputs
// (selects and switches keep theirs in inputs too) and textareas. It doesn't
// upload files or run Alpine, so repeaters you add rows to, and anything
// else the browser builds, is up to you: put it in submit's values.
func (b *browser) openForm(page string) renderedForm {
	b.t.Helper()
	res := b.get(page)
	m := formTag.FindStringSubmatch(res.Body)
	if res.Code != http.StatusOK || m == nil {
		b.t.Fatalf("GET %s: status %d, no Iridium form", page, res.Code)
	}
	f := renderedForm{action: html.UnescapeString(m[1]), values: url.Values{}}
	for _, tag := range inputTag.FindAllStringSubmatch(m[2], -1) {
		attrs := attributes(tag[1])
		switch attrs["type"] {
		case "submit", "button", "file":
			continue
		case "checkbox", "radio":
			if !strings.Contains(" "+tag[1]+" ", " checked ") {
				continue
			}
		}
		if name := attrs["name"]; name != "" {
			f.values.Add(name, attrs["value"])
		}
	}
	for _, tag := range textarea.FindAllStringSubmatch(m[2], -1) {
		if name := attributes(tag[1])["name"]; name != "" {
			// Like a browser, drop the newline that follows <textarea>.
			f.values.Add(name, strings.TrimPrefix(html.UnescapeString(tag[2]), "\n"))
		}
	}
	return f
}

func attributes(tag string) map[string]string {
	attrs := map[string]string{}
	for _, a := range attribute.FindAllStringSubmatch(tag, -1) {
		attrs[a[1]] = html.UnescapeString(a[2])
	}
	return attrs
}

// fieldError returns the validation message shown under a field, if any.
func fieldError(body, field string) string {
	re := regexp.MustCompile(`<p id="` + regexp.QuoteMeta(field) + `-error"[^>]*>([^<]*)</p>`)
	if m := re.FindStringSubmatch(body); m != nil {
		return html.UnescapeString(m[1])
	}
	return ""
}

// #endregion form

// #region signed-in
// signedInAs is a guard (guard.Guard) that says every request is u's. Given
// to the test's config in place of sessionguard, it signs u in without a
// login form: RequireUserAccount lets u through, and pages see u through
// ctx.User() and ctx.UserAs.
type signedInAs struct{ user *User }

func (g signedInAs) User(*http.Request) (user.IUser, error) { return g.user, nil }

func (g signedInAs) LoginURL(_ *http.Request, panelPath, _ string) string {
	return panelPath + "/login"
}

func (g signedInAs) Logout(http.ResponseWriter, *http.Request, string) (string, error) {
	return "/", nil
}

// #endregion signed-in

// #region new-app
// newApp builds the app for a test over books, with g as its guard.
func newApp(t *testing.T, g guard.Guard, books *[]Book) http.Handler {
	t.Helper()
	cfg := testConfig()
	cfg.Guard = g
	app, err := NewApp(cfg, slicedriver.New(books, nil))
	if err != nil {
		t.Fatal(err)
	}
	return app
}

// #endregion new-app

var editor = &User{ID: 1, Email: "editor@example.com"}
