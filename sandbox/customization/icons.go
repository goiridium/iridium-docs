package customization

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/page/pages"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Examples for v1/docs/customization/icons.md.

func init() {
	examples.Add("icons-gallery", pages.NewCustomPanelPage("icons-gallery", "icons-gallery").
		Title("Icons").
		Content(iconGallery(iconRows())))
}

type iconSample struct {
	Label string
	Icon  *icon.Icon
}

type iconRow struct {
	Title   string
	Samples []iconSample
}

func iconRows() []iconRow {
	return []iconRow{
		{"Size", sizes()},
		{"Stroke & StrokeWidth", strokes()},
		{"Class", classes()},
		{"Attributes", attributes()},
		{"Your own", []iconSample{{"Logo", Logo}, {"Logo.Size(\"lg\")", Logo.Size("lg")}}},
	}
}

func usingIcons() {
	// #region use
	FormInput("Author").PrefixIcon(icons.UserPen)
	// #endregion use
}

func sizes() []iconSample {
	// #region size
	small := icons.Rocket.Size("xs")
	large := icons.Rocket.Size(string(icon.SizeXL)) // or use the constants
	// #endregion size
	return []iconSample{
		{"xxs", icons.Rocket.Size("xxs")},
		{"xs", small},
		{"sm (default)", icons.Rocket.Size("sm")},
		{"md", icons.Rocket.Size("md")},
		{"lg", icons.Rocket.Size("lg")},
		{"xl", large},
		{"xxl", icons.Rocket.Size("xxl")},
	}
}

func strokes() []iconSample {
	// #region stroke
	red := icons.Heart.Size("lg").Stroke("#e11d48")
	// #endregion stroke
	// #region stroke-width
	thin := icons.Heart.Size("lg").StrokeWidth("1")
	// #endregion stroke-width
	return []iconSample{
		{"default", icons.Heart.Size("lg")},
		{`Stroke("#e11d48")`, red},
		{`StrokeWidth("1")`, thin},
		{`StrokeWidth("3")`, icons.Heart.Size("lg").StrokeWidth("3")},
	}
}

func classes() []iconSample {
	// #region class
	primary := icons.CircleCheck.Size("lg").Class("text-primary")
	spinner := icons.LoaderCircle.Size("lg").Class("animate-spin")
	// #endregion class
	return []iconSample{
		{"text-primary", primary},
		{"text-destructive", icons.CircleX.Size("lg").Class("text-destructive")},
		{"text-muted-foreground", icons.CircleQuestionMark.Size("lg").Class("text-muted-foreground")},
		{"animate-spin", spinner},
	}
}

func attributes() []iconSample {
	// #region attributes
	bell := icons.Bell.Size("lg").Attributes(templ.Attributes{
		"role":       "img",
		"aria-label": "Notifications",
		"@click":     "alert('Ding')",
	})
	// #endregion attributes
	return []iconSample{{"click me", bell}}
}

func namedIcon() {
	// #region name
	icons.CircleCheck.Attributes(templ.Attributes{"aria-label": "Paid", "role": "img"})
	// #endregion name
}

// #region custom
// Logo is your own icon: the SVG's inner markup, drawn on a 24×24 grid
// like Lucide's.
var Logo = icon.New(`<circle cx="12" cy="12" r="9" /><path d="M8 12h8M12 8v8" />`)

// #endregion custom

func globalIcons() {
	// #region global
	// Every use of icons.Trash2 (e.g. on delete buttons) is now large.
	icons.Trash2.GlobalSize(icon.SizeLG)
	icons.Trash2.GlobalStroke("currentColor")
	icons.Trash2.GlobalStrokeWidth("1.5")
	icons.Trash2.GlobalClass("text-primary")
	icons.Trash2.GlobalAttributes(templ.Attributes{"aria-hidden": "true"})
	// #endregion global
}

var (
	_ = usingIcons
	_ = namedIcon
	_ = globalIcons
)
