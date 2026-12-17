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

The plugin serves a sign-in page at each panel's `/login`, throttled with Laravel's rate limiter. The user menu's "Log out" ends the Laravel session through a signed link.

### Options
```go
admin := iridiumlaravel.New(panels.NewAdminApp).SignInWithLaravel[models.User](
	iridiumlaravel.Only(policies.AccessAdmin()),
	iridiumlaravel.VerifiedEmail(),
	iridiumlaravel.SignInLimit(rate.PerMinute(5)),
)
```

| Option | Does |
|---|---|
| `UseAppLogin()` | Sign in on the app's own `login` route instead, then return to the page asked for |
| `Only(ability)` | Admit only the users a Laravel ability allows, such as admins |
| `VerifiedEmail()` | Admit only users who verified their email address |
| `NameAsLogin()` | Name the first panel's sign-in page `login`, so the app's own pages sign in there too |
| `SignInLimit(rate.PerMinute(n))` | How many failed sign-ins an email address may have from one IP address. The default is 5 a minute |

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
me, err := ctx.UserAs[*models.User]()
```

Otherwise the user is a `*iridiumlaravel.User[models.User]`. Laravel's own `auth.User[models.User](ctx.GetRequest().Context())` works in either case.

## Iridium sessions for Laravel users
`Users(users)` keeps Iridium's own sign-in and sessions, in the `Bare` group, and looks users up through a Laravel `auth.Users` provider:

```go
iridiumlaravel.New(panels.NewAdminApp).Users(users)
```

Signing in to the panels doesn't sign in to the app, and the other way round. Laravel's bcrypt hashes verify in Iridium. Rotating `APP_KEY` signs everyone out of the panels. Iridium's session guard rolls a session forward while the user works. Tune it through `admin.Config().Guard.(*sessionguard.Guard)` (`RefreshWindow`, `MaxLifetime`, `NoRefresh`).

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
An open event stream outlives a Laravel logout until it reconnects. See [Known gaps](./known-gaps.md).
:::
