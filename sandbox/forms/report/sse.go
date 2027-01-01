package report

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/sse"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Examples for v1/docs/forms/sse.md. Each region is what the page shows,
// and the live example below it runs that exact code.

func init() {
	live :=
		// #region form
		Form().
			ID("weekly-report"). // A fixed id, so the server can address this form
			Schema(
				FormInput("Name").
					Label("Report name").
					Required(),
				FormTextArea("Log").
					ReadOnly().
					// Runs on every render, so each refresh shows the latest lines
					FormatStateUsing(func(state string, ctx *ctxform.Field[Report]) (string, error) {
						return reportLog(), nil
					}),
			).
			SubmitLabel("Run report").
			DisableReloadAfterSubmit().
			Action(func(ctx *ctxform.FormSubmit[Report]) error {
				report, err := ctx.FormModel()
				if err != nil {
					return err
				}
				go runReport(ctx, report.Name) // Don't block the request
				return nil
			})
		// #endregion form
	examples.Add("sse-live-log", pages.NewPanelFormPage[Report]("sse-live-log", "sse-live-log", live))
}

// #region job
// runReport is a long running job. Each time it logs a line,
// it tells every open "weekly-report" form to refresh itself.
func runReport(ctx *ctxform.FormSubmit[Report], name string) {
	broker := sse.From(ctx.Request.Context()) // the app's broker
	startLog("Generating " + name + "...")
	for week := 1; week <= 4; week++ {
		time.Sleep(time.Second) // the hard work
		appendLog(fmt.Sprintf("Week %d of 4 done", week))
		broker.UpdateByFEID("weekly-report")
	}
	appendLog("Finished.")
	broker.UpdateByFEID("weekly-report")

	// The request is long gone, but its context still reaches
	// the user who started the job
	notification.New(name + " is ready").Success().Send(ctx)
}

// #endregion job

// The job's log, kept in memory for the example.
var (
	logMu    sync.Mutex
	logLines []string
)

func startLog(line string) {
	logMu.Lock()
	defer logMu.Unlock()
	logLines = []string{line}
}

func appendLog(line string) {
	logMu.Lock()
	defer logMu.Unlock()
	logLines = append(logLines, line)
}

func reportLog() string {
	logMu.Lock()
	defer logMu.Unlock()
	return strings.Join(logLines, "\n")
}

// The snippets below need a record, a database or several panels, so they're
// compiled but never served.

func snippets(reportDriver driver.IDriver[Report]) []*ReportForm {
	prefixed :=
		// #region prefix
		Form().
			IDPrefix("report") // rendered as "report-1a2b3c4d", "report-9f8e7d6c", ...
		// #endregion prefix

	warn :=
		// #region warn
		Form(reportDriver).
			ID("report-edit"). // WarnOnRecordChange needs a fixed FEID (or FEIDPrefix)
			WarnOnRecordChange()
		// #endregion warn

	return []*ReportForm{prefixed, warn}
}

func broadcasts(app *iridium.IridiumApp) {
	// #region update-prefix
	// Refreshes every form (and table) whose FEID starts with "report"
	app.Broker().UpdateByFEIDPrefix("report")
	// #endregion update-prefix

	// #region for-panel
	// Only streams opened in the panel mounted at /admin receive this
	app.Broker().ForPanel("/admin").UpdateByFEID("weekly-report")
	// #endregion for-panel

	// #region record-changed
	// e.g. at the end of a background job that rewrote report 42
	app.Broker().RecordChanged("report-edit", "42", sse.RecordAdvisory{
		Title:   "This report was regenerated",
		Message: "Reload to see the latest numbers before you keep editing.",
	})
	// #endregion record-changed

	// #region record-deleted
	app.Broker().RecordDeleted("report-edit", "42", sse.RecordAdvisory{
		Url: "/admin/reports", // where its editors go next
	})
	// #endregion record-deleted
}
