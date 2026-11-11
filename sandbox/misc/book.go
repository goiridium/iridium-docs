//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Book -source=pages/book.go
package misc

import (
	"sync"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"

	"github.com/goiridium/iridium-specs/sandbox/pages"
)

// The modals tutorial (v1/tutorials/attributes/index.md) works on its own
// shelf of books. It lives in the reader's browser, so changes last until the
// page is reloaded.
var (
	shelf = []pages.Book{
		{ID: 1, Title: "Dune", Author: "Frank Herbert", Genre: "sci-fi", Year: 1965, InStock: true},
		{ID: 2, Title: "The Hobbit", Author: "J. R. R. Tolkien", Genre: "fantasy", Year: 1937, InStock: true},
		{ID: 3, Title: "Neuromancer", Author: "William Gibson", Genre: "sci-fi", Year: 1984, InStock: false},
		{ID: 4, Title: "The Big Sleep", Author: "Raymond Chandler", Genre: "mystery", Year: 1939, InStock: true},
	}
	shelfMu     sync.RWMutex
	shelfDriver = slicedriver.NewSliceDriver(&shelf, &shelfMu)
)

func getDriver() driver.IDriver[pages.Book] { return shelfDriver }
