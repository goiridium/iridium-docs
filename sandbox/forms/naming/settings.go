//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Settings
package naming

// Settings is the model behind the "Naming Components" examples of
// v1/docs/forms/index.md.

// #region model
type Settings struct {
	Name string
	age  int // private, so Iridium can never bind it

	// EnabledServices holds one toggle per service
	EnabledServices []bool
	// Channels is a fixed size array
	Channels [3]bool

	Age int
}

// #endregion model
