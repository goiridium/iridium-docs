package testguide

import (
	"errors"
	"testing"

	"github.com/goiridium/iridium/core/driver/slicedriver"
)

// #region logic
func TestAddBook(t *testing.T) {
	books := []Book{{ID: 1, Title: "Dune", Author: "Frank Herbert"}}
	d := slicedriver.NewSliceDriver(&books, nil)

	saved, err := AddBook(t.Context(), d, &Book{Title: " The Hobbit ", Author: "J. R. R. Tolkien"})
	if err != nil {
		t.Fatal(err)
	}

	// Ask the driver what it stored, the way Iridium will.
	got, err := d.FindByID(t.Context(), "2")
	if err != nil || got.Title != "The Hobbit" || saved.ID != 2 {
		t.Fatalf("stored %+v (saved %+v): %v", got, saved, err)
	}

	_, err = AddBook(t.Context(), d, &Book{Title: "Dune"})
	if !errors.Is(err, ErrDuplicateTitle) {
		t.Fatalf("a second Dune: %v", err)
	}
}

// #endregion logic
