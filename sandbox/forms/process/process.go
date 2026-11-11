//go:generate go run github.com/goiridium/iridium/cmd/alias -type=Process
package process

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/panel"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// The driverless form example of v1/docs/forms/index.md.

// #region driverless
// ProcessStore is some global config the form will update
var ProcessStore = &Process{}

// Process is some generic example struct to say
// turn on a server process and run it X times.
type Process struct {
	Enabled      bool
	ExecuteCount int
}

// processForm is driverless: no driver is passed into Form
var processForm = Form().
	// FillModel requires you to return a model (in this case Process)
	// for Iridium to source the values for your form on its initial load
	FillModel(func(ctx *ctxForm.FormSubmit[Process]) (*Process, error) {
		// We'll return our global singleton here.
		return ProcessStore, nil
	}).
	Schema(
		FormSwitch("Enabled"),
		FormInput("ExecuteCount").
			Label("Run X times").
			Integer(),
	).
	// Action runs when the form is submitted and all validation has passed.
	Action(func(ctx *ctxForm.FormSubmit[Process]) error {
		// FormModel returns a new Process holding the user's data
		model, err := ctx.FormModel()
		if err != nil {
			return err
		}
		// Update the global singleton with the new data
		// (required if you want the updated values to show on the next render)
		ProcessStore = model
		// An example of launching the process
		if model.Enabled {
			return runProcess(ctx, model.ExecuteCount)
		}
		return nil
	})

// #endregion driverless

// runProcess pretends to start the process.
func runProcess(ctx *ctxForm.FormSubmit[Process], times int) error {
	notification.New("Process started").
		Description(fmt.Sprintf("It will run %d time(s).", times)).
		Success().
		Send(ctx)
	return nil
}

func init() {
	examples.Add("forms-driverless", panel.NewPanelFormPage[Process]("forms-driverless", "forms-driverless", processForm))
}
