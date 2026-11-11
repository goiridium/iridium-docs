//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Book -source=pages/book.go
package widgets

import (
	"sync"

	"github.com/goiridium/iridium/core/driver/slicedriver"

	"github.com/goiridium/iridium-specs/sandbox/pages"
)

// books is the in-memory catalogue every example in this package reads. It
// lives in the reader's browser, so changes last until the page is reloaded.
var (
	books   = seed()
	booksMu sync.RWMutex
	// booksDriver is the one driver over books, shared by every example.
	booksDriver = slicedriver.NewSliceDriver(&books, &booksMu)
)

func seed() []pages.Book {
	return []pages.Book{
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

// inStock counts the books currently in stock.
func inStock() int {
	booksMu.RLock()
	defer booksMu.RUnlock()
	n := 0
	for _, b := range books {
		if b.InStock {
			n++
		}
	}
	return n
}
