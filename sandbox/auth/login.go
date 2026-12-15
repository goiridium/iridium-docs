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
func loginForm() *AccountForm {
	return Form().
		Schema(
			FormInput("Email").Email().Required(),
			FormInput("Password").Password().Required(),
		).
		SubmitLabel("Sign in").
		DisableSuccessNotification().
		Action(func(ctx *ctxform.FormSubmit[Account]) error {
			login, err := ctx.FormModel()
			if err != nil {
				return err
			}
			_, err = ctx.LoginUser(login.Email, login.Password)
			switch {
			case errors.Is(err, ctxbase.ErrInvalidCredentials):
				notification.New("Wrong email or password").Danger().Send(ctx)
				return nil
			case errors.Is(err, ctxbase.ErrTooManyAttempts):
				notification.New("Too many attempts").
					Description("Wait a few minutes, then try again.").
					Danger().
					Send(ctx)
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
