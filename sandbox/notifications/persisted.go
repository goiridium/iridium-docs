package notifications

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/core/page/pages"
	corepanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/wrapper"
)

// Examples for v1/docs/notifications/index.md that need signed-in users or
// a whole app. They're compiled but never run.

// SetUpInbox is shown in the docs only.
func SetUpInbox(mux *http.ServeMux, cfg *config.IridiumConfig, admin *corepanel.Panel) error {
	// #region persisted-setup
	var (
		records   []*notification.Record
		recordsMu sync.RWMutex
	)
	inbox := notification.NewPersistedCentre(
		slicestore.New(&records, &recordsMu),
		func() *notification.Record { return &notification.Record{} },
	)

	app, err := iridium.NewApp(cfg)
	if err != nil {
		return err
	}
	app.PersistedNotifications(inbox).
		RegisterPanels(admin).
		Initialize(mux)
	// #endregion persisted-setup
	return nil
}

// AssignTask is shown in the docs only. ctx is the request's context, or
// app.Context(ctx) in a job.
func AssignTask(ctx context.Context, assignee user.IUser) error {
	// #region persist
	n := notification.New("New task assigned").
		Description("Quarterly report, due Friday.").
		Info()
	// Into their inbox...
	if err := n.Persist(ctx, assignee); err != nil {
		return err
	}
	// ...and as a toast, if they have Iridium open.
	n.SendTo(ctx, assignee)
	// #endregion persist
	return nil
}

// NightlyReport is shown in the docs only.
func NightlyReport(app *iridium.IridiumApp, admins []user.IUser) {
	// #region sendto
	// A job has no request: app.Context gives it the app's settings and broker.
	ctx := app.Context(context.Background())
	notification.New("Nightly report ready").Success().SendTo(ctx, admins...)
	// #endregion sendto
}

// OpenTaskAction is shown in the docs only.
func OpenTaskAction() notification.IAction {
	// #region persisted-action
	openTask := notification.Register(
		notification.NewAction("open-task", func(ctx *ctxnotification.Action[int]) error {
			if ctx.Persisted {
				// Clicked in the inbox: mark it read and close the inbox.
				if u, ok := ctx.User(); ok {
					rctx := ctx.Request.Context() // carries the app's inbox
					if err := notification.CentreFrom(rctx).MarkRead(rctx, u.GetID(), ctx.NotificationID); err != nil {
						return err
					}
				}
				ctx.CloseNotificationPanel()
			}
			ctx.Redirect(fmt.Sprintf("/tasks/%d/edit", ctx.Payload))
			return nil
		}).Label("Open"),
	)
	// #endregion persisted-action
	return openTask
}

// ReportsPage is shown in the docs only.
func ReportsPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Reports", "reports").
		CustomRoutes(func(mux wrapper.IMux) {
			// #region handler
			mux.HandleFunc("POST /refresh", func(w http.ResponseWriter, r *http.Request) {
				ctx := ctxbase.NewContext(r, w)
				// ... refresh the reports
				notification.New("Reports refreshed").Success().Send(&ctx)
			})
			// #endregion handler
		})
}
