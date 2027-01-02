# Signing in
There are two ways to sign users in to the panels with Laravel's users. Most apps want the first.

## Laravel's session
`SignInWithLaravel` shares Laravel's sign-in. Whoever `auth.Session[U]` (in the web middleware) signed in is the panels' user, and Iridium keeps no session of its own:

```go
var admin = iridiumlaravel.New(panels.NewAdminApp).SignInWithLaravel[models.User]()

// in Options().Middleware
m.Web.Append(auth.Session[models.User]{})
```

A Laravel logout, a changed password, or a user your `Users` provider no longer finds takes effect on the next request.

The plugin serves a sign-in page at each panel's `/login`, throttled with Laravel's rate limiter and in the request's [language](./how-it-works.md#language). The user menu's "Log out" ends the Laravel session through a signed link.

The page also shows the message another page of your app left for it with `r.Session().Flash("status", "...")`, such as that the password was reset.

### Options
```go
admin := iridiumlaravel.New(panels.NewAdminApp).SignInWithLaravel[models.User](
	iridiumlaravel.Only(policies.AccessAdmin()),
	iridiumlaravel.VerifiedEmail(),
	iridiumlaravel.SignInLimit(rate.PerHour(20)),
)
```

| Option | Does |
|---|---|
| `UseAppLogin()` | Sign in on the app's own `login` route instead, then return to the page asked for |
| `Only(ability)` | Admit only the users a Laravel ability allows, such as admins |
| `VerifiedEmail()` | Admit only users who verified their email address |
| `NameAsLogin()` | Name the first panel's sign-in page `login`, so the app's own pages sign in there too |
| `SignInLimit(rate.PerHour(n))` | Limit the failed sign-ins an email address may have from one IP address (or one IPv6 /64 network). This adds to Laravel's own limit of 5 a minute, which always applies and counts the app's logins too |

With `UseAppLogin()`, limiting sign-ins and asking for a two-factor code are your login handler's job. Laravel's `auth.Attempt` does both.

### Two-factor authentication
Users who turned on Laravel's [two-factor authentication](https://laravel.com/go/docs/two-factor-authentication) enter their password on the panel's sign-in page, and their code on your app's own page for it: the route named `two-factor.challenge`, which Laravel requires once your user model supports two-factor. There's nothing to add for the panels. When that page's handler ends with `auth.RedirectIntendedRoute`, as in Laravel's docs, it sends the user back to the panel page they asked for.

They have ten minutes to enter the code. After that, the page in Laravel's docs sends them to the route named `login`. If your app has no login page of its own, add `NameAsLogin()`, so that's the panel's sign-in page.

### Remember me
The sign-in page's "Remember me" is Laravel's. Its cookie signs the user back in, to the app and the panels alike, for 400 days. To shorten that:

```go
m.Web.Append(auth.Session[models.User]{RememberFor: 30 * 24 * time.Hour})
```

### Sign-in events
The sign-in page dispatches the events Laravel's own sign-in does, so an app that listens for `auth.LoginFailed[models.User]` or `auth.LoginThrottled` hears about the panels too. `LoginFailed` names the user only when the password was right and the panels turned them away. For a wrong password its `User` is nil, even if the account exists.

### Request guards
Laravel's request guards sign users in to the panels too. An app behind a single sign-on proxy can take the proxy's user, and fall back to the session and the sign-in page for everyone else:

```go
m.Web.Append(auth.Session[models.User]{}, auth.Via(proxy.User).OrSession().Optional())
```

`Only` and `VerifiedEmail` apply to these users as well. "Log out" can end only a Laravel session, so point such an app's user menu at the proxy's sign-out page instead.

:::danger Check where the request came from
`proxy.User` is your function. It must make sure the proxy sent the request. Otherwise anyone who sets the proxy's header signs in as whoever they like.
:::

### The user in callbacks
If `*models.User` implements Iridium's `user.IUser`, callbacks get your model itself. `IUser` needs only `GetID() string`:

```go
// models/user_iridium.go
func (u *User) GetID() string { return user.FormatID(u.ID) }
```

```go
me, ok := ctx.UserAs[*models.User]()
```

Otherwise the user is a `*iridiumlaravel.User[models.User]`. Laravel's own `auth.User[models.User](ctx.GetRequest().Context())` works in either case.

## Iridium sessions for Laravel users
`Users(users)` keeps Iridium's own sign-in and sessions, in the `Bare` group, and looks users up through a Laravel `auth.Users` provider:

```go
iridiumlaravel.New(panels.NewAdminApp).Users(users)
```

Signing in to the panels doesn't sign in to the app, and the other way round. Laravel's bcrypt hashes verify in Iridium. Rotating `APP_KEY` signs everyone out of the panels. Iridium's session guard rolls a session forward while the user works. Tune it through `admin.Config().Guard.(*sessionguard.Guard)` (`RefreshWindow`, `MaxLifetime`, `NoRefresh`).

Iridium's sign-in asks for a password only, so `Users` refuses anyone who turned on Laravel's two-factor authentication. Their password fails like a wrong one, and your log says why. Turning it on also ends the sessions they have open in the panels. If your users can turn it on, use `SignInWithLaravel`.

## Asking for the password again
`ConfirmPassword[T]()` is a field for an action's modal form. It accepts only the signed-in user's own password, checked with Laravel's `hash.Check` and throttled in Laravel's cache. Use it before something destructive:

```go
page.NewHeaderRecordAction[models.Post]("Delete", d).
	Authorize(iridiumlaravel.Record(policies.DeletePost)).
	Destructive().
	ModalTitle("Delete this post?").
	ModalDescription("Type your password to delete it.").
	ModalForm(Form(d).
		Schema(iridiumlaravel.ConfirmPassword[models.Post]()).
		Action(func(ctx *ctxform.FormSubmit[models.Post]) error {
			post, err := ctx.FormModel()
			if err != nil {
				return err
			}
			if err := ctx.Driver.Delete(ctx.GetRequest().Context(), post); err != nil {
				return err
			}
			ctx.HardRedirect("/post")
			return nil
		}))
```

:::warning
A page left open can go on getting live updates after its user logged out of the app. See [Known gaps](./known-gaps.md#event-streams-after-a-logout).
:::
