# Authentication & Authorization
By default, Iridium operates without user logins or a permission system: anyone who can reach your panel can use it.

You add both yourself, with a few pieces Iridium gives you.

## Authentication
Iridium signs users in against your own user model, keeps them signed in with a session cookie, and sends anyone who isn't signed in to your panel's login page.

You'll need:
* a user type of your own that implements `user.IUser`, registered with `user.RegisterType`,
* a login page at `<panel>/login`, either Iridium's example page or [your own](logins/login_page.md),
* `middleware.RequireUserAccount` in your panel's `AuthMiddleware`.

Sessions live entirely in a signed, encrypted cookie (with [gorilla/sessions](https://github.com/gorilla/sessions)): there's no session table or cache to run. Anywhere in Iridium, `ctx.User()` gives you back the signed in user.

<IridiumDemo id="p/auth-login/login" :min-height="520" />

*Sign in with **demo@example.com** and the password **password**. It runs in your browser, with accounts kept in memory.*

* [Get Started](logins/user_auth.md)
* [Custom Login Page](logins/login_page.md)

## Authorization
Once users are signed in, you decide what each of them can do. The simplest checks are plain Go functions of the user: a page's [`CanAccess`](../pages/common_methods.md#access), an action's [`Can`](../actions/index.md#authorization), a field's `HiddenFn`, ...

Put those checks in methods on your user type (`u.Can(models.PermRefunds)`, `u.IsAdmin()`), and call them from each page's `CanAccess` and each action's `Can`. One method then answers for every place that asks.

## FAQ
* Can I use my own User model?
  * Yes, and it's required. Iridium works with a `user.IUser` interface, and you define your own user type that implements it. See [Get Started](logins/user_auth.md).
* Can a user be signed out everywhere at once?
  * Not one user on their own: sessions aren't stored on the server. See [signing out](logins/user_auth.md#signing-out).
