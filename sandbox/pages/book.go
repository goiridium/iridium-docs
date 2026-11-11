//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Book
package pages

// Book is the model behind the examples for v1/docs/resources/ and
// v1/docs/pages/. Add fields as examples need them, then rerun go generate.
type Book struct {
	ID      uint
	Title   string
	Author  string
	Genre   string
	Year    int
	InStock bool
}
