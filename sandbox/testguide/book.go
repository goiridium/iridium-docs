//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Book -source=pages/book.go
package testguide

import "github.com/goiridium/iridium-specs/sandbox/pages"

// Book is the model of v1/docs/resources/ (Title, Author, Genre, Year, InStock).
type Book = pages.Book
