package pages

import (
	"net/http"
	"sync"

	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// books is the in-memory data every example in this package works on. It
// lives in the reader's browser, so changes last until the page is reloaded.
var (
	books   = seed()
	booksMu sync.RWMutex
	// booksDriver is the one driver over books, shared by every example so
	// they all see the same records (and the same next ID).
	booksDriver = slicedriver.NewSliceDriver(&books, &booksMu)
)

func seed() []Book {
	return []Book{
		{ID: 1, Title: "Dune", Author: "Frank Herbert", Genre: "sci-fi", Year: 1965, InStock: true},
		{ID: 2, Title: "The Left Hand of Darkness", Author: "Ursula K. Le Guin", Genre: "sci-fi", Year: 1969, InStock: true},
		{ID: 3, Title: "Neuromancer", Author: "William Gibson", Genre: "sci-fi", Year: 1984, InStock: false},
		{ID: 4, Title: "The Hobbit", Author: "J. R. R. Tolkien", Genre: "fantasy", Year: 1937, InStock: true},
		{ID: 5, Title: "A Wizard of Earthsea", Author: "Ursula K. Le Guin", Genre: "fantasy", Year: 1968, InStock: true},
		{ID: 6, Title: "The Name of the Rose", Author: "Umberto Eco", Genre: "mystery", Year: 1980, InStock: false},
		{ID: 7, Title: "The Big Sleep", Author: "Raymond Chandler", Genre: "mystery", Year: 1939, InStock: true},
		{ID: 8, Title: "Gödel, Escher, Bach", Author: "Douglas Hofstadter", Genre: "non-fiction", Year: 1979, InStock: true},
	}
}

var genres = []Pair{
	{Key: "sci-fi", Value: "Sci-fi"},
	{Key: "fantasy", Value: "Fantasy"},
	{Key: "mystery", Value: "Mystery"},
	{Key: "non-fiction", Value: "Non-fiction"},
}

// demoPanel serves items as a whole panel for the docs at /sandbox/p/<slug>,
// opening on start. It isn't shown in the docs: the pages show PanelItems.
func demoPanel(slug, start string, items func() []IPanel.IPanelItem) {
	examples.Panel(slug, start, func(mux *http.ServeMux, path string) *panel.Panel {
		return panel.NewPanel(mux).
			ID(slug).
			Path(path).
			PanelItems(items()...).
			PanelMiddleware(middleware.Spa)
	})
}
