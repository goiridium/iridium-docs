package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for the record actions section of v1/docs/actions/index.md.

func init() {
	examples.Panel("actions-record", "2/edit", func(mux *http.ServeMux, path string) *panel.Panel {
		return panel.NewPanel(mux).
			ID("actions-record").
			Path(path).
			PanelMiddleware(middleware.Spa).
			PanelItems(
				// #region record
				EditPage(taskForm()).
					HeaderActions(
						RecordAction("Mark done", getDriver()).
							Icon(icons.Check).
							// ctx.Model is the record the page shows.
							HiddenFn(func(ctx *ctxPanel.PanelPageRecord[Task]) bool {
								return ctx.Model.Status == "done"
							}).
							Callback(func(ctx *ctxPanel.PanelPageRecord[Task]) error {
								ctx.Model.Status = "done"
								if _, err := getDriver().Update(ctx.Request.Context(), ctx.Model); err != nil {
									return err
								}
								ctx.Reload() // re-render the page so the form shows the new status
								return nil
							}),
					),
				// #endregion record
			)
	})
}

func taskForm() *TaskForm {
	return Form(getDriver()).
		Schema(
			FormInput("Title"),
			FormInput("Assignee"),
			FormInput("Status"),
		)
}
