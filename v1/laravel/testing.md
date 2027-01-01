# Testing
`iridiumtest.New` is Laravel's `laraveltest.New` with `APP_ENV=testing` and `laraveltest.RefreshDatabase`. Each test gets a migrated database, and every query, the app's included, runs in a transaction that rolls back when the test ends. Panels on [`laraveldriver`](./models.md) query the request's database, so they read and write the test's rows.

```go
import "github.com/goiridium/iridium-laravel/iridiumtest"

func TestAdminsSeeThePosts(t *testing.T) {
	client := iridiumtest.New(t, bootstrap.Options())
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })

	// ActingAs signs in to the panels too.
	client.NewBrowser().ActingAs(&admin).Get("/admin/post").AssertOK()
}
```

## Forms and actions
Iridium's forms and actions post as htmx does. Load the page first, then post with `HX-Request: true` and the `X-CSRF-Token` header the page's response carried. A form is posted to its page's path and `/form/action`, and also sends the page's hidden `_iridium_state` field:

```go
var formState = regexp.MustCompile(`name="_iridium_state" value="([^"]*)"`)

// submit posts the form on page with values. A switch is "true" or "false",
// and one left out of values is saved as off.
func submit(t *testing.T, browser *laraveltest.Client, page string, values url.Values) *webtest.Response {
	t.Helper()
	loaded := browser.Get(page).AssertOK()
	state := formState.FindStringSubmatch(loaded.Body)
	if state == nil {
		t.Fatalf("no Iridium form on %s", page)
	}
	values.Set("_iridium_state", html.UnescapeString(state[1]))
	return browser.
		WithHeader("HX-Request", "true").
		WithHeader("X-CSRF-Token", loaded.Header.Get("X-CSRF-Token")).
		Post(page+"/form/action", values)
}
```

A form that saves answers 200, and one with a field that isn't valid 422:

```go
browser := client.NewBrowser().ActingAs(&admin)
submit(t, browser, "/admin/post/create", url.Values{"Title": {""}, "Body": {"World"}}).AssertUnprocessable()
submit(t, browser, "/admin/post/create", url.Values{"Title": {"Hello"}, "Body": {"World"}}).AssertOK()
client.AssertDatabaseHas("posts", db.Values{"title": "Hello"})
```

## Toasts and refreshes
Toasts and refreshes go over the user's event stream. (The response to an htmx request [carries its toasts](../docs/notifications/index.md#how-notifications-reach-the-browser) too, but encoded in a comment.) To see them in a test, give the app's broker a relay function. It receives each message as it's sent:

```go
broker := admin.App().Broker()
broker.Relay(func(e sse.Envelope) {
	if e.UserID != "" {
		t.Logf("to user %s: %s", e.UserID, e.Content) // a toast
	} else {
		t.Logf("to everyone: %s", e.Key) // a refresh
	}
})
t.Cleanup(func() { broker.Relay(nil) })
```

`fn` runs on the sender's goroutine, so guard what it writes with a mutex if the test reads it concurrently. A later `Relay` call replaces it.

## S3
`iridiumtest.NewFakeS3(t, bucket)` is an in-memory bucket. Its `Env()` points the `s3` disk at it.

## One app per process
The plugin builds the Iridium app once per process, from the first client's settings, and every client mounts that app. Tests that need other plugin settings go in a package of their own.

A GORM pool (`WithGORM`) can't see a test's transaction. Test `gormdriver` panels with `laraveltest.New` on a migrated database file, without `RefreshDatabase`.
