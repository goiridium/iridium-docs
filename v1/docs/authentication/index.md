# Authentication & Authorization
By default, Iridium operates without user logins or a permission system: anyone who can reach your panel can use it.

You add both yourself, with a few pieces Iridium gives you.

## Authentication
Iridium signs users in against your own user model, keeps them signed in with a session cookie, and sends anyone who isn't signed in to your panel's login page.

You'll need:
* a user type of your own that implements `user.IUser` (just `GetID() string`, plus `GetPasswordHash()` to sign in with a password),
* a `user.Provider` that finds your users, given to Iridium's session guard in your config: `cfg.Guard = sessionguard.New(users)`,
* a login page at `<panel>/login`, either Iridium's example page or [your own](logins/login_page.md),
* `middleware.RequireUserAccount` in your panel's `AuthMiddleware`.

Sessions live entirely in a signed, encrypted cookie (with [gorilla/sessions](https://github.com/gorilla/sessions)): there's no session table or cache to run, and an active user's session is renewed as they work. Anywhere in Iridium, `ctx.User()` gives you back the signed in user. If your users sign in somewhere else (another framework, a single sign-on proxy), your own guard tells Iridium who they are instead.

<IridiumDemo id="p/auth-login/login" :min-height="520" />

*Sign in with **demo@example.com** and the password **password**. It runs in your browser, with accounts kept in memory.*

* [Get Started](logins/user_auth.md)
* [Custom Login Page](logins/login_page.md)

## Authorization
Once users are signed in, you decide what each of them can do. Every access check is a page's, group's, resource's or action's `Authorize`: see a [page's access](../pages/common_methods.md#access) and an [action's](../actions/index.md#authorization). A check returns an `auth.Response` (from `github.com/goiridium/iridium/bootstrap/auth`), which allows or denies and says how, and an error for a check that failed (a query that didn't run):

```go
Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
    u, ok := ctx.UserAs[*models.User]()
    return auth.AllowIf(ok && u.IsAdmin()), nil
})
```

`auth.AllowWhen(check)` turns a yes-or-no `func(ctx) bool` into such a check: `Authorize(auth.AllowWhen(isAdmin))`.

Put the rules themselves in methods on your user type (`u.Can(models.PermRefunds)`, `u.IsAdmin()`), and the checks your pages share in one small package (`access.Admin`, `access.Can(perm)`), so one method answers for every place that asks. A field's `HiddenFn` or `DisabledFn` can call the same methods.

## FAQ
* Can I use my own User model?
  * Yes, and it's required. Iridium works with a `user.IUser` interface, and you define your own user type that implements it, and the provider that finds it. See [Get Started](logins/user_auth.md).
* Can a user be signed out everywhere at once?
  * Not one user on their own: sessions aren't stored on the server. See [signing out](logins/user_auth.md#signing-out).
