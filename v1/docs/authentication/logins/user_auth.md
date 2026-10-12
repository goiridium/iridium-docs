# Getting started with User Authentication
To get started with user authentication, you'll need to create and register a user model, give your panel a login page, and add the authentication middleware to your panel.

Here's where we're headed:

<IridiumDemo id="p/auth-login/login" :min-height="520" />

*Sign in with **demo@example.com** / **password** (an admin), or **viewer@example.com** / **password**. The accounts live in memory, in your browser.*

## Creating a user model
Internally, Iridium's authentication works with a `user.IUser` interface (from `github.com/goiridium/iridium/core/auth/user`). Create, or update, your own `User` model so that it implements it:

```go
type IUser interface {
    GetID() uint
    GetIdentifier() string
    GetPasswordHash() string
    GetByID(id uint) (IUser, error)
    GetByIdentifier(identifier string) (IUser, error)
}
```

* `GetID`: the user's ID. It's what the session cookie stores, so it must be unique and not `0`.
* `GetIdentifier`: what users sign in with, usually their email or username.
* `GetPasswordHash`: their stored bcrypt hash.
* `GetByID`: loads a user by ID. Iridium calls it on every request, to check the session's user still exists.
* `GetByIdentifier`: finds the account a sign-in names.

<<< @/sandbox/auth/user.go#user{go}

Our example keeps its accounts in a slice. With a database, the two lookups are queries. With GORM, for example:

```go
func (u *User) GetByID(id uint) (user.IUser, error) {
    var found User
    if err := db.First(&found, id).Error; err != nil {
        return nil, err
    }
    return &found, nil
}

func (u *User) GetByIdentifier(identifier string) (user.IUser, error) {
    var found User
    if err := db.Where("email = ?", identifier).First(&found).Error; err != nil {
        return nil, err
    }
    return &found, nil
}
```

:::warning Not found is an error
When there's no such user, return an error. `GetByIdentifier` returning a `nil` `*User` with no error makes sign-in panic.
:::

### Registering your user type
Register your type when your app starts, so Iridium can recreate your users and hand them back to you:

<<< @/sandbox/auth/user.go#register{go}

There's one user type per application. Forget to register it and signing in panics.

### Passwords
Store a bcrypt hash, never the password. `HashPassword` (from `github.com/goiridium/iridium/core/context`) makes one, at cost 12:

<<< @/sandbox/auth/user.go#hash{go}

Hashes made at another cost still verify. To move older hashes to cost 12 as users sign in, give your user type an `UpdatePasswordHash(hash string) error` method (`user.PasswordHashUpdater`): after a successful sign-in with a hash of another cost, Iridium hashes the password again and passes you the new hash to save.

## A login page
`RequireUserAccount` sends everyone who isn't signed in to `<panel>/login`, so your login page must live there. Register it with `StandalonePages`: it renders without the panel around it, and skips the authentication middleware.

The quickest start is Iridium's example login page:

<<< @/sandbox/auth/panel.go#default-login{go}

It signs users in with `ctx.LoginUser`, shows a toast when that fails, and redirects to your panel's home page when it works. Its email field re-renders the form as you type, which [currently wipes the password field](#known-issues), so we'd recommend [your own login page](login_page.md) instead. It isn't much code, and it's what the demo above uses.

## Securing your panel
Put `middleware.RequireUserAccount` in your panel's `AuthMiddleware`:

<<< @/sandbox/auth/panel.go#panel{go}

`RequireUserAccount` runs on every route of the panel, except pages marked `SkipAuth()` (like the login page). For each request it:
* reads the session cookie, and checks it hasn't expired and its user still exists (through your `GetByID`),
* sends anyone else to `<panel>/login` (a redirect, or an `HX-Redirect` for HTMX requests),
* stops browsers caching the page (`Cache-Control: no-store`), so the back button can't show it after signing out.

See [panel middleware](../../panels/index.md#middleware) for the other tiers, and the middleware we recommend around it ([security](../../security.md)).

## The current user
Every Iridium context (pages, forms, tables, actions, ...) has `ctx.User()`, which returns the signed in `user.IUser` and whether there is one. `user.As` gives you back your own type:

<<< @/sandbox/auth/panel.go#current-user{go}

Behind `RequireUserAccount`, the user is loaded once per request. Elsewhere (on a `SkipAuth` page, say) `ctx.User()` reads the session itself, with the same checks.

Use it to decide what users can do. Here, only admins can open the **Team** page (sign in as `viewer@example.com` above to see it greyed out):

<<< @/sandbox/auth/panel.go#can-access{go}

For checks you reuse, see [gates](../permissions/gates.md) and [policies](../permissions/policies.md).

## Signing out
`ctx.LogoutUser()` signs the user out and sends them back to your panel's login page. Put it in your [user menu](../../panels/menu.md):

<<< @/sandbox/auth/panel.go#user-menu{go}

It clears the session cookie in that browser, rotates the CSRF token, and tells the page to forget what the panel saved for the user (each table's search, filters and sorts). That last part only happens for an HTMX request, which menu actions are.

:::warning Signing out doesn't revoke the session
Sessions are only stored in the cookie. A copy of the cookie taken before signing out (from a stolen laptop, a backup, ...) keeps working until it expires.

To limit that:
* keep sessions short with [`SessionMaxAge`](../../getting-started/global_config.md#session-lifetime) (8 hours by default),
* rotate [`AppKey`](../../getting-started/global_config.md#app-key) to sign out every user at once, after a suspected leak.
:::

## Sessions
When a user signs in, Iridium writes the session cookie: signed with `AppKey`, encrypted with `AppEncryptionKey`, holding the user's ID and when the session expires. It lasts [`SessionMaxAge`](../../getting-started/global_config.md#session-lifetime).

The cookie is `HttpOnly`, `SameSite=Strict` and `Secure`, unless [`AppEnv`](../../getting-started/global_config.md#environment) is a development value. Leave `AppEnv` unset in production. For local work, set it to `"development"`: Safari won't keep a `Secure` cookie from `http://localhost`, so you couldn't sign in. See [cookie options](../../getting-started/global_config.md#cookie-options) to change them.

## Known issues
* Iridium's example login page (`example.UserLoginPage()`) re-renders its form half a second after you stop typing your email, and the re-render empties the password field. Users who move on to their password quickly lose what they typed. [Your own login page](login_page.md) doesn't have the problem.
* The example login page's "Reset your password" link always points to `/admin/reset-password`, whatever your panel's path, and Iridium has no such page.
