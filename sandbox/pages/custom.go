package pages

import (
	"context"
	"math/rand/v2"
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	corepanel "github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Examples for v1/docs/pages/custom.md. Each region is what the page shows,
// and the live example below it runs that exact code.

func init() {
	demoPanel("pages-custom", "reports", func() []IPanel.IPanelItem {
		return []IPanel.IPanelItem{NewReportsPage(), NewLinkedBookResource()}
	})
}

// #region custom
func NewReportsPage() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Reports", "reports").
		Title("Reports").
		Description("What's on the shelves right now.").
		NavigationIcon(icons.ChartBar).
		Content(readingReport()).
		// Served at <panel>/reports/pick, behind the page's middleware.
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /pick", func(w http.ResponseWriter, r *http.Request) {
				b, err := randomBook(r.Context())
				if err != nil {
					http.Error(w, "no books", http.StatusNotFound)
					return
				}
				staffPick(b).Render(r.Context(), w)
			})
		})
}

// #endregion custom

// RegisterReports is shown in the docs only.
func RegisterReports(mux *http.ServeMux) *corepanel.Panel {
	// #region register-custom
	return corepanel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(NewReportsPage()) // served at /admin/reports
	// #endregion register-custom
}

type genreCount struct {
	Value string
	Count int
}

// countByGenre counts the books in each genre.
func countByGenre() []genreCount {
	all := allBooks(context.Background())
	out := make([]genreCount, 0, len(genres))
	for _, g := range genres {
		n := 0
		for _, b := range all {
			if b.Genre == g.Key {
				n++
			}
		}
		out = append(out, genreCount{Value: g.Value, Count: n})
	}
	return out
}

func randomBook(ctx context.Context) (Book, error) {
	all := allBooks(ctx)
	if len(all) == 0 {
		return Book{}, driver.ErrNotFound
	}
	return all[rand.IntN(len(all))], nil
}

func allBooks(ctx context.Context) []Book {
	page, err := booksDriver.Query(ctx, driver.Query{Limit: 1000})
	if err != nil {
		return nil
	}
	return page.Models
}
