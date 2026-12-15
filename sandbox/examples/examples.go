// Package examples collects the pages the docs embed. Each docs example is a
// page of the sandbox panel, served at /sandbox/<slug>; the slug is the id the
// <IridiumDemo> component loads.
package examples

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	panel2 "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/table"
)

type Example struct {
	Slug string
	Page pages.IPanelPage
}

var all []Example

// Add registers p under slug. Slugs must be unique across the docs.
func Add(slug string, p pages.IPanelPage) {
	for _, e := range all {
		if e.Slug == slug {
			panic("examples: duplicate slug " + slug)
		}
	}
	all = append(all, Example{Slug: slug, Page: p})
}

// Form serves f as the docs example <slug>. Submitting it runs Iridium's
// validation and, when that passes, a toast shows what Go received.
func Form[T core.Model](slug string, f *form.FormDefinitionResolvable[T]) {
	Add(slug, pages.NewPanelFormPage[T](slug, slug, f.Action(received[T])))
}

// View serves f as the docs example <slug> as a view page does: the form
// has no submit button.
func View[T core.Model](slug string, f *form.FormDefinitionResolvable[T]) {
	Add(slug, pages.NewPanelFormPage[T](slug, slug, f).Operation(enum.FormOperationView.String()))
}

// Table serves t as the docs example <slug>.
func Table[T core.Model](slug string, t *table.TableDefinition[T]) {
	Add(slug, pages.NewPanelTablePage[T](slug, slug, t))
}

// PanelExample is a whole panel served for the docs, at /sandbox/p/<Slug>.
// Its docs example id is p/<Slug>/<Start>: the page the embed opens first.
type PanelExample struct {
	Slug  string
	Start string
	Build func(mux *http.ServeMux, path string) *panel2.Panel
}

var panels []PanelExample

// Panel registers a panel the docs embed whole. build receives the mux and
// the path to mount the panel at (pass it to Path); start is the page, under
// that path, the embed opens first ("" for the panel's root).
func Panel(slug, start string, build func(mux *http.ServeMux, path string) *panel2.Panel) {
	for _, p := range panels {
		if p.Slug == slug {
			panic("examples: duplicate panel slug " + slug)
		}
	}
	panels = append(panels, PanelExample{Slug: slug, Start: start, Build: build})
}

func Panels() []PanelExample { return panels }

// ID is the <IridiumDemo> id that opens the panel at its start page.
func (p PanelExample) ID() string {
	if p.Start == "" {
		return "p/" + p.Slug
	}
	return "p/" + p.Slug + "/" + p.Start
}

func All() []Example { return all }

var onStart []func(app *iridium.IridiumApp)

// OnStart runs start with the sandbox's app once main has made it: for an
// example's background job, which needs the app (its broker, say).
func OnStart(start func(app *iridium.IridiumApp)) {
	onStart = append(onStart, start)
}

// Start runs what OnStart registered. main calls it once, with its app.
func Start(app *iridium.IridiumApp) {
	for _, start := range onStart {
		start(app)
	}
}

func Pages() []pages.IPanelItem {
	pages := make([]pages.IPanelItem, len(all))
	for i, e := range all {
		pages[i] = e.Page
	}
	return pages
}

func received[T core.Model](ctx *ctxform.FormSubmit[T]) error {
	m, err := ctx.FormModel()
	if err != nil {
		return err
	}
	notification.New("Go received").
		Description(describe(m)).
		Success().
		Send(ctx)
	return nil
}

// describe lists the fields that were filled in, e.g. "Email: ada@example.com".
func describe(m any) string {
	v := reflect.Indirect(reflect.ValueOf(m))
	var parts []string
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.IsZero() || v.Type().Field(i).Name == "ID" {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s: %v", v.Type().Field(i).Name, f.Interface()))
	}
	if len(parts) == 0 {
		return "An empty form, which passed validation."
	}
	return strings.Join(parts, " · ")
}
