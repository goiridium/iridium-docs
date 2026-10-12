package auth

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
)

// #region login-page
func LoginPage() page.IPage {
	// Served at <panel>/login. SkipAuth lets signed out users reach it,
	// SkipPanel leaves out the sidebar and top bar.
	return FormPage("login", loginForm()).
		SkipAuth().
		SkipPanel().
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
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
		Action(func(ctx *ctxForm.FormSubmit[Account]) error {
			login, err := ctx.FormModel()
			if err != nil {
				return err
			}
			_, err = ctx.LoginUser(login.Email, login.Password)
			switch {
			case errors.Is(err, ircontext.ErrInvalidCredentials):
				notification.New("Wrong email or password").Danger().Send(ctx)
				return nil
			case errors.Is(err, ircontext.ErrTooManyAttempts):
				notification.New("Too many attempts").
					Description("Wait a few minutes, then try again.").
					Danger().
					Send(ctx)
				return nil
			case err != nil:
				return err
			}
			ctx.HardRedirect("/") // the panel's home page
			return nil
		})
}

// #endregion login-form
