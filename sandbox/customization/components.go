package customization

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/wrapper"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/customization/using_our_components.md.

func init() {
	examples.Add("components-custom-page", newsletterPage())
}

// #region page
func newsletterPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Newsletter", "components-custom-page").
		Title("Newsletter").
		Content(newsletter()).
		// The form in newsletter() posts here.
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("POST /subscribe", func(w http.ResponseWriter, r *http.Request) {
				topic := r.FormValue("topic")
				if r.FormValue("weekly") == "true" {
					topic += ", weekly"
				}
				subscribed(r.FormValue("email"), topic).Render(r.Context(), w)
			})
		})
}

// #endregion page

// #region fields
func emailInput() templ.Component {
	input := fields.NewInputConcrete("email").
		Email().
		Label("Email").
		Description("We'll never share it.").
		Placeholder("ada@example.com").
		PrefixIcon(icons.Mail).
		Required()
	return input.Component()
}

func topicSelect() templ.Component {
	topics := []collections.Pair[string, string]{
		{Key: "releases", Value: "Releases"},
		{Key: "tutorials", Value: "Tutorials"},
		{Key: "everything", Value: "Everything"},
	}
	sel := fields.NewSelectConcrete("topic").
		Label("Topic").
		Options(topics).
		DefaultValue("releases")
	return sel.Component()
}

func weeklySwitch() templ.Component {
	weekly := fields.NewSwitchConcrete("weekly").
		Label("Weekly digest")
	return weekly.Component()
}

func subscribeButton() templ.Component {
	return blocks.NewButton("Subscribe").
		SetIcon(icons.Send).
		SetStyle(config.ButtonStylePrimary).
		Attributes(map[string]any{"type": "submit"}).
		Component()
}

// #endregion fields
