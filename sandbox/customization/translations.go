package customization

import (
	"maps"
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/i18n/translations"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Examples for v1/docs/customization/translations.md. The translator is
// global, so the served example only changes the locale of its own requests
// (the Lang middleware); SetTranslator and AppLocale are compiled only.

func init() {
	examples.Panel("translations-panel", "books/create", func(mux *http.ServeMux, path string) *panel.Panel {
		return languagePanel(mux).ID("translations-panel").Path(path)
	})
}

// #region lang
func languagePanel(mux *http.ServeMux) *panel.Panel {
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(bookResource()).
		HeaderActions(
			languageAction("English", "en"),
			languageAction("Français", "fr"),
			languageAction("日本語", "ja"),
			languageAction("العربية", "ar"),
		).
		PanelMiddleware(
			middleware.Lang, // reads the iridium-locale cookie; before Spa
			middleware.Spa,
		)
}

// languageAction stores the reader's choice in the cookie Lang reads.
func languageAction(label, locale string) *actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any] {
	return panel.NewHeaderAction(label).
		Callback(func(ctx *ctxaction.Action) error {
			http.SetCookie(ctx.GetWriter(), &http.Cookie{
				Name:     i18n.LocaleCookieName,
				Value:    locale,
				Path:     "/",
				SameSite: http.SameSiteLaxMode,
			})
			// Reload the whole page the reader is on, in the new language.
			ctx.HardReload()
			return nil
		})
}

// #endregion lang

func appLocale() {
	// #region app-locale
	cfg := config.New()
	cfg.AppLocale = "fr" // the default for requests with no preference
	// #endregion app-locale
}

// #region user-locale
// Account is your user model. Implementing GetLocale (user.LocaleProvider)
// lets Lang use the signed-in user's language.
type Account struct {
	ID       uint
	Email    string
	Language string
}

func (a Account) GetLocale() string { return a.Language }

// #endregion user-locale

func userLocalePanel(mux *http.ServeMux) *panel.Panel {
	// #region lang-auth
	return panel.New(mux).
		ID("admin").
		Path("admin").
		PanelMiddleware(
			middleware.Lang, // finds the signed-in user itself; before Spa
			middleware.Spa,
		).
		AuthMiddleware(middleware.RequireUserAccount)
	// #endregion lang-auth
}

func translateInCode() {
	_ = FormInput("Title").
		// #region t
		DescriptionFn(func(ctx *ctxform.Field[Book]) (string, error) {
			return i18n.T(ctx, "books.title_hint"), nil // the request's locale
		})
	// #endregion t
	_ = func(ctx *ctxaction.Action) error {
		// #region t-format
		// books.imported is "%d books imported"
		notification.New(i18n.T(ctx, "books.imported", 12)).Success().Send(ctx)
		// #endregion t-format
		return nil
	}
}

func customCatalog() {
	// #region catalog
	// Start from Iridium's own messages; copy a map before changing it.
	en := maps.Clone(translations.En)
	en["books.title_hint"] = "As printed on the cover"
	en["books.imported"] = "%d books imported"
	en["validation.required"] = "Please fill this in" // override one of ours

	fr := maps.Clone(translations.Fr)
	fr["books.title_hint"] = "Tel qu'imprimé sur la couverture"
	fr["books.imported"] = "%d livres importés"

	i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
		"en": en,
		"fr": fr,
		// Only the locales listed here exist: leave one out and
		// requests for it fall back to AppLocale.
	}))
	// #endregion catalog
}

func regionalCatalog() {
	// #region regional
	i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
		"en": translations.En,
		"fr": translations.Fr,
		// Only what Canadian French says differently.
		"fr-CA": {"ui.actions.submit": "Soumettre"},
	}))
	// #endregion regional
}

var (
	_ = appLocale
	_ = userLocalePanel
	_ = translateInCode
	_ = customCatalog
)
