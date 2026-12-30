# Translations
Iridium translates the text its own components show (buttons, validation messages, table controls, error pages, notifications, ...) into the reader's language.

It ships with English (`en`), French (`fr`), Spanish (`es`), German (`de`), Brazilian Portuguese (`pt`), Japanese (`ja`), Korean (`ko`), Chinese (`zh`) and Arabic (`ar`). Regional tags fall back to their language (`fr-CA` uses `fr`), and Arabic pages are laid out right-to-left. The Chinese is simplified.

A reader whose language is `pt-PT` gets the Brazilian Portuguese, too. For European Portuguese, [add your own](#adding-or-changing-text) `pt-PT` catalogue. An upload field then has its own texts in European Portuguese as well.

:::info Do I have to use your translation hooks?
No. Your own labels, titles and notifications are just strings, so translate them however you like. If you want to, you can also [add your keys](#adding-or-changing-text) to Iridium's catalogue and use the same function we do.
:::

## Setting your language
`AppLocale` in your [config](../getting-started/global_config.md#app-locale) sets the language for the whole app. It defaults to `en`.

<<< @/sandbox/customization/translations.go#app-locale{go}

## Per-reader language
To let each reader pick their own language, add the `Lang` middleware to your panel. For every request it picks the locale from, in order:

1. The signed in user's `GetLocale()`, if your user model has one (see [below](#from-the-user-s-account)).
2. The `iridium-locale` cookie (`i18n.LocaleCookieName`).
3. Your `AppLocale`.

A locale Iridium doesn't have is ignored, so the next one applies. Setting the cookie is up to you; here, header actions do it:

<<< @/sandbox/customization/translations.go#lang{go}

<IridiumDemo id="p/translations-panel/books/create" :min-height="520" />

Iridium's text follows the language you pick (the select's placeholder, the submit button, the date picker, ...), while the labels you wrote stay as they are. Counts, such as a table's total or its page numbers, are written the way the language writes numbers: 12,340 records are *12.340* in German. [Dates](#dates) follow the language too: in German, 10 Feb 2024 is *10. Feb. 2024*.

:::warning Put `Lang` before `Spa`
`middleware.Spa` renders the page around your content (the `<html lang dir>`, navigation, and the strings Iridium's scripts use) itself. Middleware listed after it only affects the content, so list `Lang` before `Spa` in your `PanelMiddleware`.
:::

:::info Reloading after the switch
`ctx.HardReload()` reloads the whole page the reader is on (from an action, the page it was clicked on), so the navigation and the strings Iridium's scripts use come back in the new language too.
:::

### From the user's account
Give your user model a `GetLocale() string` method (the optional `user.LocaleProvider` interface) and `Lang` uses the signed in user's language. Notifications you send to a user are rendered in their language too.

<<< @/sandbox/customization/translations.go#user-locale{go}

`Lang` only sees the user once they're authenticated, so it has to run after your auth middleware:

<<< @/sandbox/customization/translations.go#lang-auth{go}

:::warning
With `Spa` in your `PanelMiddleware`, a `Lang` placed after authentication translates the page's content but not the page around it ([see above](#per-reader-language)). So put `Lang` before `Spa` as well, and keep the account's language in the `iridium-locale` cookie too (set it when the user signs in or changes their preference).
:::

## Translating in code
`i18n.T` looks up a key. Pass the request's context first (any Iridium callback context, a `context.Context` or an `*http.Request`) so it uses that request's locale:

<<< @/sandbox/customization/translations.go#t{go}

Extra arguments fill in the message: `%d`/`%s` style messages go through `fmt.Sprintf`, and messages with `{0}`, `{1}`, ... placeholders have them replaced in order.

<<< @/sandbox/customization/translations.go#t-format{go}

A key missing from the reader's locale falls back to the translator's fallback locale (English, unless you [install your own catalogue](#adding-or-changing-text) with another); if that doesn't have it either, `T` returns the key itself. Without a context (`i18n.T("key")`), `T` uses the app's default language, `AppLocale`.

## Adding or changing text
Iridium's messages live in `github.com/goiridium/iridium/i18n/translations`, one map per language (`translations.En`, `translations.Fr`, ...). To add your own keys, change ours, or add a language, build a catalogue from them and install it with `i18n.SetTranslator` during start up:

<<< @/sandbox/customization/translations.go#catalog{go}

* Your catalogue **replaces** Iridium's: its locales are the only ones that exist. Start from our maps, as above, so Iridium's own text stays translated.
* Copy a map before changing it (`maps.Clone`): ours are shared.
* `NewTranslator(locale, fallback, catalog)`: `locale` is the default language, and `fallback` the one a missing key falls back to. When your app initializes, Iridium keeps your catalogue and its fallback, and sets the default language to `AppLocale`.

Iridium's keys are grouped by prefix: `validation.*` (rule messages), `errors.*` (error pages & responses), `fields.*`, `format.*` (how a [date](#dates) is written), and `ui.*` (everything else on screen, down to the units of a file's size in `ui.size.*` and the words for a bool in `ui.display.true` and `ui.display.false`). `ui.*` keys are also sent to the browser for Iridium's scripts, so a change to one shows up there too.

To add a new language, add a map under its code (e.g. `"it"`). Translate every key: one you skip shows in your fallback language instead, or as the bare key when that doesn't have it either.

### Dates
`Date()` and `DateTime()`, on a [text column](../tables/columns/text.md#formatting-values) or a [display text field](../forms/components/display/text.md#dates), write a date as your catalogue says for the reader's language:

* `format.date` and `format.date_time` are Go [time layouts](https://pkg.go.dev/time#Layout), such as `2 Jan 2006` and `2 Jan 2006, 15:04`. `January` in one becomes the month's name, and `Jan` its short name.
* `format.months` and `format.months_short` are those names, all twelve in one text: `janvier|février|mars|...`.

Here a date in French reads *10 février 2024*, where it was *10 févr. 2024*:

```go
fr := maps.Clone(translations.Fr)
fr["format.date"] = "2 January 2006"
```

Only months are translated: a weekday in a layout (`Monday`) stays English. A layout you pass in your code, as in `Date("Jan 2, 2006")`, doesn't use these keys.

### Regional languages
A regional entry only needs the words that differ from its language's:

<<< @/sandbox/customization/translations.go#regional{go}

A reader in Canadian French gets *Soumettre* on a submit button, and French for everything else: a key the regional entry doesn't have comes from its language, then from the fallback.

Write the code however you like: `fr-CA`, `fr_CA` and `fr-ca` are the same language.

## Translating your own text
Turn on `TranslateText` in your [config](../getting-started/global_config.md#translate-text) (it's off by default) and Iridium translates your own static text too: labels, titles, descriptions, tooltips, tab names and the labels of static option lists. It looks each string up in the reader's locale, then in the fallback locale, using the text as written as the key. A string with no entry shows as written, so your default language needs no entries at all:

```go
fr := maps.Clone(translations.Fr)
fr["Save changes"] = "Enregistrer les modifications"
fr["Customer"] = "Client"

i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
	"en": translations.En,
	"fr": fr,
}))
```

You can also write your own keys as the text (`Label("orders.customer")`) and give each locale an entry for them, the fallback locale included.

The setting only covers static strings. Text a callback returns (`LabelFn`, `TitleFn`, ...) or that you build at run time is up to you: pass it through `i18n.Text(ctx, s)`, which does the same lookup and works whether `TranslateText` is on or off.
