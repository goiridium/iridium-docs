//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Booking
package morefields

import "time"

// Booking is the model behind the examples for v1/docs/forms/components/fields/{time,file_upload,custom}.md.
// Add fields as examples need them, then rerun go generate.
type Booking struct {
	ID          uint
	Name        string
	Appointment time.Time
	Dates       []time.Time
	Stay        []time.Time
	StartTime   time.Time
	Attachment  string
	Photos      []string
	Plan        string
}

func (m Booking) GetID() uint { return m.ID }
