//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Book -source=pages/book.go
package customization

import (
	"sync"

	"github.com/iridiumgo/iridium/core/driver/slicedriver"

	"github.com/goiridium/iridium-specs/sandbox/pages"
)

// Book is the model from v1/docs/pages/, reused here.
type Book = pages.Book

// books is the in-memory data behind the examples in this package. It lives
// in the reader's browser, so changes last until the page is reloaded.
var (
	books = []Book{
		{ID: 1, Title: "Dune", Author: "Frank Herbert", Genre: "sci-fi", Year: 1965, InStock: true},
		{ID: 2, Title: "The Hobbit", Author: "J. R. R. Tolkien", Genre: "fantasy", Year: 1937, InStock: true},
		{ID: 3, Title: "The Name of the Rose", Author: "Umberto Eco", Genre: "mystery", Year: 1980, InStock: false},
		{ID: 4, Title: "Neuromancer", Author: "William Gibson", Genre: "sci-fi", Year: 1984, InStock: true},
	}
	booksMu     sync.RWMutex
	booksDriver = slicedriver.NewSliceDriver(&books, &booksMu)
)

var genres = []Pair{
	{Key: "sci-fi", Value: "Sci-fi"},
	{Key: "fantasy", Value: "Fantasy"},
	{Key: "mystery", Value: "Mystery"},
}
