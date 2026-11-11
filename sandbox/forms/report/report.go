//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Report
package report

// Report is the model behind v1/docs/forms/sse.md.
type Report struct {
	ID   uint
	Name string
	Log  string
}
