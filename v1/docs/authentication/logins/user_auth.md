# Getting started with User Authentication
To get started with user authentication, you'll need a user model, a provider that finds your users, a guard that signs them in, a login page for your panel, and the authentication middleware on your panel.

Here's where we're headed:

<IridiumDemo id="p/auth-login/login" :min-height="520" />

*Sign in with **demo@example.com** / **password** (an admin), or **viewer@example.com** / **password**. The accounts live in memory, in your browser.*

## How it fits together
* Your app's **guard** (`cfg.Guard`) says who each request's user is. Iridium's own sign-in, with a password and a session cookie, is `sessionguard.New(users)` (from `github.com/goiridium/iridium/core/auth/sessionguard`).
* `users` is your **provider** (`user.Provider`): it finds a user by the ID the session keeps, and by what they sign in with.
* Your **user model** implements `user.IUser`: Iridium only needs its ID, and its password hash to sign it in with a password.

All three are yours to write in a few lines. Each app has its own guard, so two apps in one program can sign users in differently.

## Creating a user model
Internally, Iridium's authentication works with a `user.IUser` interface (from `github.com/goiridium/iridium/core/auth/user`). Create, or update, your own `User` model so that it implements it:

```go
type IUser interface {
    GetID() string
}
```

`GetID` is the user's ID, as text: it's what the session cookie stores, so it must be unique, and `""` only for a user that isn't saved yet. For an integer key, `user.FormatID(u.ID)` gives its digits (`""` for `0`); a UUID or an identity provider's subject is returned as it is.

To sign in with a password on Iridium's login page, a user also implements `user.WithPassword`: `GetPasswordHash() string`, their stored bcrypt hash. A user without one can't sign in with a password.

<<< @/sandbox/auth/user.go#user{go}

## Finding your users
Iridium finds your users through a `user.Provider`:

```go
type Provider interface {
    FindByID(ctx context.Context, id string) (IUser, error)
    FindByIdentifier(ctx context.Context, identifier string) (IUser, error)
}
```

* `FindByID` loads a user by the ID their session keeps. Iridium calls it on every request, to check the session's user still exists.
* `FindByIdentifier` finds the account a sign-in names: usually an email address or a username.

Each runs in `ctx`, the request's context, and returns `nil, nil` when there is no such user. An error means the lookup itself failed: one from `FindByID` answers the request with a `500`, and one from `FindByIdentifier` is logged and the sign-in refused, as for an unknown identifier.

<<< @/sandbox/auth/user.go#provider{go}

Our example keeps its accounts in a slice. With a database, the two lookups are queries. With GORM, for example:

```go
type Users struct{ DB *gorm.DB }

func (u Users) FindByID(ctx context.Context, id string) (user.IUser, error) {
    var found User
    err := u.DB.WithContext(ctx).First(&found, "id = ?", id).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &found, nil
}

func (u Users) FindByIdentifier(ctx context.Context, identifier string) (user.IUser, error) {
    var found User
    err := u.DB.WithContext(ctx).Where("email = ?", identifier).First(&found).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &found, nil
}
```

Map "not found" to `nil, nil`, as above: it's an unknown user, not a failure.

### Setting the guard
Give your config the guard when your app starts, before `iridium.NewApp(cfg)`:

<<< @/sandbox/auth/user.go#register{go}

Your provider decides the type Iridium hands back. Ours returns `*User`, so we read the user back with `ctx.UserAs[*User]()`. `UserAs` is a type assertion: if `FindByID` returned a `User` value instead, `ctx.UserAs[*User]()` would report no user.

:::info Signing in somewhere else
When your users sign in outside Iridium (another framework's session, a single sign-on proxy that sets a header), write a guard of your own: a `guard.Guard` (from `github.com/goiridium/iridium/core/auth/guard`) has three methods, `User(r)` (who the request's user is, or `nil`), `LoginURL(r, panelPath, returnTo)` (where to send a guest) and `Logout(w, r, panelPath)` (sign out, and say where to go). Everything else on this page then asks your guard. `LoginUser` needs a guard that takes passwords, as `sessionguard` does.
:::

### Passwords
Store a bcrypt hash, never the password. `HashPassword` (from `github.com/goiridium/iridium/core/context/ctxbase`) makes one, at cost 12:

<<< @/sandbox/auth/user.go#hash{go}

Hashes made at another cost still verify. To move older hashes to cost 12 as users sign in, give your provider an `UpdatePasswordHash(ctx, u, hash) error` method (`user.PasswordHashUpdater`): after a successful sign-in with a hash of another cost, Iridium hashes the password again and passes you the new hash to save. A failure is logged, and the sign-in still succeeds.

## A login page
`RequireUserAccount` sends everyone who isn't signed in to `<panel>/login`, so your login page must live there. Register it with `StandalonePages`, so it renders without the panel around it, and mark it `SkipAuth()`, so it skips your authentication middleware (Iridium's example page already does).

The quickest start is Iridium's example login page:

<<< @/sandbox/auth/panel.go#default-login{go}

It signs users in with `ctx.LoginUser`, then sends them to the page they asked for, or your panel's home page. When a sign-in fails, it shows a toast, keeps the email and empties the password. Password managers can fill it in, and its text follows the user's [language](../../customization/translations.md). It has no link to reset a password, and its look is Iridium's: for your own branding (and links), build [your own login page](login_page.md). It isn't much code, and it's what the demo above uses.

## Securing your panel
Put `middleware.RequireUserAccount` in your panel's `AuthMiddleware`:

<<< @/sandbox/auth/panel.go#panel{go}

`RequireUserAccount` runs on every route of the panel, except pages marked `SkipAuth()` (like the login page). For each request it:
* asks your guard who the user is: with `sessionguard`, it reads the session cookie, and checks it hasn't expired and its user still exists (through your provider's `FindByID`),
* sends anyone else to `<panel>/login`, asking it to come back to the page they wanted once they sign in (a redirect, or an `HX-Redirect` for htmx requests), unless [something they typed isn't saved](#when-a-session-ends),
* answers a request that isn't for a page, such as a file upload or your own script's `fetch`, with a 401 and "Your session ended. Log in again to carry on." (`errors.session_ended`), which an upload field shows beside the file,
* keeps an active user's session going (see [Sessions](#sessions)),
* stops browsers caching the page (`Cache-Control: no-store`), so the back button can't show it after signing out.

See [panel middleware](../../panels/index.md#middleware) for the other tiers, and the middleware we recommend around it ([security](../../security.md)).

## The current user
Every Iridium context (pages, forms, tables, actions, ...) has `ctx.User()`, which returns the signed in `user.IUser` and whether there is one. `ctx.UserAs` gives you back your own type:

<<< @/sandbox/auth/panel.go#current-user{go}

Behind `RequireUserAccount`, the user is loaded once per request. Elsewhere (on a `SkipAuth` page, say) `ctx.User()` asks your guard itself. A templ component, which only has the request's context, gets the user with `guard.FromContext(ctx)`.

Use it to decide what users can do. Here, only admins can open the **Team** page (sign in as `viewer@example.com` above and it's gone from the sidebar). A page's `Authorize` check returns an `auth.Response` (from `github.com/goiridium/iridium/bootstrap/auth`) and an error: see [Access](../../pages/common_methods.md#access).

<<< @/sandbox/auth/panel.go#authorize-page{go}

For checks you reuse, put them in methods on your user type: see [Authorization](../index.md#authorization).

## Signing out
`ctx.LogoutUser()` signs the user out through your guard and sends them where it says: with `sessionguard`, your panel's login page. Put it in your [user menu](../../panels/menu.md):

<<< @/sandbox/auth/panel.go#user-menu{go}

It clears the session cookie in that browser, replaces the CSRF token, and tells the page to forget what the panel saved for the user (each table's search, filters and sorts). That last part only happens for an htmx request, which menu actions are. If you sign out with a plain form post or link instead, the saved table states stay in the browser for the next person, unless your signed-out page removes the keys that start with `iridium:<cookie prefix>table-state:` (`iridium:ir-table-state:` unless you set a [prefix](../../getting-started/global_config.md#cookie-prefix)) from `localStorage` itself.

The browser's other tabs are signed out with it: they stop receiving the user's notifications and live updates, and [go to the login page](#when-a-session-ends) when they next ask your server for something.

:::warning Signing out doesn't revoke the session
Sessions are only stored in the cookie. A copy of the cookie taken before signing out (from a stolen laptop, a backup, ...) keeps working until it expires.

To limit that:
* keep sessions short with [`SessionMaxAge`](../../getting-started/global_config.md#session-lifetime) (8 hours by default), and the [refresh](#keeping-active-users-signed-in) window and lifetime cap to match,
* rotate [`AppKey`](../../getting-started/global_config.md#app-key) to sign out every user at once, after a suspected leak.
:::

## Sessions
When a user signs in, Iridium writes the session cookie: signed with `AppKey`, encrypted with `AppEncryptionKey`, holding the user's ID and when the session expires. It lasts [`SessionMaxAge`](../../getting-started/global_config.md#session-lifetime).

The cookie is `HttpOnly` and `SameSite=Strict`, and `Secure` unless [`AppEnv`](../../getting-started/global_config.md#environment) is a development value. Leave `AppEnv` unset in production. For local work, set it to `config.EnvDevelopment`: Safari won't keep a `Secure` cookie from `http://localhost`, so you couldn't sign in. See [cookie options](../../getting-started/global_config.md#cookie-options) to change them.

The cookies are named `ir-session` (the session), `ir-csrf` (the CSRF token) and `ir-anon-id` (a visitor who isn't signed in). Browsers keep cookies per host name, not per port, so two Iridium apps on one host (`127.0.0.1:3000` and `127.0.0.1:4000`) overwrite each other's, and signing in to one signs you out of the other. Give each app its own [`CookiePrefix`](../../getting-started/global_config.md#cookie-prefix).

### Keeping active users signed in
`sessionguard` keeps a working user signed in: each request they make through `RequireUserAccount` renews the session for another `SessionMaxAge` once half of it has passed. So someone who leaves is signed out within `SessionMaxAge`, and someone at work isn't, up to a cap of 24 hours after signing in. Only a session the guard accepted is renewed; an expired one is never revived.

A request that a page makes by itself doesn't count: a [polled table](../../tables/index.md#polling) or a [live](../../tables/live.md) one that's left open overnight is at the login page in the morning. So is a screen nobody touches, such as a wall display. Give that a longer `SessionMaxAge`, and a longer `MaxLifetime` (below).

Renewing is a trade-off: a copied cookie that keeps being used keeps working. That's what the cap is for: renewal stops there, and the session then expires as usual. Change either on the guard:

```go
cfg.SessionMaxAge = 2 * time.Hour // how long a session lasts without activity

cfg.Guard = sessionguard.New(Users{}).
	RefreshWindow(time.Hour). // a renewed session lasts an hour without activity
	MaxLifetime(8 * time.Hour) // and 8 hours at most from signing in
```

| Method | Default | Meaning |
| --- | --- | --- |
| `RefreshWindow(d)` | `SessionMaxAge` | How long a renewed session lasts without activity |
| `MaxLifetime(d)` | 24 hours | The longest a session lasts from sign-in. `sessionguard.NoLifetimeLimit` removes the cap; only do that where a stolen cookie is an acceptable risk |
| `NoRefresh()` | | Sessions keep the lifetime they were issued with: a user is signed out `SessionMaxAge` after signing in, however active |

Requests that don't pass through `RequireUserAccount`, like an open [SSE](../../forms/sse.md) stream or a `SkipAuth` page, don't renew the session. A guard of your own renews sessions by implementing `guard.Refresher`, which isn't called for the requests a page makes by itself either. Those carry the header `X-Iridium-Background: true`: send it too from a script of yours that polls.

### When a session ends
A page that's still open when its user is no longer signed in, because their session ended or they signed out in another tab, goes to the login page when it next asks your server for something.

If something typed on it isn't saved, it stays open instead, unless they follow a link. It says "You are no longer logged in", with a link that opens the login page in a new tab. Once they've logged in there, they come back and save.

That works because the same user, signing in again on that browser, carries on where they were: the forms they left open in other tabs still save, too. It takes the [CSRF middleware](../../security.md#csrf), which panels made by `iridium init` have: without it, the page goes to the login page. If someone else signs in first, the last user's open pages are refused, and what was typed on them is lost.

A middleware of your own that sends htmx requests to a login page gets the same by setting the header `X-Iridium-Sign-In: true` (`routes.SignInHeader`, from `github.com/goiridium/iridium/network/routes`) beside `HX-Redirect`.
