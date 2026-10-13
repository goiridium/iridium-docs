package actions

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/actions/index.md. Each region is what the page shows,
// and the live example below it runs that exact code.

// PageAction is the type Action returns: a page header action of Task.
type PageAction = actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, Task]

func adminPanel(mux *http.ServeMux, path string) *panel.Panel {
	return panel.NewPanel(mux).
		ID("actions-intro").
		Path(path).
		PanelMiddleware(middleware.Spa).
		PanelItems(
			// #region intro
			PanelTablePage("Tasks", tasks()).
				Title("Tasks").
				HeaderActions(
					Action("Generate report").
						Icon(icons.FileText).
						Callback(func(ctx *ctxPanel.PanelPage) error {
							// ... build the report
							notification.New("Report generated").
								Description("We've emailed it to the whole team.").
								Success().
								Send(ctx)
							return nil
						}),
				),
			// #endregion intro
		)
}

func panelWithTopBarActions(mux *http.ServeMux, path string) *panel.Panel {
	return panel.NewPanel(mux).
		ID("actions-topbar").
		Path(path).
		PanelMiddleware(middleware.Spa).
		PanelItems(PanelTablePage("Tasks", tasks()).Title("Tasks")).
		// #region panel
		HeaderActions(
			panel.NewHeaderAction("What's new").
				Icon(icons.Sparkles).
				Ghost().
				Callback(func(ctx *ctxAction.Action) error {
					notification.New("Version 2.4 is out").
						Description("Faster tables and a brand new date picker.").
						Info().
						Send(ctx)
					return nil
				}),
		)
	// #endregion panel
}

// clicked gives every action a callback that says which button was pressed,
// so the style and size galleries do something when clicked.
func clicked(list ...*PageAction) []actions.IActionResolvable[Task] {
	out := make([]actions.IActionResolvable[Task], len(list))
	for i, a := range list {
		name := a.GetName()
		out[i] = a.Callback(func(ctx *ctxPanel.PanelPage) error {
			notification.New("You clicked " + name).Send(ctx)
			return nil
		})
	}
	return out
}

// exportAction is only compiled: gate checks run on a real app's users.
func exportAction() *PageAction {
	// #region can
	export := Action("Export").
		Icon(icons.Download).
		// Checked before the callback runs (and before a modal form opens
		// or submits): a refused request gets a 403. Where Can says no,
		// the button is hidden too.
		Can(func(ctx *ctxPanel.PanelPage) bool {
			return gate.Can(ctx, "export-reports")
		}).
		Callback(func(ctx *ctxPanel.PanelPage) error {
			// ...
			return nil
		})
	// #endregion can
	return export
}

// publishAction is only compiled: the docs show StyleFn without a demo.
func publishAction(isLive func() bool) *PageAction {
	// #region stylefn
	publish := Action("Publish").
		StyleFn(func(ctx *ctxPanel.PanelPage) config.ButtonStyle {
			if isLive() {
				return config.ButtonStyleOutline
			}
			return config.ButtonStylePrimary
		})
	// #endregion stylefn
	return publish
}

// sprintRunning is the state the visibility example toggles.
var sprintRunning atomic.Bool

func init() {
	examples.Panel("actions-intro", "tasks", adminPanel)
	examples.Panel("actions-topbar", "tasks", panelWithTopBarActions)

	demo("actions-styles", clicked(
		// #region styles
		Action("Primary").Primary(), // the default
		Action("Secondary").Secondary(),
		Action("Outline").Outline(),
		Action("Ghost").Ghost(),
		Action("Link").Link(),
		Action("Destructive").Destructive(),
		// #endregion styles
	)...)

	demo("actions-sizes", clicked(
		// #region sizes
		Action("Small").Small(),
		Action("Medium").Medium(), // the default
		Action("Large").Large(),
		Action("Settings").
			Icon(icons.Settings).
			Label(""). // icon-only: the tooltip names it
			Tooltip("Settings").
			Outline(),
		// #endregion sizes
	)...)

	label :=
		// #region label
		Action("export").
			Label("Export to CSV").
			Icon(icons.Download).
			Tooltip("Downloads every task as a CSV file")
		// #endregion label
	demo("actions-label", clicked(label)...)

	notify :=
		// #region notify
		Action("Send reminders").
			Icon(icons.Mail).
			Callback(func(ctx *ctxPanel.PanelPage) error {
				// ... email everyone with an open task
				notification.New("Reminders sent").
					Description("3 people have open tasks.").
					Success().
					Send(ctx)
				return nil
			})
		// #endregion notify
	demo("actions-notify", notify)

	// #region respond
	styles := Action("See the styles").
		Outline().
		Callback(func(ctx *ctxPanel.PanelPage) error {
			// A path inside the panel: the page swaps in without a full reload.
			ctx.HXRedirect("/actions-styles")
			return nil
		})

	broken := Action("Break something").
		Ghost().
		Callback(func(ctx *ctxPanel.PanelPage) error {
			// Logged on the server; the user gets a generic error.
			return errors.New("the report service is down")
		})
	// #endregion respond
	demo("actions-respond", styles, broken)

	confirm :=
		// #region confirm
		Action("Clear finished").
			Icon(icons.Trash2).
			Destructive().
			RequiresConfirmation().
			ConfirmationTitle("Clear finished tasks?").
			ConfirmationMessageFn(func(ctx *ctxPanel.PanelPage) string {
				return fmt.Sprintf("%d finished tasks will be deleted for good.", len(finishedTasks(ctx)))
			}).
			Callback(func(ctx *ctxPanel.PanelPage) error {
				if err := getDriver().Delete(ctx.Request.Context(), finishedTasks(ctx)...); err != nil {
					return err
				}
				ctx.Reload() // re-render the page: the table and the button's message
				return nil
			})
		// #endregion confirm
	demo("actions-confirm", confirm)

	modal :=
		// #region modal
		Action("New task").
			Icon(icons.Plus).
			ModalTitle("New task").
			ModalDescription("It's added to the table below.").
			ModalSubmitLabel("Create").
			ModalForm(
				Form(getDriver()).
					Schema(
						FormInput("Title").Required(),
						FormSelect("Assignee").DefaultValue("Ada").Options([]Pair{
							{Key: "Ada", Value: "Ada"},
							{Key: "Grace", Value: "Grace"},
							{Key: "Linus", Value: "Linus"},
						}),
						FormSelect("Status").DefaultValue("todo").Options([]Pair{
							{Key: "todo", Value: "To do"},
							{Key: "doing", Value: "Doing"},
							{Key: "done", Value: "Done"},
						}),
					).
					Action(func(ctx *ctxForm.FormSubmit[Task]) error {
						task, err := ctx.FormModel()
						if err != nil {
							return err
						}
						if strings.Contains(strings.ToLower(task.Title), "friday") {
							// Shows a danger notification and keeps the modal open.
							return ctx.Halt("No deploys on a Friday.")
						}
						_, err = ctx.Save()
						return err
					}),
			)
		// #endregion modal
	demo("actions-modal", modal)

	// #region visibility
	start := Action("Start sprint").
		Icon(icons.Play).
		// Hidden: left out of the page...
		HiddenFn(func(ctx *ctxPanel.PanelPage) bool {
			return sprintRunning.Load()
		}).
		Callback(func(ctx *ctxPanel.PanelPage) error {
			sprintRunning.Store(true)
			ctx.Reload() // re-render the page so the buttons update
			return nil
		})

	end := Action("End sprint").
		Icon(icons.Square).
		Destructive().
		HiddenFn(func(ctx *ctxPanel.PanelPage) bool {
			return !sprintRunning.Load()
		}).
		Callback(func(ctx *ctxPanel.PanelPage) error {
			sprintRunning.Store(false)
			ctx.Reload()
			return nil
		})

	plan := Action("Edit plan").
		Icon(icons.Pencil).
		Outline().
		// Disabled: shown, greyed out, and not clickable.
		DisabledFn(func(ctx *ctxPanel.PanelPage) bool {
			return sprintRunning.Load()
		}).
		Callback(func(ctx *ctxPanel.PanelPage) error {
			notification.New("Plan saved").Send(ctx)
			return nil
		})
	// #endregion visibility
	demo("actions-visibility", start, end, plan)

	// #region shortcut
	refresh := Action("Refresh").
		Icon(icons.RefreshCw).
		Secondary().
		Shortcut("Shift+R").
		Callback(func(ctx *ctxPanel.PanelPage) error {
			ctx.AppendHXTrigger("refresh-table", nil)
			notification.New("Refreshed").Send(ctx)
			return nil
		})

	ping := Action("Ping").
		Icon(icons.Bell).
		Outline().
		Shortcut("Shift+P").
		HideShortcut(). // still works, just isn't printed on the button
		Tooltip("Shift+P").
		Callback(func(ctx *ctxPanel.PanelPage) error {
			notification.New("Pong").Send(ctx)
			return nil
		})
	// #endregion shortcut
	demo("actions-shortcut", refresh, ping)

	// #region links
	docs := Action("Alpine.js docs").
		Icon(icons.ExternalLink).
		Outline().
		URL("https://alpinejs.dev").
		OpenInNewTab()

	gallery := Action("See the styles").
		Ghost().
		URLFn(func(ctx *ctxPanel.PanelPage) string {
			// The URL is used as is: start a link into your panel from its path.
			return ctx.GetPanelPath() + "/actions-styles"
		})
	// #endregion links
	demo("actions-links", docs, gallery)

	client :=
		// #region client
		Action("Say hello").
			Icon(icons.Hand).
			Ghost().
			Attributes(map[string]any{
				// No Callback: the button never talks to the server.
				// Iridium's toasts listen for a `notify` browser event.
				"@click": "$dispatch('notify', { type: 'info', message: 'Hello from the browser!' })",
			})
		// #endregion client
	demo("actions-client", client)
}

// finishedTasks returns the tasks marked done.
func finishedTasks(ctx *ctxPanel.PanelPage) []*Task {
	page, err := getDriver().Query(ctx.Request.Context(), driver.Query{
		Filters: []driver.Filter{{Name: "Status", Values: []string{"done"}}},
		Limit:   1000,
	})
	if err != nil {
		return nil
	}
	done := make([]*Task, len(page.Models))
	for i := range page.Models {
		done[i] = &page.Models[i]
	}
	return done
}
