package actions

import (
	"net/http"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Examples for the record actions section of v1/docs/actions/index.md.

func init() {
	examples.Panel("actions-record", "2/edit", func(mux *http.ServeMux, path string) *panel.Panel {
		return panel.New(mux).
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
							HiddenFn(func(ctx *ctxpanel.PanelPageRecord[Task]) (bool, error) {
								return ctx.Model.Status == "done", nil
							}).
							Callback(func(ctx *ctxpanel.PanelPageRecord[Task]) error {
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
