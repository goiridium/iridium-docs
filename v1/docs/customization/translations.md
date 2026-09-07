# Translations
Iridium has its own internal translation hooks. This allows us to translate some text a part of our components
automatically for you based on your chosen language.

:::info Do I have to use your translation hooks
Not at all! There is nothing stopping you from defining your own translation hooks for your labels, notifications, etc.

If you want to expand our translation files to include what text your application uses, you are more than welcome to.
:::

<<<<<<< Updated upstream
## Setting your language
You can set the language Iridium will use by using the configuration options, or directly calling our global translator.
=======
```go
config := iridiumConfig.DefaultConfig()
config.AppLocale = "fr"

app := iridium.NewIridiumApp(config)
```

`AppLocale` updates the global translator, so it applies across the application rather than to one panel.

## SetLocale
You can change the active locale directly with `SetLocale`.

```go
import "github.com/goiridium/iridium/i18n"

i18n.SetLocale("fr")
```

The translator is currently process-wide. Changing it while requests are being served changes the locale for every request, not only the current user. Prefer `AppLocale` for applications using one language.

## T
Use `T` to resolve a translation key. Arguments are passed to `fmt.Sprintf` when the translated message contains formatting verbs.

```go
message := i18n.T("validation.required")
description := i18n.T("errors.page.default_desc", 500)
```

If the key does not exist in the active locale, Iridium checks the fallback locale. If neither locale contains it, `T` returns the key itself.

## NewTranslator
Create your own catalogue when you want to add application-specific text or languages.

```go
catalog := i18n.Catalog{
    "en": {
        "appointments.saved": "Appointment saved",
    },
    "fr": {
        "appointments.saved": "Rendez-vous enregistre",
    },
}

translator := i18n.NewTranslator("fr", "en", catalog)
```

Your catalogue replaces the built-in catalogue; it is not merged automatically. Include any Iridium keys you still expect the framework to translate.

## SetTranslator
Register a custom translator globally with `SetTranslator`.

```go
i18n.SetTranslator(translator)
```

Do this during application setup, before requests begin. A nil translator is allowed by `T`, but every lookup will simply return its key.
>>>>>>> Stashed changes
