# Customizing your Login Page
Your login page can be overridden by providing an alternative base page to your panel.

```go
// where yourLoginPage implements pages.BasePage
NewPanel(mux).
    LoginPage(yourLoginPage)
```