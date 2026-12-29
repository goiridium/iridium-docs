package auth

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
)

// #region login-page
func LoginPage() page.IPage {
	// Served at <panel>/login. SkipAuth lets signed out users reach it.
	return StandaloneFormPage("login", loginForm()).
		SkipAuth().
		ViewFn(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return loginLayout(f.Component()), nil
		})
}

// #endregion login-page

// #region login-form
// loginRefused is the event the page gets when a sign-in is refused.
const loginRefused = "login-refused"

func loginForm() *AccountForm {
	return Form().
		Schema(
			// Autocomplete tells a password manager what each box is for.
			FormInput("Email").Email().Required().Autocomplete("username"),
			FormInput("Password").Password().Required().Autocomplete("current-password").
				Attributes(templ.Attributes{"x-on:" + loginRefused + ".window": "clear"}),
		).
		SubmitLabel("Sign in").
		DisableSuccessNotification().
		RerenderAfterSubmit(). // a refused sign-in keeps the email they typed
		Action(func(ctx *ctxform.FormSubmit[Account]) error {
			login, err := ctx.FormModel()
			if err != nil {
				return err
			}
			_, err = ctx.LoginUser(login.Email, login.Password)
			switch {
			case errors.Is(err, ctxbase.ErrInvalidCredentials):
				notification.New("Wrong email or password").Danger().Send(ctx)
				ctx.Trigger(loginRefused, nil)
				return nil
			case errors.Is(err, ctxbase.ErrTooManyAttempts):
				notification.New("Too many attempts").
					Description("Wait a few minutes, then try again.").
					Danger().
					Send(ctx)
				ctx.Trigger(loginRefused, nil)
				return nil
			case err != nil:
				return err
			}
			// Back to the page they asked for before signing in, if any...
			if page, ok := ctx.ReturnPage(); ok {
				ctx.HardRedirectRaw(page)
				return nil
			}
			ctx.HardRedirect("/") // ...or else the panel's home page
			return nil
		})
}

// #endregion login-form
