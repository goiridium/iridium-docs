//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Task
package actions

// Task is the model behind the examples for v1/docs/actions/.
// Add fields as examples need them, then rerun go generate.
type Task struct {
	ID       uint
	Title    string
	Assignee string
	Status   string
}

func (m Task) GetID() uint { return m.ID }
