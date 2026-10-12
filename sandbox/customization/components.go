package customization

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/customization/using_our_components.md.

func init() {
	examples.Add("components-custom-page", newsletterPage())
}

// #region page
func newsletterPage() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Newsletter", "components-custom-page").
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
	input := components.NewInputConcrete("email").
		Email().
		Label("Email").
		Description("We'll never share it.").
		Placeholder("ada@example.com").
		PrefixIcon(icons.Mail).
		Required()
	input.DataPathStr = "email" // the name it posts under (see below)
	return input.Component()
}

func topicSelect() templ.Component {
	topics := collections.NewOrderedMapFromVPairs(
		collections.Pair[string, string]{Key: "releases", Value: "Releases"},
		collections.Pair[string, string]{Key: "tutorials", Value: "Tutorials"},
		collections.Pair[string, string]{Key: "everything", Value: "Everything"},
	)
	sel := components.NewSelectConcrete("topic").
		Label("Topic").
		Options(topics).
		DefaultValue("releases")
	sel.DataPathStr = "topic"
	return sel.Component()
}

func weeklySwitch() templ.Component {
	weekly := components.NewSwitchConcrete("weekly").
		Label("Weekly digest")
	weekly.DataPathStr = "weekly"
	return weekly.Component()
}

func subscribeButton() templ.Component {
	return blocks.NewButton("Subscribe").
		SetIcon(icons.Send).
		SetStyle(config.ButtonStylePrimary).
		SetAttributes(map[string]any{"type": "submit"}).
		Component()
}

// #endregion fields
